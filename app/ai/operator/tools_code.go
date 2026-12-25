/*
|--------------------------------------------------------------------------
| Code Tools
|--------------------------------------------------------------------------
|
| A diff says which lines changed, not what the screen around them is
| called. So a routine that reads pull requests may also search the
| merged code and read a file of it. The first call downloads the branch
| as one archive into a temporary folder, which the run's subagents
| share and the run deletes when it ends. Nothing in it is ever run, and
| nothing of it is stored.
|
| Only the routine's own repositories open. Tests, lockfiles, images,
| vendored code and files that tend to hold secrets are left out of the
| download, and what a tool returns is untrusted text like a diff.
|
*/

package operator

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"

	"github.com/dimmihq/dimmi/framework/archive"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
The limits of the code tools: what a search returns, and how much of a
file one call reads.
*/
const (
	codeLines        = 60
	codeLinesPerFile = 5
	codeNames        = 10
	codeLineLength   = 200
	codeReadLines    = 250
	codeReadBytes    = 16 << 10
	codeQueryMin     = 3
	codeQueryMax     = 200
)

/*
errCodeTooLarge says a repository is too large to download.
*/
var errCodeTooLarge = errors.New("this repository is too large to download; work from the pull request diffs")

/*
codebase holds the repositories a run downloaded, by name in lower case.
*/
type codebase struct {
	mu    sync.Mutex
	trees map[string]*archive.Tree
	large map[string]bool
}

/*
open returns a repository's files, downloading them the first time. A
download that failed may be tried again, one refused for its size not.
*/
func (c *codebase) open(repo string, download func() (*archive.Tree, error)) (*archive.Tree, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := strings.ToLower(repo)
	if tree := c.trees[key]; tree != nil {
		return tree, nil
	}
	if c.large[key] {
		return nil, errCodeTooLarge
	}
	tree, err := download()
	if errors.Is(err, archive.ErrTooLarge) {
		if c.large == nil {
			c.large = map[string]bool{}
		}
		c.large[key] = true
		return nil, errCodeTooLarge
	}
	if err != nil {
		return nil, err
	}
	if c.trees == nil {
		c.trees = map[string]*archive.Tree{}
	}
	c.trees[key] = tree
	return tree, nil
}

/*
close deletes everything downloaded.
*/
func (c *codebase) close() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, tree := range c.trees {
		_ = tree.Close()
	}
	c.trees = nil
}

/*
codeTools are the tools that read a repository's code.
*/
func (e *Engine) codeTools() []tool {
	return []tool{
		{
			spec: contracts.ToolSpec{
				Name: "github_search_code",
				Description: "Search the current code of a repository you may read for exact words, in any " +
					"case, such as a label, a setting's name or a limit you saw in a diff. Returns the matching " +
					"lines with their file and line number, and files whose path matches. Tests are left out.",
				Schema: schema(`{"type":"object","required":["repository","query"],"properties":{` +
					`"repository":{"type":"string","description":"owner/repo, a repository you may read."},` +
					`"query":{"type":"string","minLength":3,"maxLength":200,"description":"The exact words to find, ` +
					`on one line."},` +
					`"folder":{"type":"string","description":"Only search under this folder, like src/pages."}}}`),
			}, handle: e.searchCode, routine: true, chat: true, group: RoutineGroupGitHub,
		},
		{
			spec: contracts.ToolSpec{
				Name: "github_read_file",
				Description: "Read a file of the current code of a repository you may read, up to 250 lines " +
					"from the line you give.",
				Schema: schema(`{"type":"object","required":["repository","path"],"properties":{` +
					`"repository":{"type":"string","description":"owner/repo, a repository you may read."},` +
					`"path":{"type":"string","description":"The file's path, as a search or a diff names it."},` +
					`"start_line":{"type":"integer","minimum":1,"description":"First line to read; 1 by default."}}}`),
			}, handle: e.readCode, routine: true, chat: true, group: RoutineGroupGitHub,
		},
	}
}

/*
code opens one of the routine's repositories at the branch it watches.
*/
func (e *Engine) code(ctx context.Context, s *session, name string) (*archive.Tree, string, error) {
	scope, repo, err := s.repository(name)
	if err != nil {
		return nil, "", err
	}
	files := s.code
	if s.routine != nil {
		files = s.routine.code
	}
	tree, err := files.open(repo, func() (*archive.Tree, error) {
		return e.Services.GitHub.Code(ctx, scope.InstallationID, repo, scope.BaseBranch)
	})
	return tree, repo, err
}

