/*
|--------------------------------------------------------------------------
| Voice Calls In The API's Documents
|--------------------------------------------------------------------------
|
| How the routes of a voice call and the call they answer with are
| explained. None of them is a tool: a call needs a microphone.
|
*/

package mcpserver

/*
messengerDocsFromWidgetCallsStore returns the entry of widget.calls.store.
*/
func messengerDocsFromWidgetCallsStore() map[string]Doc {
	return map[string]Doc{
		"widget.calls.store": {
			Title: "Start a voice call",
			Use: "Starts a voice call between the visitor and the AI agent, and answers with the address of the " +
				"call's own socket. Needs a messenger session, and calls turned on for the messenger. Answers " +
				"calls_unavailable when the messenger takes no calls or the agent can't answer now, and calls_busy " +
				"when too many calls are going on. What is said is saved as messages of the conversation.",
			Returns: "the call, with the address and the one-time token of its socket.",
			Params: map[string]string{
				"conversation_id": "Id of the visitor's conversation the call goes on in, such as conv_8f3k2m. Leave " +
					"it out to start a new one with the first words said.",
			},
		},
	}
}

/*
catalogVoiceCalls returns the entries of the routes a teammate answers a
call on.
*/
func catalogVoiceCalls() map[string]Doc {
	return map[string]Doc{
		"calls.answers.store": {
			Title: "Answer a voice call",
			Use: "Takes a visitor's voice call that is ringing for you and assigns you its conversation. The " +
				"first teammate to answer gets the call; it answers call_taken after that.",
			Returns: "the call, with the address and the one-time token of its socket.",
			Params:  map[string]string{"call": "Id of the ringing call, such as call_8f3k2m."},
		},
		"calls.declines.store": {
			Title:  "Decline a voice call",
			Use:    "Stops a visitor's voice call ringing for you. It goes on ringing for the others it rings for.",
			Params: map[string]string{"call": "Id of the ringing call, such as call_8f3k2m."},
		},
	}
}

/*
voiceCallTexts explains the fields of a call.
*/
func voiceCallTexts() map[string]map[string]string {
	return map[string]map[string]string{
		"VoiceCall": {
			"conversation_id": "Id of the conversation the call goes on in. Null until the visitor says something " +
				"when the call starts a new one.",
			"protocol": "The first WebSocket subprotocol to offer when opening the socket.",
			"token": "Opens the socket once, within a minute. Offer it as the second WebSocket subprotocol, never " +
				"in the address.",
			"url": "The address of the call's WebSocket.",
		},
	}
}
