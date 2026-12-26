package ai_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/testkit"
	"github.com/dimmihq/dimmi/framework/websocket"

	"github.com/dimmihq/dimmi/app/ai/voicecalls"
	appbroadcasting "github.com/dimmihq/dimmi/app/broadcasting"
	"github.com/dimmihq/dimmi/app/drivers/voice/fake"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
caller is a visitor on a call who asked for a person.
*/
type caller struct {
	*line
	client *testkit.Client
	voice  *fake.Call
	id     string
}

/*
asks starts a call as a new visitor who asks for a person.
*/
func (d *callDesk) asks() *caller {
	d.t.Helper()
	return d.asksIn("en")
}

/*
asksIn is asks from a browser in a language.
*/
func (d *callDesk) asksIn(language string) *caller {
	d.t.Helper()
	d.llm.answer.Script(handoffCall("customer_request"), reply("I'll get someone for you."))
	token := d.d.TC.Client().PostJSON("/widget/v1/sessions", testkit.JSON{"app_id": d.widget, "locale": language}).
		AssertCreated().String("data.token")
	client := d.d.TC.Client().WithHeader("Authorization", "Bearer "+token)
	call := client.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertCreated()
	c := &caller{client: client, id: call.String("data.id"), line: d.join(call.String("data.token"))}
	c.voice = <-d.voice.Calls
	d.spoken(c.voice)
	ask(c.voice, "Can I talk to a person?")
	return c
}

/*
stands reads frames up to the state.
*/
func (l *line) stands(state string) callFrame {
	l.t.Helper()
	for range 64 {
		if f := l.until("state"); f.says.State == state {
			return f
		}
	}
	require.Fail(l.t, "never "+state)
	return callFrame{}
}

/*
mate is a teammate with dimmi open.
*/
type mate struct {
	client *testkit.Client
	member models.WorkspaceMember
	screen *testkit.Realtime
}

/*
team gives the desk's owner and one more teammate an open screen.
*/
func (d *callDesk) team() []mate {
	d.t.Helper()
	tc := d.d.TC
	second, member := d.d.Join(d.t, enums.RoleMember)
	var other models.User
	tc.InWorkspace(func(ctx context.Context) error {
		var err error
		other, err = models.New(tc.App.DB).FindUser(ctx, member.UserID)
		return err
	})
	return []mate{
		{client: d.d.Owner, member: tc.Workspace.Owner, screen: d.screen(tc.Owner, tc.Workspace.Owner.ID)},
		{client: second, member: member, screen: d.screen(other, member.ID)},
	}
}

/*
screen opens dimmi as the user.
*/
func (d *callDesk) screen(user models.User, member ids.UUID) *testkit.Realtime {
	d.t.Helper()
	s := d.d.TC.ListenAs(user, d.d.TC.RealtimeURL())
	s.Subscribe(appbroadcasting.WorkspaceChannel(d.d.TC.Workspace.Workspace.ID))
	s.Subscribe(appbroadcasting.MemberChannel(member))
	return s
}

