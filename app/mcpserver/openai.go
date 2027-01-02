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
	s.ActionsInDashboard = true

	s.Tools = slices.DeleteFunc(s.Tools, func(name string) bool {
		return slices.Contains([]string{
			"dimmi_create_draft", "dimmi_list_operator_suggestions", "dimmi_apply_operator_suggestion",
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
withoutActions serves the API to tools that may not run a workspace's AI
actions.
*/
func withoutActions(api fhttp.Handler) fhttp.Handler {
	return fhttp.HandlerFunc(func(w fhttp.ResponseWriter, r *fhttp.Request) {
		api.ServeHTTP(w, r.WithContext(assistants.WithoutActions(r.Context())))
	})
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
				Name: "create_draft",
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
