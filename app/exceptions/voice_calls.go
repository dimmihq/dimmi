/*
|--------------------------------------------------------------------------
| Voice Call Failures
|--------------------------------------------------------------------------
|
| Why a voice call does not start, or is not a teammate's to answer.
|
*/

package exceptions

import "github.com/dimmihq/dimmi/framework/fault"

/*
Failures of voice calls.
*/
var (
	ErrCallsUnavailable = fault.New(fault.Unavailable, "calls_unavailable",
		"Calls are not available right now. Send a message instead.")
	ErrCallsBusy = fault.New(fault.RateLimited, "calls_busy",
		"Too many calls are going on. Try again in a few minutes, or send a message.")
	ErrCallTaken = fault.New(fault.Conflict, "call_taken",
		"Someone else answered this call, or it ended.")
)
