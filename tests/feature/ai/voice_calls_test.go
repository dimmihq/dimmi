package ai_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/testkit"

	appbroadcasting "github.com/dimmihq/dimmi/app/broadcasting"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/jobs"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/tests"
)

func TestAgentAnswersACall(t *testing.T) {
	d := newCallDesk(t)
	d.llm.answer.Script(search("export"), reply("Open **Settings**, then choose Export [1]."))
	visitor, call := d.start()

	visitor.say("hello")
	assert.Equal(t, "hello", string(<-call.Heard))
	assert.Equal(t, contracts.VoiceStyleCalm, call.Request.Style)
	assert.Contains(t, call.Request.Instructions, "You are Ada, the AI support agent at Lovelace")
	assert.NotContains(t, call.Request.Instructions, "{{")
	assert.Equal(t, []string{"en"}, call.Request.Expect.Languages)
	assert.Contains(t, call.Request.Expect.Names, "Lovelace", "a company's own name is in no dictionary")
	assert.Contains(t, call.Request.Reading, "text-to-speech engine")

	d.d.TC.Clock.Travel(time.Second)
	ask(call, "How do I export my data?")
	landed := visitor.until("conversation")
	assert.NotEmpty(t, landed.says.Conversation)
	answer := d.spoken(call)
	assert.Equal(t, "q1", answer.AskID)
	assert.Equal(t, "Open Settings, then choose Export.", answer.Text)

	call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventAudio, Audio: []byte("sound")}
	assert.Equal(t, "sound", visitor.until("sound").sound)
	call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventInterrupted}
	visitor.until("interrupted")
	call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventUsed, Usage: contracts.VoiceUsage{AudioInput: 700}}

	visitor.send(`{"type":"hangup"}`)
	ended := d.ended()
	assert.Equal(t, "visitor", *ended.EndReason)
	assert.Equal(t, int64(700), ended.CostMicros)
	lines := d.timeline(*ended.ConversationID)
	assert.Equal(t, "call.started", lines[0], "a new conversation opens with the call's start")
	assert.Contains(t, lines, "contact: How do I export my data?")
	assert.Contains(t, lines, "call.ended")
	seen := d.callEvents(landed.says.Conversation)
	assert.Equal(t, []string{"call.started", "call.ended"}, seen.names())
	assert.False(t, seen[1].Missed)
	assert.NotNil(t, seen[1].DurationSeconds)
	assert.Contains(t, sentText(d.llm.answer), "voice call")
}

func TestSlowAnswerIsAnnounced(t *testing.T) {
	d := newCallDesk(t)
	slow := reply("It ships today.")
	slow.Delay = 2 * time.Second
	d.llm.answer.Script(slow)
	_, call := d.start()

	ask(call, "Where is my order?")
	require.Eventually(t, func() bool {
		d.d.TC.Clock.Travel(500 * time.Millisecond)
		return len(call.Holds) >= 2
	}, callWait, 10*time.Millisecond)
	assert.Equal(t, 0, <-call.Holds, "the first time it says it is checking")
	assert.Equal(t, 1, <-call.Holds, "then that it still is")
	assert.Contains(t, d.spoken(call).Text, "ships today")
}

func TestUnclearSpeechIsNotAnswered(t *testing.T) {
	d := newCallDesk(t)
	d.llm.answer.Script(reply("It ships today."))
	_, call := d.start()
	hear := func(hearing contracts.VoiceHearing) string {
		call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventHeard, Text: "garbled"}
		call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventAsked, AskID: "q0", Hearing: hearing}
		return d.spoken(call).Text
	}

	assert.Contains(t, hear(contracts.VoiceHearingUnclear), "say it again")
	assert.Contains(t, hear(contracts.VoiceHearingUnclear), "closer to the microphone")
	assert.Contains(t, hear(contracts.VoiceHearingUnclear), "type it in this chat")
	assert.Empty(t, hear(contracts.VoiceHearingNothing))

	ask(call, "Where is my order?")
	assert.Contains(t, d.spoken(call).Text, "ships today")
	call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventAudio, Audio: make([]byte, 24000)}
	call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventInterrupted}
	assert.Contains(t, hear(contracts.VoiceHearingNothing), "ships today", "a noise does not lose the answer")
	assert.Empty(t, hear(contracts.VoiceHearingNothing))
	assert.NotContains(t, d.timeline(*d.call().ConversationID), "contact: garbled")
}

