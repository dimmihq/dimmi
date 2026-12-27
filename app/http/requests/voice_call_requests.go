/*
|--------------------------------------------------------------------------
| Voice Call Requests
|--------------------------------------------------------------------------
|
| Inputs of the routes a visitor starts a call on and a teammate answers
| one on. The sound itself goes over the call's own socket.
|
*/

package requests

/*
StoreWidgetCallRequest is the input of POST /widget/v1/calls.
Conversation is the one the call goes on in; none starts a new one with
the first words said. Call is one the visitor waits in whose connection
broke: they go back to their place in the queue.
*/
type StoreWidgetCallRequest struct {
	Body struct {
		_              struct{} `additionalProperties:"true"`
		ConversationID *string  `json:"conversation_id,omitempty" maxLength:"64"`
		CallID         *string  `json:"call_id,omitempty" maxLength:"64"`
	}
}

/*
VoiceCallRequest names one call.
*/
type VoiceCallRequest struct {
	Call string `path:"call"`
}
