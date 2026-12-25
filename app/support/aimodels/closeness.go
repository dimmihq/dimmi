/*
|--------------------------------------------------------------------------
| How Close Is Close Enough
|--------------------------------------------------------------------------
|
| Every embedding model scores closeness on its own scale. Voyage and
| OpenAI put a passage that answers near 0.45 and an unrelated one under
| 0.27; Gemini puts them near 0.75 and 0.55. One minimum for all of them
| hides good passages on some models and lets everything through on
| others, so each model measured has its own.
|
*/

package aimodels

import "strings"

/*
MinCloseness is the least cosine similarity at which a passage found
with the model is worth reading, and whether the model was measured. The
model is named as a search reports it: "provider:model@size".
*/
func MinCloseness(modelKey string) (float64, bool) {
	_, model, _ := strings.Cut(modelKey, ":")
	model, _, _ = strings.Cut(model, "@")
	switch {
	case strings.HasPrefix(model, "voyage-4"), strings.HasPrefix(model, "text-embedding-3-"):
		return 0.30, true
	case model == "gemini-embedding-2":
		return 0.65, true
	}
	return 0, false
}