func TestWordsHeardInTheWrongLanguage(t *testing.T) {
	d := newCallDesk(t)
	d.llm.answer.Script(reply("Hi there."))
	_, call := d.start()

	for heard, account := range map[string]string{"哈喽": "Hello.", "Où est mon colis ?": "Where is my parcel?"} {
		call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventHeard, Text: heard}
		call.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventAsked, AskID: "q1", Text: account}
		d.spoken(call)
	}
	lines := d.timeline(*d.call().ConversationID)
	assert.Contains(t, lines, "contact: Hello.", "an English word was written down as Chinese")
	assert.Contains(t, lines, "contact: Où est mon colis ?", "the transcript counts when it can be right")
}

func TestTeammatePicksUpACall(t *testing.T) {
	d := newCallDesk(t)
	d.llm.answer.Script(handoffCall("customer_request"),
		reply("I'll get someone for you."))
	screen := d.d.TC.ListenAs(d.d.TC.Owner, d.d.TC.RealtimeURL())
	screen.Subscribe(appbroadcasting.WorkspaceChannel(d.d.TC.Workspace.Workspace.ID))
	screen.Subscribe(appbroadcasting.MemberChannel(d.d.TC.Workspace.Owner.ID))
	visitor, voice := d.start()

	ask(voice, "Can I talk to a person?")
	assert.Equal(t, "ringing", visitor.until("state").says.State)
	id := d.rings(screen)

	joined := d.d.Owner.PostJSON("/api/v1/calls/"+id+"/answers", testkit.JSON{}).AssertCreated()
	d.d.Owner.PostJSON("/api/v1/calls/"+id+"/answers", testkit.JSON{}).AssertStatus(409)
	teammate := d.join(joined.String("data.token"))
	assert.Len(t, teammate.until("state").says.Servers, 1)
	taken := visitor.until("state").says
	assert.Equal(t, "teammate", taken.State)
	assert.Equal(t, strings.Fields(d.d.TC.Owner.Name)[0], taken.Teammate.Name)
	assert.Len(t, taken.Servers, 1)

	visitor.send(`{"type":"signal","data":{"sdp":"offer"}}`)
	assert.Equal(t, "offer", teammate.until("signal").says.Data["sdp"])
	teammate.send(`{"type":"signal","data":{"sdp":"answer"}}`)
	assert.Equal(t, "answer", visitor.until("signal").says.Data["sdp"])

	assert.Equal(t, []string{"en"}, (<-d.scribes).Languages, "each side is written down in the languages to expect")
	assert.Equal(t, []string{"en"}, (<-d.scribes).Languages)
	visitor.say("My order is late.")
	teammate.say("Let me check that.")
	clock.System().Sleep(200 * time.Millisecond)
	teammate.send(`{"type":"hangup"}`)
	assert.Equal(t, "ended", visitor.until("state").says.State)
	require.Eventually(t, func() bool {
		d.d.TC.Clock.Travel(time.Second)
		return d.call().State == "ended"
	}, callWait, 50*time.Millisecond)

	ended := d.call()
	// The teammate's last words are saved by their own side, after the call ended.
	require.Eventually(t, func() bool {
		d.d.TC.Clock.Travel(time.Second)
		return slices.Contains(d.timeline(*ended.ConversationID), "member: Let me check that.")
	}, callWait, 50*time.Millisecond)
	assert.Equal(t, "teammate", *ended.EndReason)
	assert.Equal(t, d.d.TC.Workspace.Owner.ID, *ended.MemberID)
	lines := d.timeline(*ended.ConversationID)
	assert.Contains(t, lines, "call.answered")
	assert.Contains(t, lines, "contact: My order is late.")
	assert.Contains(t, lines, "conversation.assigned")
	seen := d.callEvents(models.PublicID(models.PrefixConversation, *ended.ConversationID))
	assert.Equal(t, []string{"call.started", "call.answered", "call.ended"}, seen.names())
	assert.Equal(t, strings.Fields(d.d.TC.Owner.Name)[0], seen[1].Teammate.Name)
	assert.False(t, seen[2].Missed)
	assert.NotContains(t, sentText(d.llm.answer), `"mode":"later"`, "a call rings now, whatever the office hours")
}