/*
callOf reads one call by its public id.
*/
func (d *callDesk) callOf(public string) models.VoiceCall {
	d.t.Helper()
	id, err := d.d.TC.App.IDs.Decode(string(models.PrefixVoiceCall), public)
	require.NoError(d.t, err)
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
passes moves the clock on by a second at a time until the call is as
wanted.
*/
func (d *callDesk) passes(public string, wanted func(models.VoiceCall) bool) models.VoiceCall {
	d.t.Helper()
	var out models.VoiceCall
	require.Eventually(d.t, func() bool {
		if out = d.callOf(public); wanted(out) {
			return true
		}
		d.d.TC.Clock.Travel(time.Second)
		return false
	}, callWait, 20*time.Millisecond)
	return out
}

/*
answers takes the call as the teammate and opens their side of it.
*/
func (d *callDesk) answers(m mate, public string) *line {
	d.t.Helper()
	res := m.client.PostJSON("/api/v1/calls/"+public+"/answers", testkit.JSON{}).AssertCreated()
	l := d.join(res.String("data.token"))
	l.until("state")
	return l
}

/*
rangFor returns a test that the call rings for just these teammates.
*/
func rangFor(members ...ids.UUID) func(models.VoiceCall) bool {
	return func(c models.VoiceCall) bool {
		if c.State != voicecalls.StateRinging || len(c.RungMemberIds) != len(members) {
			return false
		}
		for _, id := range members {
			found := false
			for _, rung := range c.RungMemberIds {
				found = found || rung == id
			}
			if !found {
				return false
			}
		}
		return true
	}
}

func TestACallRingsOneTeammateAtATime(t *testing.T) {
	d := newCallDesk(t)
	team := d.team()
	c := d.asks()
	c.stands("ringing")
	first := d.callOf(c.id)
	require.Len(t, first.RungMemberIds, 1)
	other := team[0].member.ID
	if first.RungMemberIds[0] == other {
		other = team[1].member.ID
	}

	d.passes(c.id, rangFor(other))
	d.passes(c.id, rangFor(first.RungMemberIds[0], other))
	d.spoken(c.voice)
	d.passes(c.id, func(v models.VoiceCall) bool { return v.State == voicecalls.StateAgent })
	assert.Contains(t, d.spoken(c.voice).Text, "nobody could pick up")
	c.send(`{"type":"hangup"}`)

	next := d.asks()
	next.stands("ringing")
	assert.Equal(t, first.RungMemberIds, d.callOf(next.id).RungMemberIds, "the turn goes round")
}

func TestADeclinedCallRingsTheNext(t *testing.T) {
	d := newCallDesk(t)
	team := d.team()
	c := d.asks()
	c.stands("ringing")
	rung, other := team[0], team[1]
	if d.callOf(c.id).RungMemberIds[0] != rung.member.ID {
		rung, other = other, rung
	}
	rung.client.PostJSON("/api/v1/calls/"+c.id+"/declines", testkit.JSON{}).AssertNoContent()
	assert.True(t, rangFor(other.member.ID)(d.callOf(c.id)))
	other.client.PostJSON("/api/v1/calls/"+c.id+"/declines", testkit.JSON{}).AssertNoContent()
	d.spoken(c.voice)
	assert.Contains(t, d.spoken(c.voice).Text, "nobody could pick up")
}

func TestCallersWaitTheirTurn(t *testing.T) {
	d := newCallDesk(t)
	owner := mate{client: d.d.Owner, member: d.d.TC.Workspace.Owner}
	screen := d.screen(d.d.TC.Owner, owner.member.ID)

	talking := d.asks()
	talking.stands("ringing")
	side := d.answers(owner, d.rings(screen))
	talking.stands("teammate")

	second := d.asks()
	first := second.stands("waiting").says
	assert.Equal(t, 1, first.Place)
	assert.Equal(t, "en/calm", first.Voice)
	assert.Contains(t, d.spoken(second.voice).Text, "keep your place")
	third := d.asksIn("fr")
	stands := third.stands("waiting").says
	assert.Equal(t, 2, stands.Place)
	assert.Empty(t, stands.Voice, "no recorded lines in French")
	assert.Nil(t, stands.Wait, "too few calls to tell")

	list := owner.client.GetJSON("/api/v1/calls/waiting").AssertOK()
	assert.Equal(t, second.id, list.String("data.0.id"))
	assert.Equal(t, third.id, list.String("data.1.id"))

	require.Eventually(t, func() bool {
		d.d.TC.Clock.Travel(time.Second)
		select {
		case <-second.voice.Closed():
			return true
		default:
			return false
		}
	}, callWait, 20*time.Millisecond, "the voice is hung up on")

	side.send(`{"type":"hangup"}`)
	d.passes(second.id, rangFor(owner.member.ID))
	require.Eventually(t, func() bool { return third.stands("waiting").says.Place == 2 }, callWait, time.Millisecond)
	side = d.answers(owner, second.id)
	second.stands("teammate")
	require.Eventually(t, func() bool { return third.stands("waiting").says.Place == 1 }, callWait, time.Millisecond)

	third.send(`{"type":"hangup"}`)
	left := d.passes(third.id, func(v models.VoiceCall) bool { return v.State == voicecalls.StateEnded })
	assert.Equal(t, "visitor", *left.EndReason)
	assert.Positive(t, d.endedData(*left.ConversationID).Waited)
	d.visitor = third.client
	seen := d.callEvents(models.PublicID(models.PrefixConversation, *left.ConversationID))
	assert.Equal(t, []string{"call.started", "call.ended"}, seen.names())
	assert.True(t, seen[1].Missed, "nobody's phone rang, and still nobody answered")
	side.send(`{"type":"hangup"}`)
	d.passes(second.id, func(v models.VoiceCall) bool { return v.State == voicecalls.StateEnded })
	owner.client.GetJSON("/api/v1/calls/waiting").AssertOK().AssertJSONPath("data", []any{})
}

/*
endedCall is what the timeline says about a call's end.
*/
type endedCall struct {
	Name   string
	Waited int64 `json:"waited_seconds"`
}

/*
endedData reads the end of the conversation's call from its timeline.
*/
func (d *callDesk) endedData(conv ids.UUID) endedCall {
	var out endedCall
	d.t.Helper()
	d.d.TC.InWorkspace(func(ctx context.Context) error {
		for _, m := range d.messages(ctx, conv) {
			var e endedCall
			if m.Type == "event" && json.Unmarshal(m.Event, &e) == nil && e.Name == "call.ended" {
				out = e
			}
		}
		return nil
	})
	return out
}

func TestAWaitingCallerMayBePickedFromTheList(t *testing.T) {
	d := newCallDesk(t)
	team := d.team()
	first := d.asks()
	first.stands("ringing")
	rung, other := team[0], team[1]
	if d.callOf(first.id).RungMemberIds[0] != rung.member.ID {
		rung, other = other, rung
	}
	access := func(to testkit.JSON) {
		d.d.Owner.PatchJSON("/api/v1/members/"+models.PublicID(models.PrefixMember, team[1].member.ID), to).AssertOK()
	}
	if other.member.ID == team[1].member.ID {
		access(testkit.JSON{"conversation_access": "assigned"})
		other.client.GetJSON("/api/v1/calls/waiting").AssertOK().AssertJSONPath("data", []any{})
		other.client.PostJSON("/api/v1/calls/"+first.id+"/answers", testkit.JSON{}).AssertStatus(409)
		access(testkit.JSON{"conversation_access": "all"})
	}
	d.answers(other, first.id)
	first.stands("teammate")
	assert.Equal(t, other.member.ID, *d.callOf(first.id).MemberID)
	rung.client.PostJSON("/api/v1/calls/"+first.id+"/answers", testkit.JSON{}).AssertStatus(409)
}

func TestALostCallerKeepsTheirPlace(t *testing.T) {
	d := newCallDesk(t)
	owner := mate{client: d.d.Owner, member: d.d.TC.Workspace.Owner}
	d.screen(d.d.TC.Owner, owner.member.ID)
	talking := d.asks()
	talking.stands("ringing")
	d.answers(owner, talking.id)

	lost := d.asks()
	lost.stands("waiting")
	behind := d.asks()
	assert.Equal(t, 2, behind.stands("waiting").says.Place)

	require.NoError(t, lost.conn.Close())
	d.passes(lost.id, func(v models.VoiceCall) bool { return v.AwayAt != nil })
	behind.client.PostJSON("/widget/v1/calls", testkit.JSON{"call_id": lost.id}).AssertNotFound()
	back := lost.client.PostJSON("/widget/v1/calls", testkit.JSON{"call_id": lost.id}).AssertCreated()
	again := d.join(back.String("data.token"))
	assert.Equal(t, 1, again.stands("waiting").says.Place)
	assert.Empty(t, d.voice.Calls, "no voice is paid for")
	d.d.TC.Clock.Travel(30 * time.Second)
	d.d.TC.Clock.Travel(31 * time.Second)
	clock.System().Sleep(200 * time.Millisecond)
	assert.NotEqual(t, voicecalls.StateEnded, d.callOf(lost.id).State, "the old socket lets go")

	require.NoError(t, behind.conn.Close())
	d.passes(behind.id, func(v models.VoiceCall) bool { return v.AwayAt != nil })
	gone := d.passes(behind.id, func(v models.VoiceCall) bool { return v.State == voicecalls.StateEnded })
	assert.Equal(t, "lost", *gone.EndReason)
	behind.client.PostJSON("/widget/v1/calls", testkit.JSON{"call_id": behind.id}).AssertNotFound()
}

func TestAWaitIsToldFromPastCalls(t *testing.T) {
	d := newCallDesk(t)
	owner := mate{client: d.d.Owner, member: d.d.TC.Workspace.Owner}
	d.screen(d.d.TC.Owner, owner.member.ID)
	talking := d.asks()
	talking.stands("ringing")
	d.answers(owner, talking.id)
	now := d.d.TC.Clock.Now()
	d.operator(`INSERT INTO voice_calls (id, workspace_id, widget_id, contact_id, provider, model, own_key, state,
		end_reason, started_at, answered_at, ended_at, created_at, updated_at)
		SELECT gen_random_uuid(), workspace_id, widget_id, contact_id, provider, model, own_key, 'ended', 'visitor',
			$1::timestamptz, $1::timestamptz, $1::timestamptz + interval '7 minutes', $1, $1
		FROM voice_calls, generate_series(1, 20)`, now.Add(-24*time.Hour))

	c := d.asks()
	stands := c.stands("waiting").says
	require.NotNil(t, stands.Wait)
	assert.Equal(t, 5, stands.Wait.Min)
	assert.Equal(t, 10, stands.Wait.Max)
}

func TestAnUnansweredCallersConversationIsAssigned(t *testing.T) {
	d := newCallDesk(t)
	d.d.Owner.PatchJSON("/api/v1/inboxes/"+d.d.InboxID(), testkit.JSON{
		"settings": testkit.JSON{"assignment": testkit.JSON{"mode": "round_robin"}},
	}).AssertOK()
	d.screen(d.d.TC.Owner, d.d.TC.Workspace.Owner.ID)
	c := d.asks()
	c.stands("ringing")
	d.d.TC.Drain()
	conv := *d.callOf(c.id).ConversationID
	assignee := func() *ids.UUID {
		var out *ids.UUID
		require.NoError(t, d.d.TC.Operator().QueryRow(t.Context(),
			"SELECT assignee_member_id FROM conversations WHERE id = $1", conv).Scan(&out))
		return out
	}
	assert.Nil(t, assignee(), "whoever answers gets it")
	require.NoError(t, c.conn.Write(t.Context(), websocket.Text, []byte(`{"type":"hangup"}`)))
	require.Eventually(t, func() bool { return assignee() != nil }, callWait, 20*time.Millisecond)
}
