/*
|--------------------------------------------------------------------------
| Written Words, Spoken
|--------------------------------------------------------------------------
|
| The agent is told to write for the ear, but a reply is still Markdown
| and may carry source markers and links. None of that is said aloud.
|
*/

package voicecalls

import (
	"regexp"
	"strings"
	"sync"
)

/*
speechRule takes one kind of markup out of a reply.
*/
type speechRule struct {
	find *regexp.Regexp
	with string
}

/*
speechRules run in order: a link leaves its words, a bare address and a
source marker nothing, and emphasis, headings and bullets their text.
*/
//nolint:gochecknoglobals // Patterns compiled once and never changed.
var speechRules = sync.OnceValue(func() []speechRule {
	return []speechRule{
		{regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`), "$1"},
		{regexp.MustCompile(`https?://\S+`), ""},
		{regexp.MustCompile(`\s?\[\d+(?:,\s*\d+)*\]`), ""},
		{regexp.MustCompile("[*_`]{1,3}([^*_`]+)[*_`]{1,3}"), "$1"},
		{regexp.MustCompile(`(?m)^\s*(?:#{1,6}|[-*+>]|\d+[.)])\s+`), ""},
		{regexp.MustCompile(`\s+`), " "},
	}
})

/*
plain is a reply as it is said.
*/
func plain(reply string) string {
	for _, rule := range speechRules() {
		reply = rule.find.ReplaceAllString(reply, rule.with)
	}
	return strings.TrimSpace(reply)
}