func TestAHandoffIsAskedForFirst(t *testing.T) {
	d := newCallDesk(t)
	d.llm.answer.Script(search("Jimmy"), handoffCall("unknown"),
		reply("I don't know that one. Shall I see if a teammate can pick up?"))
	visitor, voice := d.start()
	ask(voice, "Can you tell me anything about Jimmy?")
	assert.Contains(t, d.spoken(voice).Text, "Shall I see")
	assert.Equal(t, "agent", d.call().State, "no phone rings without a yes")
	assert.Contains(t, sentText(d.llm.answer), "customer_not_asked")
	assert.Contains(t, sentText(d.llm.answer), "Lovelace. When the customer seems to ask about a name you don't know")

	screen := d.d.TC.ListenAs(d.d.TC.Owner, d.d.TC.RealtimeURL())
	screen.Subscribe(appbroadcasting.WorkspaceChannel(d.d.TC.Workspace.Workspace.ID))
	screen.Subscribe(appbroadcasting.MemberChannel(d.d.TC.Workspace.Owner.ID))
	d.llm.answer.Script(handoffCall("customer_request"), reply("I'll see who can pick up."))
	ask(voice, "Yes please.")
	assert.Equal(t, "ringing", visitor.until("state").says.State)
	d.spoken(voice)

	visitor.say("wait")
	assert.Equal(t, "wait", string(<-voice.Heard), "the visitor can speak over the voice while it rings")
	ask(voice, "It is about my invoice.")
	assert.Empty(t, d.spoken(voice).Text, "nobody answers while the team is asked for")
	assert.Contains(t, d.timeline(*d.call().ConversationID), "contact: It is about my invoice.")
}

func TestWhatTheVoiceSaidIsKept(t *testing.T) {
	d := newCallDesk(t)
	visitor, voice := d.start()
	voice.Events <- contracts.VoiceEvent{
		Kind: contracts.VoiceEventRead, End: contracts.VoiceReadStrayed,
		Script: "It ships today.", Text: "Sure! Let me tell you about",
	}
	kept := d.d.TC.Table("voice_call_readings")
	voice.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventInterrupted}
	visitor.until("interrupted")

	job := &jobs.PruneAiTraces{DB: d.d.TC.App.DB, Clock: d.d.TC.Clock, PayloadRetentionDays: 30}
	require.NoError(t, job.Handle(t.Context(), nil))
	kept.AssertCount(1, testkit.Row{"spoken": "Sure! Let me tell you about"})
	d.d.TC.Clock.Travel(31 * 24 * time.Hour)
	require.NoError(t, job.Handle(t.Context(), nil))
	kept.AssertCount(0)
}

