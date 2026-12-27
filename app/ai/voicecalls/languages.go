/*
|--------------------------------------------------------------------------
| Languages Of A Call
|--------------------------------------------------------------------------
|
| Speech is written down by a machine that guesses the language from the
| sound. A short "hello" is not enough to tell, so it is told which
| languages to expect. They are a hint: a visitor may speak another one.
|
*/

package voicecalls

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/i18n"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/ai/agents"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/models"
)

/*
languages are the ones to expect on the call, likeliest first: the
member's own when they are the one speaking, the visitor's browser's, and
those the agent answers in.
*/
func (c *Calls) languages(ctx context.Context, call models.VoiceCall, member *ids.UUID) []string {
	var tags []string
	err := c.inWorkspace(ctx, call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		if member != nil {
			members, err := conversations.Members(ctx, q, call.WorkspaceID, []ids.UUID{*member})
			if err != nil {
				return err
			}
			tags = append(tags, value(members[*member].User.Locale))
		}
		if call.SessionID != nil {
			session, err := q.FindWidgetSession(ctx, models.FindWidgetSessionParams{
				WorkspaceID: call.WorkspaceID, ID: *call.SessionID,
			})
			if err != nil && !errors.Is(err, database.ErrNotFound) {
				return fmt.Errorf("find call session: %w", err)
			}
			tags = append(tags, value(session.Locale))
		}
		agent, err := agents.DefaultAnswerer(ctx, q, call.WorkspaceID)
		if err != nil {
			return err
		}
		tags = append(append(tags, agent.DefaultLanguage), agent.Languages...)
		return nil
	})
	if err != nil {
		log.From(ctx).WarnContext(ctx, "read languages of call", log.Err(err))
	}
	return codes(tags)
}

/*
expects is what the visitor will likely say.
*/
func (l *live) expects(ctx context.Context) contracts.VoiceExpectation {
	return contracts.VoiceExpectation{
		Languages: l.calls.languages(ctx, l.call, nil), Names: l.calls.names(ctx, l.call),
	}
}

/*
names are what a caller says that no dictionary has: the workspace, its
agent and its product. A name written down wrong is searched for wrong.
*/
func (c *Calls) names(ctx context.Context, call models.VoiceCall) []string {
	var out []string
	err := c.inWorkspace(ctx, call.WorkspaceID, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		workspace, err := q.FindWorkspace(ctx, call.WorkspaceID)
		if err != nil {
			return fmt.Errorf("find workspace of call: %w", err)
		}
		agent, err := agents.DefaultAnswerer(ctx, q, call.WorkspaceID)
		if err != nil {
			return err
		}
		for _, name := range []string{workspace.Name, value(agent.ProductName), agent.Name} {
			if name = strings.TrimSpace(name); name != "" && !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
		return nil
	})
	if err != nil {
		log.From(ctx).WarnContext(ctx, "read names of call", log.Err(err))
	}
	return out
}

/*
value is the text, empty for none.
*/
func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

/*
codeLength is the length of an ISO 639-1 code.
*/
const codeLength = 2

/*
codes are the tags' languages without their regions, each once. A tag
that names no language, or one without a two-letter code, is left out.
*/
func codes(tags []string) []string {
	var out []string
	for _, tag := range tags {
		canonical, ok := i18n.Canonical(tag)
		code, _, _ := strings.Cut(canonical, "-")
		if !ok || len(code) != codeLength || slices.Contains(out, code) {
			continue
		}
		out = append(out, code)
	}
	return out
}

/*
foreign reports whether the text has letters of a script the other has
none of, such as Chinese where the other is all Latin. It is false when
the other has no letters to compare with.
*/
func foreign(text, other string) bool {
	known := scripts(other)
	if len(known) == 0 {
		return false
	}
	for script := range scripts(text) {
		if !known[script] {
			return true
		}
	}
	return false
}

/*
scripts are the scripts a text's letters are written in.
*/
func scripts(text string) map[string]bool {
	out := map[string]bool{}
	for _, r := range text {
		if !unicode.IsLetter(r) {
			continue
		}
		for name, table := range unicode.Scripts {
			if name != "Common" && name != "Inherited" && unicode.Is(table, r) {
				out[name] = true
				break
			}
		}
	}
	return out
}
