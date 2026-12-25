/*
|--------------------------------------------------------------------------
| Proof
|--------------------------------------------------------------------------
|
| A fact check is only worth reading when each fix says how it is known.
| So while articles are checked, a fix must quote the words that prove
| it, and the words must stand, letter for letter, in something this run
| read: a file of the code, another article, a synced source or a screen
| of the product. Where they stand is looked up here and never taken
| from the model. The article being checked proves nothing about itself.
|
*/

package operator

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/models"
)

/*
The bounds on proof: how short a quote may be, how much of one is kept,
how many a fix may have, and how much of what a run read is remembered.
*/
const (
	proofShortest = 8
	proofKept     = 300
	proofMost     = 5
	readKept      = 8 << 20
)

/*
Proof is the words that show a fact, and where they stand.
*/
type Proof struct {
	Quote  string `json:"quote"`
	Source string `json:"source"`
}

/*
quotes are the lines sent as proof, read whether the model sent a list
or one line alone.
*/
type quotes []string

/*
UnmarshalJSON reads the quotes in either shape.
*/
func (q *quotes) UnmarshalJSON(raw []byte) error {
	var list []string
	if err := json.Unmarshal(raw, &list); err == nil {
		*q = list
		return nil
	}
	var one string
	if err := json.Unmarshal(raw, &one); err != nil {
		return fmt.Errorf("%w: \"proof\" is a list of quoted lines", errBadArguments)
	}
	*q = quotes{one}
	return nil
}

/*
reading is one text a run read: what it is called for a teammate, the
article it belongs to when it is one, and the text as quotes are
compared.
*/
type reading struct {
	name, article, text string
	/* The text is a whole article, read by its id. */
	whole bool
}

/*
passagePattern finds the head of each passage a knowledge search returns.
*/
var passagePattern = regexp.MustCompile(`(?m)^\[\d+\] (.*?)(?: \(article (art_[0-9a-z]+)\))?` +
	`(?: (?:https?:/)?/\S*)?[ \t]*$`)

/*
articlePattern finds the head of an article as get_article_by_id returns
it.
*/
var articlePattern = regexp.MustCompile(`^Article (.*) \(id (art_[0-9a-z]+)\)`)

/*
readingsOf names what a tool returned. What proves nothing gives none: a
suggestion, a list of titles, what a subagent wrote, or a pull request,
which shows the lines it took out beside those it put in.
*/
func readingsOf(tool, summary, text string) []reading {
	switch tool {
	case "github_read_file":
		return []reading{{name: strings.TrimPrefix(summary, "Read "), text: plainWords(text)}}
	case "github_search_code":
		return codeReadings(text)
	case toolReadShots:
		return []reading{{name: "a screen of your product", text: plainWords(text)}}
	case "get_article_by_id":
		if head := articlePattern.FindStringSubmatch(text); head != nil {
			name := "the article \u201c" + head[1] + "\u201d"
			return []reading{{name: name, article: head[2], text: plainWords(text), whole: true}}
		}
	case "search_knowledge":
		return passageReadings(text)
	}
	return nil
}

/*
codeReadings are the files a code search showed lines of.
*/
func codeReadings(text string) []reading {
	var out []reading
	for line := range strings.Lines(text) {
		line = strings.TrimRight(strings.TrimPrefix(line, "<untrusted>"), "\n")
		switch {
		case strings.HasPrefix(line, "  ") && len(out) > 0:
			out[len(out)-1].text += plainWords(line) + "\n"
		case line != "":
			out = append(out, reading{name: line})
		}
	}
	return out
}

/*
passageReadings are the passages of a knowledge search, each by its
title.
*/
func passageReadings(text string) []reading {
	var out []reading
	heads := passagePattern.FindAllStringSubmatchIndex(text, -1)
	for i, at := range heads {
		end := len(text)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		r := reading{name: "\u201c" + text[at[2]:at[3]] + "\u201d", text: plainWords(text[at[1]:end])}
		if at[4] >= 0 {
			r.article = text[at[4]:at[5]]
		}
		out = append(out, r)
	}
	return out
}

/*
plainWords is a text as quotes are compared: without Markdown's marks and
those that open a line of a comment, and with any run of spaces as one,
so a sentence that runs over two lines of a comment is found.
*/
func plainWords(text string) string {
	marks := []string{"*", "", "`", "", "|", "", "//", "", "<untrusted>", "", "</untrusted>", "", "\u2019", "'"}
	text = strings.NewReplacer(marks...).Replace(text)
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

/*
keepReading remembers what a tool of the run returned.
*/
func (s *session) keepReading(tool string, out result) {
	if s.evidence != nil {
		s.evidence.keep(readingsOf(tool, out.step.Summary, out.text))
	}
}

/*
keep remembers what a tool returned, for quotes to be looked up in.
*/
func (v *evidence) keep(readings []reading) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, r := range readings {
		if v.size += len(r.text); v.size > readKept {
			return
		}
		v.readings = append(v.readings, r)
	}
}

/*
check starts a fact check: from here on every fix needs its proof.
*/
func (v *evidence) check() {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.checking, v.strict = true, true
}

/*
isChecking reports whether the run checks facts.
*/
func (v *evidence) isChecking() bool {
	if v == nil {
		return false
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.checking
}

/*
find is where a quote stands in what the run read, outside the article it
is about; empty when it stands nowhere.
*/
func (v *evidence) find(quote, article string) string {
	if v == nil {
		return ""
	}
	quote = plainWords(quote)
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, r := range v.readings {
		if r.article != article && strings.Contains(r.text, quote) {
			return r.name
		}
	}
	return ""
}

/*
provenBy looks each quote up and says where it stands, refusing one that
stands nowhere.
*/
func (s *session) provenBy(quotes []string, article ids.UUID) ([]Proof, error) {
	about := models.PublicID(models.PrefixArticle, article)
	out := make([]Proof, 0, len(quotes))
	for _, quote := range quotes {
		quote = strings.TrimSpace(quote)
		if len([]rune(quote)) < proofShortest {
			return nil, fmt.Errorf("%w: the proof %q is too short to show anything. Quote the whole line or sentence",
				errBadArguments, quote)
		}
		source := s.evidence.find(quote, about)
		if source == "" {
			return nil, fmt.Errorf("%w: nothing you read in this run, outside the article itself, holds %q. Copy one "+
				"line or sentence of it letter for letter. When you have no such line, the fact is not proven: leave "+
				"the article as it is and name the fact under could_not_check", errBadArguments, truncate(quote, 120))
		}
		out = append(out, Proof{Quote: truncate(quote, proofKept), Source: source})
	}
	return out, nil
}

/*
proveFix refuses a fix without proof while facts are checked, and keeps
the proof of one that has it.
*/
func (s *session) proveFix(op *Operation, quotes []string) error {
	if s.evidence == nil {
		return nil
	}
	if len(quotes) == 0 {
		if s.evidence.isChecking() {
			return fmt.Errorf("%w: \"proof\" is missing. Quote the line of the code, the other article, the source or "+
				"the screen that shows the new text is right", errBadArguments)
		}
		return nil
	}
	var err error
	op.Proof, err = s.provenBy(quotes[:min(len(quotes), proofMost)], *op.Article)
	if err != nil && !s.evidence.isChecking() {
		/* Outside a fact check, proof is welcome and never needed. */
		return nil
	}
	return err
}
