package ai_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/testkit"
	"github.com/dimmihq/dimmi/framework/websocket"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/ai/voicecalls"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/relay"
	"github.com/dimmihq/dimmi/app/drivers/voice/fake"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/tests"
)

/*
callWait is how long a test waits for the next thing on a call.
*/
const callWait = 10 * time.Second

/*
callDesk is a desk whose messenger offers calls through a scripted
voice, with a visitor in it.
*/
type callDesk struct {
	*harness
	voice   *fake.Voice
	scribes chan contracts.VoiceExpectation
	visitor *testkit.Client
	widget  string
	url     string
}

/*
newCallDesk boots the desk with calls turned on.
*/
func newCallDesk(t *testing.T) *callDesk {
	t.Helper()
	voice, scribes := fake.New(), make(chan contracts.VoiceExpectation, 8)
	h := newHarness(t, func(p *models.UpdateAgentParams) {
		p.EnabledChannels = []string{"widget"}
	}, tests.Before(func(a *app.App) {
		a.CallLines = voicecalls.Shared{Line: voicecalls.Line{Voice: voice, Scribe: fake.Scribe{Asked: scribes}}}
		a.CallRelay = &relay.SharedSecret{
			URLs: []string{"turn:relay.example.com"}, Secret: "s3cret", Clock: clock.System(),
		}
	}))
	d := openCallDesk(h, voice)
	d.scribes = scribes
	return d
}

/*
openCallDesk turns calls on in the harness and lets a visitor in.
*/
func openCallDesk(h *harness, voice *fake.Voice) *callDesk {
	h.t.Helper()
	d := &callDesk{harness: h, voice: voice, url: h.d.TC.URL()}
	d.widget = h.d.Owner.GetJSON("/api/v1/widget-settings").AssertOK().String("data.0.id")
	d.setCalls(testkit.JSON{"calls_enabled": true, "calls_voice": "calm"}).AssertOK()
	token := h.d.TC.Client().PostJSON("/widget/v1/sessions", testkit.JSON{"app_id": d.widget}).AssertCreated().
		String("data.token")
	d.visitor = h.d.TC.Client().WithHeader("Authorization", "Bearer "+token)
	return d
}

/*
setCalls changes the messenger's settings.
*/
func (d *callDesk) setCalls(body testkit.JSON) *testkit.Response {
	return d.d.Owner.PatchJSON("/api/v1/widget-settings/"+d.widget, body)
}

/*
line is one side's open socket.
*/
type line struct {
	t      *testing.T
	conn   *websocket.Conn
	frames chan callFrame
}

/*
callFrame is a frame from the server: sound, or a message.
*/
type callFrame struct {
	sound string
	says  struct {
		Type         string                  `json:"type"`
		State        string                  `json:"state"`
		Reason       string                  `json:"reason"`
		Conversation string                  `json:"conversation_id"`
		Place        int                     `json:"place"`
		Voice        string                  `json:"voice"`
		Wait         *struct{ Min, Max int } `json:"wait"`
		Teammate     *voicecalls.Person      `json:"teammate"`
		Servers      []contracts.IceServer   `json:"ice_servers"`
		Data         map[string]any          `json:"data"`
	}
}

/*
dial opens a socket with the token, or returns why it can't.
*/
func (d *callDesk) dial(token string) (*websocket.Conn, error) {
	client, err := httpclient.New(httpclient.Config{AllowPrivateNetworks: true})
	require.NoError(d.t, err)
	return websocket.Dial(d.t.Context(), "ws"+strings.TrimPrefix(d.url, "http")+voicecalls.Path, websocket.Options{
		HTTP: client, Subprotocols: []string{voicecalls.Protocol, token},
	})
}

/*
join opens a socket and reads it until the test ends.
*/
func (d *callDesk) join(token string) *line {
	d.t.Helper()
	conn, err := d.dial(token)
	require.NoError(d.t, err)
	l := &line{t: d.t, conn: conn, frames: make(chan callFrame, 64)}
	testkit.Cleanup(d.t, func() { _ = conn.Close() })
	go func() {
		defer close(l.frames)
		for {
			kind, raw, err := conn.Read(context.Background())
			if err != nil {
				return
			}
			var f callFrame
			if kind == websocket.Binary {
				f.sound = string(raw)
			} else if json.Unmarshal(raw, &f.says) != nil {
				return
			}
			l.frames <- f
		}
	}()
	return l
}

