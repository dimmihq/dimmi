/*
|--------------------------------------------------------------------------
| The Tools For ChatGPT
|--------------------------------------------------------------------------
|
| OpenAI's store reads a tool as one operation. It takes no tool whose
| argument chooses between lists or records of different kinds, and no
| tool that runs something no tool of its own stands for. ChatGPT
| therefore has an address with the everyday work in more, smaller
| tools, and every other assistant keeps the shorter list at /mcp.
|
| The selection is made from the everyday one, so a tool added there is
| here too. Should OpenAI limit how much a connector may offer, name
| more kinds to leave out below: the texts stop naming them by
| themselves.
|
*/

package mcpserver

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	fhttp "github.com/dimmihq/dimmi/framework/http"

	"github.com/dimmihq/dimmi/app/support/assistants"
)

/*
chosen finds a text sending an agent to a tool and the kind to pick.
*/
var chosen = regexp.MustCompile(`(dimmi_[a-z_]+)\s+with\s+kind=([a-z_]+)`)

/*
OpenAI returns the everyday tools in the form OpenAI's store takes.
*/
func OpenAI() *Selection {
	s := Everyday()
	s.AsStated = true

	s.Tools = slices.DeleteFunc(s.Tools, func(name string) bool {
		return slices.Contains([]string{
			"dimmi_create_draft", "dimmi_list_operator_suggestions", "dimmi_apply_operator_suggestion",
			"dimmi_decline_operator_suggestion", "dimmi_revert_operator_suggestion",
		}, name)
	})

	whole := []Blend{listWorkspaceItems(), listHelpCenterContent(), saveWorkspaceItem()}
	s.Blends = slices.DeleteFunc(s.Blends, func(b Blend) bool {
		return slices.ContainsFunc(whole, func(w Blend) bool { return w.Name == b.Name })
	})
	s.Blends = slices.Concat(s.Blends, apart(whole[0]), apart(whole[1]),
		[]Blend{saveCompany(), saveAudience(), saveConversationView()},
		apart(whole[2], "company", "audience", "saved_view"), draftBlends(), suggestionBlends())

	s.retell(whole)

	for i, b := range s.Blends {
		if doc, ok := plainReads()[b.Name]; ok {
			s.Blends[i].Doc = doc
		}
	}

	return s
}

/*
apart makes each kind of a blend a tool of its own, described in the
operation's own words, besides the kinds to leave out.
*/
func apart(b Blend, without ...string) []Blend {
	var out []Blend

	for _, pick := range b.Picks {
		if !slices.Contains(without, pick.Kind) {
			out = append(out, Blend{Doc: Doc{Name: pick.Tool}, Picks: []Pick{{Tool: pick.Tool, Keep: pick.Keep}}})
		}
	}

	return out
}

/*
retell names the tools of the selection in the texts written about the
blends it takes apart.
*/
func (s *Selection) retell(whole []Blend) {
	plain := strings.NewReplacer(
		"dimmi_list_workspace_items: kind procedure_tests, ai_agent_test_runs or workflow_test_runs",
		"dimmi_list_procedure_test_cases, dimmi_list_ai_agent_simulation_runs or dimmi_list_workflow_simulation_runs",
		"types and states with dimmi_list_workspace_items",
		"types and states with dimmi_list_ticket_types and dimmi_list_ticket_states",
		"request first with dimmi_list_help_center_content",
		"request first with dimmi_list_help_center_feedback_posts",
	)
	tell := func(text string) string {
		return s.words(chosen.ReplaceAllStringFunc(plain.Replace(text), func(found string) string {
			part := chosen.FindStringSubmatch(found)

			if tool := toolOf(whole, part[1], part[2]); tool != "" {
				return s.stand(tool)
			}

			return found
		}))
	}

	for i, b := range s.Blends {
		b.Use, b.Returns, b.Hint, b.Later = tell(b.Use), tell(b.Returns), tell(b.Hint), tell(b.Later)

		b.Next = slices.Clone(b.Next)
		for j, text := range b.Next {
			b.Next[j] = tell(text)
		}

		b.Params = maps.Clone(b.Params)
		for name, text := range b.Params {
			b.Params[name] = tell(text)
		}

		s.Blends[i] = b
	}

	s.Jobs = tell(s.Jobs)
}

