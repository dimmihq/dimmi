/*
|--------------------------------------------------------------------------
| Written Schema Texts: Fact Checks
|--------------------------------------------------------------------------
|
| What each field of an article's fact check, and of the proof of a
| suggested fix, means.
|
*/

package mcpserver

/*
schemaTextsFactChecks returns the texts of fact checks and their proof.
*/
func schemaTextsFactChecks() map[string]map[string]string {
	return map[string]map[string]string{
		"FactCheck": {
			"checked_at": "When Operator last checked the article's facts.",
			"outdated":   "True when the article's text changed since the check.",
			"result": "What came of the check: right (every fact it could check holds), wrong (at least " +
				"one did not, and a fix was suggested) or unsure (it could check none).",
		},
		"OperatorProof": {
			"quote":  "The line that shows the fix is right, word for word.",
			"source": "Where the line stands, such as a file of your code, another article or your product.",
		},
	}
}
