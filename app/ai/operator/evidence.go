/*
|--------------------------------------------------------------------------
| Figures With A Source
|--------------------------------------------------------------------------
|
| A model that sees a limit named in a diff but not its value is tempted
| to fill the value in itself, or to leave a blank for somebody to fill.
| Nobody watches a routine's run, so an edit to an article is checked
| before it becomes a suggestion: every figure it adds must be in the
| article already or in something the run read, allowing for a unit
| written another way, and it may hold no blank.
|
*/

package operator

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/dimmihq/dimmi/framework/ids"
)

/*
evidence is every figure a run has read, shared by the main agent and
its subagents, and the texts it read them in. Strict refuses an edit
that adds a figure nothing says, as a routine's always is; checking
also asks each fix for its proof.
*/
type evidence struct {
	mu      sync.Mutex
	figures map[string]bool
	/* An edit was refused, and the model was told once not to drop the rest of it. */
	refused, reminded bool
	strict, checking  bool
	/* A large pull request was read, and the articles left as they are were asked about once. */
	large, asked bool
	/* How many affected articles were open when the run was last kept from closing, and from answering. */
	heldAt     int
	heldAnswer bool
	/* What a large pull request changed for each article, and how often that was brought up again. */
	marked   []marked
	recalls  int
	digests  map[string]*digest
	readings []reading
	/* While articles are checked: the answers so far, how often they were sent back, and what came of each. */
	answers  map[ids.UUID]map[int]answer
	sentBack map[ids.UUID]int
	verdicts map[ids.UUID]verdict
	size     int
}

/*
figurePattern finds a number, however its thousands are written.
*/
var figurePattern = regexp.MustCompile(`\d+(?:[,_]\d+)*(?:\.\d+)?`)

/*
blankPattern finds words in square brackets; what follows tells a link
or a reference from a blank.
*/
var blankPattern = regexp.MustCompile(`\[[^\]\[\n]{3,80}\][(\[:]?`)

/*
notFigures finds the numbers of an article that state nothing: those in
a link's or picture's address, and those that number a list.
*/
var notFigures = regexp.MustCompile(`(?m)\]\([^)\s]*|https?://\S+|^\s*\d+[.)]\s`)

/*
figuresIn lists the figures of an article, without the marks between
their thousands. A lone digit is left out: it is usually a count of
steps, which no source states.
*/
func figuresIn(text string) []string {
	var out []string
	text = notFigures.ReplaceAllString(text, " ")
	for _, found := range figurePattern.FindAllString(text, -1) {
		plain := strings.NewReplacer(",", "", "_", "").Replace(found)
		if len(plain) > 1 {
			out = append(out, plain)
		}
	}
	return out
}

/*
saw keeps the figures of something the run read.
*/
func (v *evidence) saw(text string) {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.figures == nil {
		v.figures = map[string]bool{}
	}
	for _, f := range figurePattern.FindAllString(text, -1) {
		v.figures[strings.NewReplacer(",", "", "_", "").Replace(f)] = true
	}
}

/*
unitSteps are how far apart two ways of writing one amount are: seconds
and minutes, hours and days, bytes and megabytes, cents and dollars.
*/
func unitSteps() []float64 {
	return []float64{
		7, 24, 60, 100, 1000, 1024, 1440, 3600, 86_400, 604_800, 1_000_000, 1 << 20, 60_000, 3_600_000,
		86_400_000, 1 << 30,
	}
}

/*
backs reports whether the run read a figure, or the same amount in
another unit.
*/
func (v *evidence) backs(figure string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.figures[figure] {
		return true
	}
	n, err := strconv.ParseFloat(figure, 64)
	if err != nil {
		return false
	}
	for _, step := range unitSteps() {
		if v.figures[plainFigure(n*step)] || v.figures[plainFigure(n/step)] {
			return true
		}
	}
	return false
}

/*
plainFigure writes a number as figuresIn does.
*/
func plainFigure(n float64) string {
	return strconv.FormatFloat(n, 'f', -1, 64)
}

/*
isStrict reports whether an edit's figures must have been read.
*/
func (v *evidence) isStrict() bool {
	if v == nil {
		return false
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.strict
}

/*
unsupported refuses an edit that leaves a blank or adds a figure the run
never read, telling the model what to do about it.
*/
func (s *session) unsupported(current, body string) error {
	if !s.evidence.isStrict() {
		return nil
	}
	for _, blank := range blankPattern.FindAllString(body, -1) {
		if strings.HasSuffix(blank, "]") && !strings.Contains(current, blank) {
			s.evidence.refused = true
			return fmt.Errorf("%w: %q is a blank, and readers would see it as it is. Look the value up, such as by "+
				"reading the file that sets it. If you cannot find it, send the edit again with everything else and "+
				"without this sentence, and say in the reason what a person must look up", errBadArguments, blank)
		}
	}
	known := map[string]bool{}
	for _, f := range figuresIn(current) {
		known[f] = true
	}
	for _, f := range figuresIn(body) {
		if !known[f] && !s.evidence.backs(f) {
			s.evidence.refused = true
			return fmt.Errorf("%w: nothing you read in this run says %s. Find where it is set and read it "+
				"there, such as by searching the code for its name. If you cannot find it, send the edit again "+
				"with everything else and without this value, and say in the reason what a person must look up; "+
				"never guess a value", errBadArguments, f)
		}
	}
	return nil
}
