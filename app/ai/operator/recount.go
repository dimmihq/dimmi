/*
|--------------------------------------------------------------------------
| The Number Of Suggestions
|--------------------------------------------------------------------------
|
| A model that made five suggestions over many turns writes that it made
| four or six. The suggestions stand right under its message, so a reader
| sees the mistake at once. The run knows the number, so it is put right
| in the message before anyone reads it.
|
*/

package operator

import (
	"regexp"
	"strconv"
	"strings"
)

/*
countWords are the numbers a message writes as words, from one up.
*/
const countWords = "one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve"

/*
countPattern finds how many suggestions a message says it made, or for
how many articles: "I suggested edits to four help articles".
*/
var countPattern = regexp.MustCompile(`(?i)\b((?:suggested|proposed|made|sent)\b[^.\n]{0,40}?\s)(` +
	countWords + `|\d{1,2})(\s(?:help |help[- ]center |suggested )?)(article|suggestion)s?\b`)

/*
recounted puts right how many suggestions the message says the run made.
A run that also wrote new articles keeps its words, since nothing tells
which of its articles a number counts.
*/
func (s *session) recounted(text string) string {
	articles := len(s.fixed())
	if articles == 0 || s.wroteNew() {
		return text
	}
	return countPattern.ReplaceAllStringFunc(text, func(found string) string {
		part := countPattern.FindStringSubmatch(found)
		count := len(s.proposed)
		if strings.EqualFold(part[4], "article") {
			count = articles
		}
		if count != 1 {
			part[4] += "s"
		}
		return part[1] + writtenLike(part[2], count) + part[3] + part[4]
	})
}

/*
wroteNew reports whether the run suggested an article that does not
exist yet.
*/
func (s *session) wroteNew() bool {
	for _, c := range s.proposed {
		for _, op := range Operations(c.Operations) {
			if op.Kind == KindArticleNew {
				return true
			}
		}
	}
	return false
}

/*
writtenLike writes a number as a word where the message had a word.
*/
func writtenLike(was string, count int) string {
	words := strings.Split(countWords, "|")
	if was[0] >= '0' && was[0] <= '9' || count > len(words) {
		return strconv.Itoa(count)
	}
	return words[count-1]
}
