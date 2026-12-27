/*
|--------------------------------------------------------------------------
| Operator Agent Actions
|--------------------------------------------------------------------------
|
| Operator, the team's own agent: the engine that answers teammates and
| applies the changes they approve, and the actions the API serves for
| its settings, threads, changesets and memories.
|
*/

package app

import (
	"github.com/dimmihq/dimmi/app/actions/operatorchat"
	"github.com/dimmihq/dimmi/app/actions/operatorslack"
	"github.com/dimmihq/dimmi/app/ai/operator"
)

/*
OperatorAgentActions groups Operator's engine and actions.
*/
type OperatorAgentActions struct {
	Engine     *operator.Engine
	Settings   *operatorchat.Settings
	Threads    *operatorchat.Threads
	Reports    *operatorchat.Reports
	Changesets *operatorchat.Changesets
	Memories   *operatorchat.Memories
	Usage      *operatorchat.Usage
	Routines   *operatorchat.Routines
	Agents     *operatorchat.Agents

	// SlackChannels keeps the Slack channel where Operator answers the
	// whole team; nil when Slack is not set up.
	SlackChannels *operatorslack.Channels
}
