/*
|--------------------------------------------------------------------------
| Statements
|--------------------------------------------------------------------------
|
| Asked to check an article, a model picks a few facts it finds easy and
| calls the rest fine. So what there is to check is listed here, not by
| the model: every sentence, list item and table row that gives a
| number, names something on screen or says what always or never happens.
| Each has a number, and each must be answered.
|
*/

package operator

import (
	"fmt"
	"regexp"
	"strings"
)

/*
statementsMost is how many statements of one article are checked.
*/
const statementsMost = 40

/*
factual finds what makes a sentence worth checking: a number, a name in
bold or code, how often something happens, or a rule without exceptions.
*/
var factual = regexp.MustCompile("(?i)\\d|\\*\\*[^*]+\\*\\*|`[^`]+`|" +
	`\b(?:once|twice|every|daily|hourly|weekly|monthly|default|only|always|never|cannot|can't|must|automatically)\b`)

/*
sentenceEnd finds where one sentence ends and the next starts.
*/
var sentenceEnd = regexp.MustCompile(`([.!?])\s+([A-Z*\x60"“])`)

/*
listMark finds what opens a list item.
*/
var listMark = regexp.MustCompile(`^(?:[-*+]|\d+[.)])\s+`)

/*
statementsOf lists what an article states, in its order.
*/
func statementsOf(body string) []string {
	var out []string
	fenced := false
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		heading := i+1 < len(lines) && tableRule.MatchString(lines[i+1]) && strings.Contains(line, "|")
		if fenced || line == "" || heading || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "![") ||
			tableRule.MatchString(line) {
			continue
		}
		for _, s := range sentences(line) {
			if factual.MatchString(notFigures.ReplaceAllString(s, " ")) && len(out) < statementsMost {
				out = append(out, s)
			}
		}
	}
	return out
}

/*
sentences splits a line into its sentences. A table's row stays whole.
*/
func sentences(line string) []string {
	if strings.HasPrefix(line, "|") {
		return []string{line}
	}
	line = listMark.ReplaceAllString(line, "")
	return strings.Split(sentenceEnd.ReplaceAllString(line, "$1\n$2"), "\n")
}

/*
numbered writes statements as a numbered list.
*/
func numbered(statements []string) string {
	var b strings.Builder
	for i, s := range statements {
		fmt.Fprintf(&b, "%d. %s\n", i+1, s)
	}
	return strings.TrimSpace(b.String())
}

/*
codeSpan finds words in code marks.
*/
var codeSpan = regexp.MustCompile("`[^`\n]*`")

/*
unbacked are the figures of a statement that no quote gives, in the same
unit or another. A quote that spells a figure out in another way is rare,
and then the statement counts as not checked, never as wrong. A one is
left out: code writes a minute and not one minute. So is an example in
code marks, such as `1,250`, which no source holds.
*/
func unbacked(statement string, quotes []string) []string {
	v := &evidence{}
	for _, q := range quotes {
		v.saw(q)
	}
	var out []string
	statement = codeSpan.ReplaceAllString(notFigures.ReplaceAllString(statement, " "), " ")
	for _, f := range figurePattern.FindAllString(statement, -1) {
		if f != "1" && !v.backs(strings.NewReplacer(",", "", "_", "").Replace(f)) {
			out = append(out, f)
		}
	}
	return out
}
