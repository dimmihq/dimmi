/*
|--------------------------------------------------------------------------
| Large Pull Requests
|--------------------------------------------------------------------------
|
| A pull request that changes hundreds of files does not fit in one
| reading, and a run that reads the start of it misses the rest without
| knowing. So a large one is split here, not by the model: its files are
| dealt into parts, folder by folder, and a small model reads every part
| at the same time and lists what customers would notice. The run works
| from those lists. What nobody read is named, so it is never taken for
| read. The help articles are then read against the whole list, each on
| its own (affected.go).
|
*/

package operator

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/dimmihq/dimmi/framework/database"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
The bounds of reading a large pull request: how much one reader gets,
how much of one file, how many readers there are and how many read at
once, and how many unread files are named.
*/
const (
	partBytes      = 48 << 10
	partFileBytes  = 40 << 10
	maxParts       = 80
	partsAtOnce    = 8
	unreadNamed    = 40
	nothingNoticed = "Nothing customers would notice."
)

/*
pullPart is what one reader reads: some files' names and changes.
*/
type pullPart struct {
	texts []string
	files []string
	size  int
}

/*
add gives the reader one more file.
*/
func (p *pullPart) add(f PullFile, patch string) {
	p.files = append(p.files, f.Name)
	p.texts = append(p.texts,
		fmt.Sprintf("%s (%s, +%d -%d)\n%s\n\n", f.Name, f.Status, f.Additions, f.Deletions, patch))
	p.size += len(patch)
}

/*
halves deals a part into two smaller ones.
*/
func (p *pullPart) halves() [2]*pullPart {
	middle := len(p.files) / 2
	return [2]*pullPart{
		{texts: p.texts[:middle], files: p.files[:middle]}, {texts: p.texts[middle:], files: p.files[middle:]},
	}
}

/*
split is a pull request dealt into parts, and the files left out with
why.
*/
type split struct {
	parts  []*pullPart
	unread []string
}

/*
splitPull deals the files that count into parts, in the order of their
folders, so files that belong together are mostly read together.
*/
func splitPull(files []PullFile) split {
	files = slices.Clone(files)
	slices.SortStableFunc(files, func(a, b PullFile) int { return strings.Compare(a.Name, b.Name) })
	var out split
	var part *pullPart
	for _, f := range files {
		if internalFile(f.Name) {
			continue
		}
		if f.Patch == "" && f.Additions+f.Deletions > 0 {
			out.unread = append(out.unread, f.Name+" (too large for GitHub to show)")
			continue
		}
		patch := truncateBytes(f.Patch, partFileBytes)
		if part == nil || part.size+len(patch) > partBytes {
			if len(out.parts) == maxParts {
				out.unread = append(out.unread, f.Name)
				continue
			}
			part = &pullPart{}
			out.parts = append(out.parts, part)
		}
		if len(patch) < len(f.Patch) {
			out.unread = append(out.unread, f.Name+" (read in part)")
		}
		part.add(f, patch)
	}
	return out
}

/*
isLarge reports whether a pull request's changes are more than one
reading shows whole.
*/
func isLarge(files []PullFile) bool {
	total := 0
	for _, f := range files {
		if internalFile(f.Name) {
			continue
		}
		if len(f.Patch) > patchPerFile {
			return true
		}
		total += len(f.Patch)
	}
	return total > patchPerPull
}

/*
digest reads a large pull request in parts and writes what the readers
found, and what nobody read.
*/
func (e *Engine) digest(ctx context.Context, s *session, pull PullDetail) string {
	s.evidence.readLarge()
	dealt := splitPull(pull.Files)
	heading := fmt.Sprintf("title: %s\ndescription: %s\n\nThe changed files:\n\n", pull.Title,
		truncate(strings.TrimSpace(pull.Body), pullBodyInList))
	found := make([]partRead, len(dealt.parts))
	slots := make(chan struct{}, partsAtOnce)
	var wg sync.WaitGroup
	for i, part := range dealt.parts {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			found[i] = e.readFully(ctx, s, heading, part)
		})
	}
	wg.Wait()
	out := digested{of: len(pull.Files), more: pull.More}
	for i, one := range found {
		out.found = append(out.found, one.found...)
		out.failed = append(out.failed, one.failed...)
		out.read += len(dealt.parts[i].files) - len(one.failed)
	}
	out.unread = dealt.unread
	return out.String() + e.affected(ctx, s, out.found)
}

/*
digested is what came of reading a large pull request.
*/
type digested struct {
	found    []string
	read, of int
	unread   []string
	failed   []string
	more     bool
}

/*
String is what the run reads of it.
*/
func (d digested) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "This pull request is large, so its changes were read in parts. %d of its %d files were read; "+
		"tests, lockfiles and images were left out.\n\nWhat customers could notice:\n", d.read, d.of)
	if len(d.found) == 0 {
		b.WriteString("Nothing that was read.\n")
	} else {
		b.WriteString(untrusted(strings.Join(d.found, "\n")) + "\nEach line comes from a reader that saw only its " +
			"own part. Check a label or a number in the merged code before you put it in an article.\n")
	}
	if len(d.failed) > 0 {
		b.WriteString("\nReading these FAILED, which may pass. Suggest what the list above holds, and keep this " +
			"pull request out of processed_prs and last_merged_at before it, so the next run reads it again:\n" +
			untrusted(strings.Join(d.failed[:min(len(d.failed), unreadNamed)], "\n")) + "\n")
	}
	if len(d.unread) == 0 && !d.more {
		return b.String()
	}
	named := d.unread[:min(len(d.unread), unreadNamed)]
	b.WriteString("\nNOT read. Read the ones that may matter with github_read_file, and say in your message " +
		"which were not read:\n" + untrusted(strings.Join(named, "\n")))
	if d.more || len(named) < len(d.unread) {
		b.WriteString("\nand more files that are not listed here")
	}
	return b.String()
}