/*
until reads frames up to the first message of the kind.
*/
func (l *line) until(kind string) callFrame {
	l.t.Helper()
	deadline := clock.System().After(callWait)
	for {
		select {
		case f, open := <-l.frames:
			require.True(l.t, open, "socket closed before %s", kind)
			if f.says.Type == kind || (kind == "sound" && f.sound != "") {
				return f
			}
		case <-deadline:
			require.Fail(l.t, "no "+kind)
		}
	}
}

/*
say sends the words as sound.
*/
func (l *line) say(words string) {
	l.t.Helper()
	require.NoError(l.t, l.conn.Write(l.t.Context(), websocket.Binary, []byte(words)))
}

/*
send sends a message.
*/
func (l *line) send(raw string) {
	l.t.Helper()
	require.NoError(l.t, l.conn.Write(l.t.Context(), websocket.Text, []byte(raw)))
}

/*
start starts a call as the visitor and returns their socket and the
voice's side of it, past the greeting.
*/
func (d *callDesk) start() (*line, *fake.Call) {
	d.t.Helper()
	token := d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertCreated().String("data.token")
	l := d.join(token)
	call := <-d.voice.Calls
	greeting := d.spoken(call)
	require.Contains(d.t, greeting.Text, "Ada, the AI agent at Lovelace")
	require.Equal(d.t, "agent", l.until("state").says.State)
	return l, call
}

/*
spoken returns the next words the voice was given.
*/
func (d *callDesk) spoken(call *fake.Call) fake.Reply {
	d.t.Helper()
	select {
	case r := <-call.Replies:
		return r
	case <-clock.System().After(callWait):
		require.Fail(d.t, "the voice was given nothing to say")
		return fake.Reply{}
	}
}

/*
ask has the visitor say the words to the agent.
*/
func ask(call *fake.Call, words string) {
	call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventHeard, Text: words}
	call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventAsked, AskID: "q1", Text: "paraphrase"}
}

/*
call reads the workspace's one call.
*/
func (d *callDesk) call() models.VoiceCall {
	d.t.Helper()
	var id ids.UUID
	require.NoError(d.t, d.d.TC.Operator().QueryRow(d.t.Context(), "SELECT id FROM voice_calls").Scan(&id))
	var out models.VoiceCall
	d.d.TC.InWorkspace(func(ctx context.Context) error {
		var err error
		out, err = models.New(d.d.TC.App.DB).FindVoiceCall(ctx, models.FindVoiceCallParams{
			WorkspaceID: d.d.TC.Workspace.Workspace.ID, ID: id,
		})
		return err
	})
	return out
}

/*
ended waits until the call is over and returns it.
*/
func (d *callDesk) ended() models.VoiceCall {
	d.t.Helper()
	var out models.VoiceCall
	require.Eventually(d.t, func() bool {
		out = d.call()
		return out.State == "ended"
	}, callWait, 20*time.Millisecond)
	return out
}

/*
timeline is the conversation as author and text, one line an entry,
events by their name.
*/
func (d *callDesk) timeline(conv ids.UUID) []string {
	d.t.Helper()
	var out []string
	d.d.TC.InWorkspace(func(ctx context.Context) error {
		for _, m := range d.messages(ctx, conv) {
			switch m.Type {
			case "event":
				var e struct{ Name string }
				require.NoError(d.t, json.Unmarshal(m.Event, &e))
				out = append(out, e.Name)
			case "message":
				out = append(out, m.AuthorType+": "+*m.Body)
			}
		}
		return nil
	})
	return out
}

/*
rings waits for the call to ring on the screen and returns its id.
*/
func (d *callDesk) rings(screen *testkit.Realtime) string {
	d.t.Helper()
	for {
		p := screen.Publication()
		if p.Event != "call.ringing" {
			continue
		}
		var data struct {
			ID string `json:"call_id"`
		}
		require.NoError(d.t, json.Unmarshal(p.Data, &data))
		return data.ID
	}
}

/*
callEvents are what a visitor's chat says of the calls in it.
*/
type callEvents []struct {
	Name            string `json:"name"`
	Missed          bool   `json:"missed"`
	DurationSeconds *int64 `json:"duration_seconds"`
	Teammate        *struct {
		Name string `json:"name"`
	} `json:"teammate"`
}

/*
names lists the events by name.
*/
func (e callEvents) names() []string {
	out := make([]string, len(e))
	for i := range e {
		out[i] = e[i].Name
	}
	return out
}

/*
callEvents reads the conversation's calls as its visitor.
*/
func (d *callDesk) callEvents(conv string) callEvents {
	d.t.Helper()
	res := d.visitor.GetJSON("/widget/v1/conversations/" + conv + "/call-events").AssertOK()
	var out struct {
		Data callEvents `json:"data"`
	}
	res.Decode(&out)
	return out.Data
}