func TestNobodyPicksUpACall(t *testing.T) {
	handoff := func(d *callDesk) {
		d.llm.answer.Script(handoffCall("customer_request"),
			reply("I'll get someone for you."))
	}

	t.Run("nobody is there", func(t *testing.T) {
		d := newCallDesk(t)
		handoff(d)
		visitor, voice := d.start()
		ask(voice, "Can I talk to a person?")
		assert.Contains(t, d.spoken(voice).Text, "Nobody on the team can take a call right now.")
		voice.Events <- contracts.VoiceEvent{Kind: contracts.VoiceEventTurnDone}
		assert.Equal(t, "unanswered", visitor.until("closing").says.Reason)
		visitor.send(`{"type":"hangup"}`)
		ended := d.ended()
		assert.Equal(t, "unanswered", *ended.EndReason)
		seen := d.callEvents(models.PublicID(models.PrefixConversation, *ended.ConversationID))
		assert.True(t, seen[len(seen)-1].Missed)
	})

	t.Run("a phone rings with dimmi closed, unless its owner paused notifications", func(t *testing.T) {
		d := newCallDesk(t)
		handoff(d)
		api := httpclienttest.New(d.d.TC.App.HTTP).
			Stub("https://trydimmi.com/push/v1/*", httpclient.Response{Status: 201})
		k := testkit.BrowserPushKeys(t)
		d.d.Owner.PostJSON("/api/v1/push-subscriptions", testkit.JSON{
			"endpoint": "https://trydimmi.com/push/v1/phone", "purpose": "calls",
			"keys": testkit.JSON{"p256dh": k.P256dh, "auth": k.Auth},
		}).AssertCreated()
		visitor, voice := d.start()
		ask(voice, "Can I talk to a person?")
		assert.Equal(t, "ringing", visitor.until("state").says.State)
		require.Eventually(t, func() bool { return len(api.Sent()) == 1 }, callWait, 20*time.Millisecond)
		assert.Equal(t, "high", api.Sent()[0].Header.Get("Urgency"))
		assert.Equal(t, "20", api.Sent()[0].Header.Get("TTL"))
		visitor.send(`{"type":"hangup"}`)
		left := d.ended()
		assert.Equal(t, "visitor", *left.EndReason)
		seen := d.callEvents(models.PublicID(models.PrefixConversation, *left.ConversationID))
		assert.True(t, seen[len(seen)-1].Missed, "the visitor left while it rang")

		d.d.Owner.PatchJSON("/api/v1/notification-settings", testkit.JSON{
			"paused_until": d.d.TC.Clock.Now().Add(time.Hour).Format(time.RFC3339),
		}).AssertOK()
		handoff(d)
		_, voice = d.start()
		ask(voice, "Can I talk to a person?")
		assert.Contains(t, d.spoken(voice).Text, "Nobody on the team can take a call right now.")
	})

	t.Run("everyone declines", func(t *testing.T) {
		d := newCallDesk(t)
		handoff(d)
		screen := d.d.TC.ListenAs(d.d.TC.Owner, d.d.TC.RealtimeURL())
		screen.Subscribe(appbroadcasting.WorkspaceChannel(d.d.TC.Workspace.Workspace.ID))
		screen.Subscribe(appbroadcasting.MemberChannel(d.d.TC.Workspace.Owner.ID))
		visitor, voice := d.start()
		ask(voice, "Can I talk to a person?")
		assert.Equal(t, "ringing", visitor.until("state").says.State)
		d.spoken(voice)
		d.d.Owner.PostJSON("/api/v1/calls/"+d.rings(screen)+"/declines", testkit.JSON{}).AssertNoContent()
		assert.Contains(t, d.spoken(voice).Text, "nobody could pick up")
	})

	t.Run("nobody answers in time", func(t *testing.T) {
		d := newCallDesk(t)
		handoff(d)
		screen := d.d.TC.ListenAs(d.d.TC.Owner, d.d.TC.RealtimeURL())
		screen.Subscribe(appbroadcasting.WorkspaceChannel(d.d.TC.Workspace.Workspace.ID))
		screen.Subscribe(appbroadcasting.MemberChannel(d.d.TC.Workspace.Owner.ID))
		_, voice := d.start()
		ask(voice, "Can I talk to a person?")
		d.spoken(voice)
		id := d.rings(screen)
		d.passes(id, func(v models.VoiceCall) bool { return v.State == "agent" })
		assert.Contains(t, d.spoken(voice).Text, "nobody could pick up")
		d.d.Owner.PostJSON("/api/v1/calls/"+id+"/answers", testkit.JSON{}).AssertStatus(409)
	})
}

