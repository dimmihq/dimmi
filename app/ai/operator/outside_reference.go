/*
|--------------------------------------------------------------------------
| The Automation Reference For Other Agents
|--------------------------------------------------------------------------
|
| An agent a teammate connected builds whole workflows and series
| itself, instead of suggesting edits the way Operator does. It reads
| the same reference Operator reads, written from the checker's own
| registries, without the part about Operator's edit tools, and with the
| shape of a whole definition and a small one to start from.
|
*/

package operator

import (
	"strings"

	"github.com/dimmihq/dimmi/app/actions/series"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
WorkflowExample is a small whole workflow definition.
*/
const WorkflowExample = `{"schema":1,"trigger":"conversation.first_message","steps":[
{"kind":"branch","paths":[
{"label":"Urgent","condition":{"field":"conversation.priority","op":"eq","value":"urgent"},
"steps":[{"kind":"note","settings":{"text":"Urgent, answer first."}}]},
{"outcome":"else","steps":[{"kind":"message","settings":{"text":"Thanks {{contact.first_name}}, we are on it."}}]}
]}]}`

/*
SeriesExample is a small whole series definition.
*/
const SeriesExample = `{"entry":{"event":"signed_up","reentry":{"kind":"once"}},"exit":{"on_reply":true},
"nodes":[{"id":"entry","kind":"entry"},
{"id":"wait-1","kind":"wait","settings":{"mode":"duration","amount":1,"unit":"days"}},
{"id":"email-1","kind":"email","settings":{"subject":"Welcome","body":"Hello {{contact.first_name}}"}}],
"edges":[{"from":"entry","path":"next","to":"wait-1"},{"from":"wait-1","path":"next","to":"email-1"}]}`

/*
WorkflowGuide is what an outside agent reads to write a whole workflow.
*/
func WorkflowGuide() string {
	return howItWorks(taskWorkflows) + "\n\nA whole definition, called spec, such as:\n" + WorkflowExample +
		"\nBesides trigger and steps it may set trigger_settings, channels, audience, schedule {mode: any, open or " +
		"closed, schedule_id}, reentry {mode, cooldown} and exclusive.\n\n" + workflowKinds("")
}

/*
SeriesGuide is what an outside agent reads to write a whole series.
*/
func SeriesGuide() string {
	return howItWorks(taskSeries) + "\n\nA whole definition, called spec, is " + shapeOf[series.Spec]() +
		", such as:\n" + SeriesExample + "\n\n" + seriesKinds()
}

/*
howItWorks is the first part of a how-to, before the ones about
Operator's own tools.
*/
func howItWorks(task string) string {
	text, _, _ := strings.Cut(prompts.Task(task, nil), "\n\nHow to change one:")

	return text
}