/*
partRead is what readers found in a part, and the files they could not
read.
*/
type partRead struct {
	found  []string
	failed []string
}

/*
readFully reads a part to its end. A reader that has more to say than
fits in one answer gives way to two, each with half of the files.
*/
func (e *Engine) readFully(ctx context.Context, s *session, heading string, part *pullPart) partRead {
	text, cut := e.readPart(ctx, s, heading+strings.Join(part.texts, ""))
	if cut && len(part.files) > 1 {
		var out partRead
		for _, half := range part.halves() {
			one := e.readFully(ctx, s, heading, half)
			out.found, out.failed = append(out.found, one.found...), append(out.failed, one.failed...)
		}
		return out
	}
	if cut {
		/* The last line may stop in the middle. */
		text = text[:max(strings.LastIndex(text, "\n"), 0)]
	}
	switch {
	case text == "":
		return partRead{failed: part.files}
	case strings.HasPrefix(text, nothingNoticed):
		return partRead{}
	}
	return partRead{found: []string{text}}
}

/*
readPart has a small model list what customers would notice in one part.
*/
func (e *Engine) readPart(ctx context.Context, s *session, changes string) (string, bool) {
	return e.readOnce(ctx, s, taskReadChanges, changes)
}

/*
readOnce has a small model read a text for one task, without tools. Its
answer is empty when it could not, and it reports whether the answer was
cut short. It is a run of its own, so its cost is counted once.
*/
func (e *Engine) readOnce(ctx context.Context, s *session, task, changes string) (string, bool) {
	part := *s
	part.model, part.reads = lightModel(s), true
	part.question, part.history, part.memories, part.looking = changes, nil, nil, ""
	part.steps, part.proposed, part.tally, part.toolCalls = nil, nil, tally{}, 0
	part.settings.Effort = contracts.EffortLow
	part.closing, part.failure, part.layer, part.gallery = false, nil, nil, nil
	err := e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		part.run, err = e.startRun(ctx, models.New(tx), &part)
		return err
	})
	if err != nil {
		unsaved(ctx, "run_save_failed", err)
		return "", false
	}
	out, err := e.generateWithRetry(ctx, &part, prompt{
		system:   prompts.Task(task, nil),
		messages: []contracts.ChatMessage{{Role: contracts.ChatRoleUser, Parts: textParts(untrusted(changes))}},
	}, nil)
	status := "done"
	if err != nil {
		status = statusOf(err)
	}
	saveErr := e.DB.Transaction(context.WithoutCancel(ctx), func(ctx context.Context, tx *database.Tx) error {
		if err := e.finishRun(ctx, models.New(tx), &part, status); err != nil {
			return err
		}
		return addSpend(ctx, tx, e, &part)
	})
	unsaved(ctx, "run_save_failed", saveErr)
	s.routine.addCost(part.tally.cost)
	if err != nil {
		return "", false
	}
	return proven(strings.TrimSpace(out.text), changes), out.cut
}

/*
proven blanks every figure of a reader's list that its part does not
hold, so the run looks it up instead of trusting it.
*/
func proven(found, changes string) string {
	var seen evidence
	seen.saw(changes)
	return figurePattern.ReplaceAllStringFunc(found, func(figure string) string {
		if len(figure) == 1 || seen.backs(strings.NewReplacer(",", "", "_", "").Replace(figure)) {
			return figure
		}
		return "(a number to look up)"
	})
}

/*
readLarge notes that the run read a large pull request.
*/
func (v *evidence) readLarge() {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.large = true
}

/*
untouched asks once about the articles a run read and suggested nothing
for, after a pull request so large that its list of changes is easy to
leave half worked through. Empty when there is nothing to ask.
*/
func (s *session) untouched() string {
	v := s.evidence
	if v == nil {
		return ""
	}
	suggested := map[string]bool{}
	for _, c := range s.proposed {
		for _, op := range Operations(c.Operations) {
			if op.Article != nil {
				suggested[models.PublicID(models.PrefixArticle, *op.Article)] = true
			}
		}
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.large || v.asked {
		return ""
	}
	v.asked = true
	var left []string
	for _, r := range v.readings {
		if r.whole && !suggested[r.article] && !slices.Contains(left, r.name) {
			left = append(left, r.name)
		}
	}
	if len(left) == 0 {
		return ""
	}
	return "\nYou read these too and suggested nothing for them: " + strings.Join(left, ", ") +
		". The list of changes is long, so go through it once more for each of them. An article also needs " +
		"a fix when it lists choices, such as providers, plans, settings or limits, and the list lacks a new one. " +
		"Send one more call with every fix they need, or say in your message why they need none."
}