func TestACallInAConversationShowsInItsChat(t *testing.T) {
	d := newCallDesk(t)
	conv := d.visitor.PostJSON("/widget/v1/conversations", testkit.JSON{
		"client_id": ids.New().String(), "body": "Hi there",
	}).AssertCreated().String("data.id")
	assert.Empty(t, d.callEvents(conv))

	token := d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{"conversation_id": conv}).AssertCreated().
		String("data.token")
	assert.Empty(t, d.callEvents(conv), "a call whose microphone never opened leaves nothing")
	visitor := d.join(token)
	visitor.until("state")
	visitor.send(`{"type":"hangup"}`)
	d.ended()
	assert.Equal(t, []string{"call.started", "call.ended"}, d.callEvents(conv).names())

	token = d.d.TC.Client().PostJSON("/widget/v1/sessions", testkit.JSON{"app_id": d.widget}).AssertCreated().
		String("data.token")
	d.d.TC.Client().WithHeader("Authorization", "Bearer "+token).
		GetJSON("/widget/v1/conversations/" + conv + "/call-events").AssertNotFound()
	d.visitor.GetJSON("/widget/v1/conversations/"+conv+"/messages").AssertOK().
		AssertJSONPath("data.0.body", "Hi there").AssertJSONMissing("data.1")
}

func TestCallsStartOnlyWhereOffered(t *testing.T) {
	d := newCallDesk(t)

	d.setCalls(testkit.JSON{"calls_voice": "loud"}).AssertStatus(422)
	d.setCalls(testkit.JSON{"calls_enabled": false}).AssertOK()
	d.d.Owner.PostJSON("/api/v1/widget-settings/"+d.widget+"/preview", testkit.JSON{"calls_enabled": true}).
		AssertOK().AssertJSONPath("data.features.calls", true)
	d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertStatus(503)
	d.setCalls(testkit.JSON{"calls_enabled": true}).AssertOK()

	d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{"conversation_id": "conv_nope"}).AssertNotFound()
	token := d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertCreated().String("data.token")
	d.join(token)
	_, err := d.dial(token)
	require.Error(t, err, "a token opens a call once")
	_, err = d.dial("nonsense")
	require.Error(t, err)

	d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertCreated()
	d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertStatus(429)
}

func TestCallsStopWhenDimmiBlocksTheWorkspace(t *testing.T) {
	d := newCallDesk(t)
	block := func(at string) {
		d.operator("UPDATE workspaces SET calls_blocked_at = "+at+" WHERE id = $1", d.d.TC.Workspace.Workspace.ID)
	}
	available := func() string {
		return d.d.Owner.GetJSON("/api/v1/widget-settings").AssertOK().String("data.0.calls_available")
	}
	assert.Equal(t, "true", available())

	block("now()")
	assert.Equal(t, "false", available())
	d.setCalls(testkit.JSON{"calls_enabled": true}).AssertOK()
	d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertStatus(503)

	block("NULL")
	d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertCreated()
}

func TestCallsRunOnTheAIKeys(t *testing.T) {
	t.Run("the workspace's own key before the install's, never openrouter", func(t *testing.T) {
		d := tests.NewDesk(t, tests.WithEnv(googleKeyEnv, routerKeyEnv))
		stubProviders(d)
		on := func() (string, bool) {
			line, err := d.TC.App.CallLines.For(t.Context(), d.TC.Workspace.Workspace.ID)
			require.NoError(t, err)
			require.NotNil(t, line.Voice)
			provider, _ := line.Voice.Provider()
			return provider, line.Own
		}
		provider, own := on()
		assert.Equal(t, "gemini", provider)
		assert.False(t, own)

		connect(t, d, "openrouter")
		provider, own = on()
		assert.Equal(t, "gemini", provider)
		assert.False(t, own)

		id := connect(t, d, "openai")
		provider, own = on()
		assert.Equal(t, "openai", provider)
		assert.True(t, own)
		assert.Equal(t, id, coverageOf(t, d)["calls"])
	})

	t.Run("none without a key that can", func(t *testing.T) {
		d := tests.NewDesk(t, tests.WithEnv(routerKeyEnv))
		line, err := d.TC.App.CallLines.For(t.Context(), d.TC.Workspace.Workspace.ID)
		require.NoError(t, err)
		assert.Nil(t, line.Voice)
		assert.Equal(t, "off", coverageOf(t, d)["calls"])
	})
}
