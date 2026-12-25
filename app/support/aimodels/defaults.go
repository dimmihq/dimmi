/*
|--------------------------------------------------------------------------
| Default Models
|--------------------------------------------------------------------------
|
| A workspace on the built-in provider starts answering without choosing
| anything, so a fresh agent needs a model picked for it. The pick is the
| cheapest model that answers well among the families the install can
| actually serve, never one nothing upstream would answer.
|
*/

package aimodels

/*
DefaultAnswer is the model a fresh agent answers with on the built-in
provider: GPT-6 Luna when the install has an OpenAI upstream, Claude
Haiku 5.5 when it has only Anthropic, GLM 5.3 Flash when it has only
open-weight models, SubQ Savant 1.4 when it has only SubQ, Inkling 2
Small when it has only Thinking Machines, Gemini 3.8 Flash when it has
only Google, Muse Ember 1.1 when it has only Meta, and empty when it has
none.
*/
func DefaultAnswer(served func(Entry) bool) string {
	order := []string{
		"gpt-6-luna", "claude-haiku-5-5", "glm-5.3-flash", "subq-savant-1.4", "inkling-2-small",
		"gemini-3.8-flash", "muse-ember-1.1",
	}
	for _, id := range order {
		if e := Find(Managed(), id); e != nil && served(*e) {
			return id
		}
	}
	return ""
}