/*
toolOf is the API's own tool behind a blend's kind, empty for a kind it
does not have.
*/
func toolOf(blends []Blend, blend, kind string) string {
	for _, b := range blends {
		for _, pick := range b.Picks {
			if toolPrefix+b.Name == blend && pick.Kind == kind {
				return toolPrefix + pick.Tool
			}
		}
	}

	return ""
}

/*
asStated serves the API to tools held to what they say: none runs a
workspace's AI actions, and one that reads writes nothing, not even
defaults.
*/
func asStated(api fhttp.Handler) fhttp.Handler {
	return fhttp.HandlerFunc(func(w fhttp.ResponseWriter, r *fhttp.Request) {
		ctx := assistants.WithoutActions(r.Context())
		if r.Method == fhttp.MethodGet {
			ctx = assistants.Reading(ctx)
		}

		api.ServeHTTP(w, r.WithContext(ctx))
	})
}

/*
plainReads describes the lists that make their defaults when they are
read anywhere else. Here they only read.
*/
func plainReads() map[string]Doc {
	return map[string]Doc{
		"list_help_centers": {
			Name: "list_help_centers", Title: "List help centers",
			Use: "Lists the workspace's help centers. Use it to find the help center id that the article, " +
				"collection, changelog and feature request tools take.",
			Returns: "every help center with its name, public url, status and settings, the default one marked.",
		},
		"list_schedules": {
			Name: "list_schedules", Title: "List office hours",
			Use: "Lists the workspace's saved office hours schedules, the default first. Workflows use them to check " +
				"whether the team is around and to wait until it is.",
			Returns: "each schedule with its timezone, weekly hours, holidays and whether it is open right now, or " +
				"none when the team has not set office hours yet.",
		},
		"list_help_center_changelog_labels": {
			Name: "list_help_center_changelog_labels", Title: "List changelog labels",
			Use:     "Lists the labels of one help center's changelog, such as New, Improved and Fixed.",
			Returns: "the labels in order with id, name, slug and color, or none when the changelog has no labels.",
		},
	}
}

/*
draftBlends are the tools for a reply the person sends themselves. Adding
a draft never touches one that is there; changing one is a tool of its
own, which OpenAI reads as replacing what was written.
*/
func draftBlends() []Blend {
	return []Blend{
		{Doc: Doc{Name: "list_drafts"}, Picks: []Pick{{Tool: "list_drafts"}}},
		{
			Doc: Doc{
				Name: "create_draft", Title: "Add a draft",
				Use: "Adds a new unsent draft for the person to review and send from the dashboard. It sends nothing " +
					"and only you see it. It never changes or replaces a draft: when the conversation has one of " +
					"the same mode, the call is refused and that draft stays as it is.",
				Returns: "the new draft with its id.",
				Params: map[string]string{
					"body":              "The draft's text in Markdown. Nothing is sent.",
					"client_updated_at": "The time now, in RFC 3339.",
					"mode":              "reply, note or new (a new conversation).",
					"conversation_id":   "The conversation (conv_..., not a number). Left out for mode new.",
					"attachment_ids":    "Up to 10 ids (att_...) of files already uploaded.",
					"recipients":        "Optional {to, cc, bcc, subject, channel_connection_id} for when it is sent.",
				},
				Hint: "draft_exists means one is there already: find it with dimmi_list_drafts and change it with " +
					"dimmi_update_draft.",
			},
			Picks: []Pick{{Tool: "create_draft", Keep: []string{
				"mode", "body", "client_updated_at", "conversation_id", "recipients", "attachment_ids",
			}}},
		},
		{Doc: Doc{Name: "update_draft"}, Picks: []Pick{{Tool: "update_draft"}}},
	}
}

