/*
|--------------------------------------------------------------------------
| Operator Report Requests
|--------------------------------------------------------------------------
|
| What the API accepts when a teammate reports an answer Operator wrote.
|
*/

package requests

/*
ReportOperatorMessageRequest is the input of POST
/operator/threads/{thread}/messages/{message}/reports: why the answer
is reported, and what the teammate wrote about it.
*/
type ReportOperatorMessageRequest struct {
	Thread  string `path:"thread"`
	Message string `path:"message"`
	Body    struct {
		Reason  string `json:"reason"            validate:"required,oneof=offensive wrong private other"`
		Details string `json:"details,omitempty" validate:"omitempty,max=2000"`
	}
}
