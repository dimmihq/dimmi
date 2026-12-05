/*
|--------------------------------------------------------------------------
| Slack Discussion Requests
|--------------------------------------------------------------------------
|
| Reading a conversation's discussions in Slack and starting one: the
| internal room it goes to and, if the teammate wants, a few words of
| their own.
|
*/

package requests

/*
SlackDiscussionsRequest is the input of GET
/conversations/{conversation}/slack-discussions.
*/
type SlackDiscussionsRequest struct {
	Conversation string `path:"conversation"`
}

/*
StartSlackDiscussionRequest is the input of POST
/conversations/{conversation}/slack-discussions.
*/
type StartSlackDiscussionRequest struct {
	Conversation string `path:"conversation"`
	Body         struct {
		RoomID  string  `json:"room_id"           validate:"required,max=64"`
		Message *string `json:"message,omitempty" validate:"omitempty,max=4000"`
	}
}