/*
searchCode finds the lines of a repository that hold the words.
*/
func (e *Engine) searchCode(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Repository string `json:"repository"`
		Query      string `json:"query"`
		Folder     string `json:"folder"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	query := strings.TrimSpace(in.Query)
	if n := len(query); n < codeQueryMin || n > codeQueryMax || strings.Contains(query, "\n") {
		return result{}, fmt.Errorf("%w: \"query\" is %d to %d characters on one line", errBadArguments, codeQueryMin,
			codeQueryMax)
	}
	tree, repo, err := e.code(ctx, s, in.Repository)
	if err != nil {
		return result{}, err
	}
	found, err := grep(ctx, tree, strings.ToLower(query), folderOf(in.Folder))
	if err != nil {
		return result{}, err
	}
	s.tainted = true
	return result{text: found.text(tree), step: Step{
		Tool: "github_search_code", Summary: fmt.Sprintf("Searched %s for \u201c%s\u201d", repo, query),
	}}, nil
}

/*
folderOf is a folder as the start of the paths under it, empty for the
whole repository.
*/
func folderOf(folder string) string {
	folder = strings.Trim(path.Clean("/"+strings.TrimSpace(folder)), "/")
	if folder == "" {
		return ""
	}
	return folder + "/"
}

/*
matches are what a search found: the lines it shows, how many files hold
the words, and the files whose path does.
*/
type matches struct {
	shown bytes.Buffer
	lines int
	files int
	named []string
}

/*
grep looks through the files under a folder for words in lower case.
*/
func grep(ctx context.Context, tree *archive.Tree, words, folder string) (*matches, error) {
	m := &matches{}
	for _, name := range tree.Files() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !strings.HasPrefix(name, folder) {
			continue
		}
		if len(m.named) < codeNames && strings.Contains(strings.ToLower(name), words) {
			m.named = append(m.named, name)
		}
		body, ok := tree.Read(name)
		if ok && bytes.Contains(bytes.ToLower(body), []byte(words)) {
			m.add(name, string(body), words)
		}
	}
	return m, nil
}

/*
add shows the lines of a file that hold the words, while there is room.
*/
func (m *matches) add(name, body, words string) {
	m.files++
	if m.lines >= codeLines {
		return
	}
	fmt.Fprintf(&m.shown, "%s\n", name)
	shown, n := 0, 0
	for line := range strings.Lines(body) {
		n++
		if !strings.Contains(strings.ToLower(line), words) {
			continue
		}
		if shown == codeLinesPerFile || m.lines == codeLines {
			m.shown.WriteString("  \u2026 more in this file\n")
			return
		}
		shown++
		m.lines++
		fmt.Fprintf(&m.shown, "  %d: %s\n", n, truncate(strings.TrimSpace(line), codeLineLength))
	}
}

/*
text is what the model reads of a search.
*/
func (m *matches) text(tree *archive.Tree) string {
	var b strings.Builder
	if m.files == 0 {
		b.WriteString("No line holds these words.\n")
	} else {
		fmt.Fprintf(&b, "%d files hold these words.", m.files)
		if m.lines >= codeLines {
			b.WriteString(" Only the first lines are shown: give a folder or more exact words to see others.")
		}
		fmt.Fprintf(&b, "\n%s\n", untrusted(m.shown.String()))
	}
	if len(m.named) > 0 {
		fmt.Fprintf(&b, "Files whose path matches:\n%s\n", untrusted(strings.Join(m.named, "\n")))
	}
	if tree.Partial() {
		b.WriteString("The repository is large, so some of its files were not searched.\n")
	}
	return b.String()
}

/*
readCode reads part of one file.
*/
func (e *Engine) readCode(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Repository string `json:"repository"`
		Path       string `json:"path"`
		Start      int    `json:"start_line"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	tree, repo, err := e.code(ctx, s, in.Repository)
	if err != nil {
		return result{}, err
	}
	name := strings.TrimSpace(in.Path)
	body, ok := tree.Read(name)
	if !ok {
		return result{}, fmt.Errorf("%w: no file to read at %q. Tests, images, lockfiles, secrets and very large "+
			"files are left out; search for part of its name", errBadArguments, name)
	}
	lines := strings.Split(strings.TrimSuffix(string(body), "\n"), "\n")
	start := max(in.Start, 1)
	if start > len(lines) {
		return result{}, fmt.Errorf("%w: the file has %d lines", errBadArguments, len(lines))
	}
	end := lastLine(lines, start)
	s.tainted = true
	text := fmt.Sprintf("Lines %d to %d of %d.\n%s\n", start, end, len(lines),
		untrusted(truncateBytes(strings.Join(lines[start-1:end], "\n"), codeReadBytes)))
	return result{text: text, step: Step{
		Tool: "github_read_file", Summary: fmt.Sprintf("Read %s in %s", name, repo),
	}}, nil
}

/*
lastLine is the last line one call reads from the first: as many whole
lines as fit, and always the first itself.
*/
func lastLine(lines []string, start int) int {
	end, size := start, len(lines[start-1])
	for end < len(lines) && end-start+1 < codeReadLines {
		size += 1 + len(lines[end])
		if size > codeReadBytes {
			break
		}
		end++
	}
	return end
}

/*
codeLimits bound a repository's download: 100 MB as sent, half a
megabyte a file, 200 MB and 50,000 files in all.
*/
func codeLimits() archive.Limits {
	return archive.Limits{Archive: 100 << 20, File: 512 << 10, Total: 200 << 20, Files: 50_000}
}

/*
codeFile reports whether a file of a repository is one the code tools
offer: source a customer may meet the result of, and never one that
tends to hold a secret.
*/
func codeFile(name string) bool {
	base := strings.ToLower(path.Base(name))
	return !internalFile(name) && !secretFile(base) &&
		!strings.HasSuffix(base, ".map") && !strings.Contains(base, ".min.")
}

/*
secretFile reports whether a file's name is one secrets are kept under.
*/
func secretFile(base string) bool {
	switch base {
	case ".npmrc", ".netrc", ".pypirc", "credentials", "credentials.json", "secrets.yml", "secrets.yaml",
		"service-account.json", "terraform.tfstate":
		return true
	}
	switch path.Ext(base) {
	case ".pem", ".key", ".p12", ".pfx", ".jks", ".keystore", ".tfvars":
		return true
	}
	return strings.HasPrefix(base, ".env") || strings.HasPrefix(base, "id_rsa") ||
		strings.HasPrefix(base, "id_ed25519")
}