/*
suggestionBlends are the tools for what Operator suggested. An action in
a connected system, such as a refund, has no tool of its own, so the
dashboard approves those.
*/
func suggestionBlends() []Blend {
	return []Blend{
		{
			Doc: Doc{
				Name: "list_operator_suggestions", Title: "List Operator's suggestions",
				Use: "Lists the suggestions Operator wrote for you to review, newest first: pending, applied, " +
					"declined, reverted or failed. Listing them changes nothing.",
				Returns: "the suggestions with their title, reason, status and what each would change.",
			},
			Picks: []Pick{{Tool: "list_operator_suggestions"}},
		},
		{
			Doc: Doc{
				Name: "apply_operator_suggestion", Title: "Apply an Operator suggestion",
				Use: "Accepts one suggestion Operator wrote and the person reviewed, like accepting a colleague's " +
					"edit: what it shows is saved as you, all of it or nothing. It can tag, assign, prioritize, " +
					"close, reopen or rename conversations, add notes, update a customer, save the draft of an " +
					"article, procedure, workflow or series, and add a test to a procedure. Show the person what " +
					"it changes first. A suggestion to run an action in a connected system is approved in the " +
					"dashboard.",
				Returns: "the suggestion as applied, or failed with why and nothing changed.",
				Next:    []string{"dimmi_revert_operator_suggestion: undo it if it was wrong"},
				Hint:    "A failed suggestion changed nothing; fix the cause and apply again, or decline it.",
			},
			Picks: []Pick{{Tool: "apply_operator_suggestion"}},
		},
		{
			Doc: Doc{
				Name: "decline_operator_suggestion", Title: "Decline an Operator suggestion",
				Use: "Marks one suggestion Operator wrote as declined. What it proposed is not applied, and the " +
					"records it is about stay as they are.",
				Returns: "the suggestion, declined.",
			},
			Picks: []Pick{{Tool: "decline_operator_suggestion"}},
		},
		{
			Doc: Doc{
				Name: "revert_operator_suggestion", Title: "Revert an Operator suggestion",
				Use: "Undoes a suggestion that was applied: each record it changed goes back to what it was before. " +
					"A field someone changed since is left as they set it.",
				Returns: "the suggestion, reverted.",
			},
			Picks:    []Pick{{Tool: "revert_operator_suggestion"}},
			Replaces: true,
		},
	}
}

/*
saveCompany is the tool dimmi_save_company.
*/
func saveCompany() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_company", Title: "Save a company",
			Use: "Adds a company customers work for, or changes one. With company it changes that one, only the " +
				"fields sent; without it, it adds one.",
			Returns: "the company with its id.",
			Params: map[string]string{
				"company": "Id of the company to change (cmp_...). Leave out to add one.",
			},
		},
		Picks: []Pick{
			{Tool: "update_company", With: "company"},
			{Tool: "create_company"},
		},
	}
}

/*
saveAudience is the tool dimmi_save_audience.
*/
func saveAudience() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_audience", Title: "Save an audience",
			Use: "Adds an audience, the saved rules that select customers, or changes one. With audience it " +
				"changes that one, and everything that uses it follows at once; without it, it adds one.",
			Returns: "the audience with its id.",
			Params: map[string]string{
				"audience": "Id of the audience to change (audn_...). Leave out to add one.",
			},
		},
		Picks: []Pick{
			{Tool: "update_audience", With: "audience"},
			{Tool: "create_audience"},
		},
	}
}

/*
saveConversationView is the tool dimmi_save_conversation_view.
*/
func saveConversationView() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_conversation_view", Title: "Save an inbox view",
			Use: "Adds a saved view, a filtered list in the inbox, or changes one. With view it changes that " +
				"one; without it, it adds one.",
			Returns: "the view with its id.",
			Params: map[string]string{
				"view": "Id of the saved view to change (cvw_...). Leave out to add one.",
			},
		},
		Picks: []Pick{
			{Tool: "update_conversation_view", With: "view"},
			{Tool: "create_conversation_view"},
		},
	}
}
