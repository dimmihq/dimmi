/*
|--------------------------------------------------------------------------
| Turn Settings
|--------------------------------------------------------------------------
|
| Everything one agent turn may be told to do differently. Today a turn
| takes them from the agent's settings; a workflow step that lets the
| agent handle a conversation passes its own: its mode, which tools it
| may use, the procedure it must follow, the topics that always go to a
| person, where a handoff goes, whether to ask the customer to confirm
| resolution, and how many replies it may send. When a workflow
| controls a conversation's AI and no agent step is active, the gate
| keeps the agent quiet.
|
| The rules are not only words in the prompt: after the turn, code
| hands the conversation off itself when the mode or a tag demands it
| and the agent did not.
|
*/

package pipeline

import (
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/ai"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
The turn modes: full answers from the knowledge, triage only sorts the
conversation and hands it to a person.
*/
const (
	ModeFull       = string(enums.AIHandoffModeFull)
	ModeTriageOnly = string(enums.AIHandoffModeTriageOnly)
)

/*
TurnSettings shape one turn. Mode is full or triage only; Tools lists
the tools the agent may call, by name, where ToolActions stands for
every action the workspace published; AlwaysHandoffTags are
the tags whose presence makes a handoff mandatory; HandoffTeamID and
RaisePriority route a handoff; ConfirmResolution asks the customer
whether the answer solved it; MaxReplies caps the agent's replies in
the conversation; Workflow says whether a workflow controls the
conversation's AI; Spoken says the customer hears the reply on a call.
*/
type TurnSettings struct {
	Mode              string
	Tools             []string
	AlwaysHandoffTags []ids.UUID
	HandoffTeamID     *ids.UUID
	RaisePriority     bool
	ConfirmResolution bool
	MaxReplies        int32
	Workflow          WorkflowControl
	Spoken            bool
}

/*
WorkflowControl is the seam a workflow engine fills: Controlled when a
workflow owns the conversation's AI, StepActive while one of its steps
lets the agent handle the conversation.
*/
type WorkflowControl struct {
	Controlled bool
	StepActive bool
}

/*
settingsFor builds a turn's settings from the agent's own: its mode and
the tools it allows, its reply limit, and its handoff routing and rules.
*/
func settingsFor(e *env) *TurnSettings {
	h := ai.ReadHandoff(e.Agent.Handoff)

	s := &TurnSettings{
		Mode: ModeFull, Tools: []string{
			toolSearchKnowledge, toolHandoff, toolTriage, toolNote, toolProcedure, toolOpenTicket, ToolActions,
			toolTransfer,
		},
		AlwaysHandoffTags: h.AlwaysTags, HandoffTeamID: h.TargetTeamID, RaisePriority: h.RaisePriority,
		MaxReplies: e.Agent.MaxAiReplies,
		Workflow:   WorkflowControl{Controlled: e.Conversation.AiMode == "workflow"},
	}
	if h.Mode == enums.AIHandoffModeTriageOnly {
		s.Mode, s.Tools = ModeTriageOnly, []string{toolHandoff, toolTriage, toolNote}
	}

	applyWorkflowStep(e, s)
	return s
}

/*
speaking fits the settings to a voice call when the arguments ask for a
spoken turn. A call has a time limit of its own, and its short turns
would use up a chat's reply limit in a minute.
*/
func (s *TurnSettings) speaking(args Args) *TurnSettings {
	if args.Spoken {
		s.Spoken, s.MaxReplies = true, 0
	}
	return s
}

/*
ToolActions is the entry of TurnSettings.Tools that allows every action
the workspace published; an action's own name allows that one alone.
*/
const ToolActions = "actions"

/*
allows reports whether the turn may call the tool.
*/
func (s *TurnSettings) allows(name string, action bool) bool {
	if name == toolProcedureStatus {
		name = toolProcedure
	}
	return slices.Contains(s.Tools, name) || action && slices.Contains(s.Tools, ToolActions)
}

/*
soundsLike names what a transcript most likely gets wrong: a company's own
name is in no dictionary, and is written down as a word that sounds alike.
*/
func soundsLike(e *env) string {
	names := []string{e.Workspace.Name}
	if p := e.Agent.ProductName; p != nil && *p != "" && *p != e.Workspace.Name {
		names = append(names, *p)
	}
	return "You answer for " + strings.Join(names, ", ") + ". When the customer seems to ask about a name you don't " +
		"know and it sounds like that one, they mean it: search for it by its right name, and use that in your reply."
}

/*
rulesText is the {{rules}} block of the answer prompt.
*/
func rulesText(e *env, s *TurnSettings) string {
	var lines []string
	if s.Spoken {
		lines = append(lines, prompts.Task("calls/rules", nil), soundsLike(e))
	}
	if s.Mode == ModeTriageOnly {
		lines = append(lines, "Mode: triage only. Triage the conversation and hand it to a teammate; "+
			"do not answer product questions.")
	}
	var names []string
	for _, id := range s.AlwaysHandoffTags {
		names = append(names, tagName(e.Triage, id))
	}
	if len(names) > 0 {
		lines = append(lines, "Always hand off when the conversation is about: "+strings.Join(names, ", ")+".")
	}
	switch {
	case handsOffUnknowns(e):
		lines = append(lines, "When nothing you know answers the question, call handoff with reason "+
			"unknown at once, without asking the customer first, and tell them it's passed on.")
	case s.Spoken && e.availability() != "unavailable":
		lines = append(lines, "When nothing you know answers a question, say so in a few words and offer once to see "+
			"if a teammate can pick up. If they say yes, hand off with reason customer_request.")
	case e.availability() != "unavailable":
		lines = append(lines, "When nothing you know answers a question, say so in a few words and stop there. "+
			"The system shows the customer a way to reach a teammate, and a second unanswered question in a row "+
			"goes to the team automatically, so you never ask whether they want a teammate; if they ask for one, "+
			"hand off.")
	}
	if len(lines) == 0 {
		return "No extra rules."
	}
	return strings.Join(lines, "\n")
}

/*
handsOffUnknowns reports whether a question the documentation does not
cover goes straight to a person instead of being offered: the agent is
set to hand off, a person can be reached, and the channel cannot show
the customer a button to ask for one.
*/
func handsOffUnknowns(e *env) bool {
	if e.availability() == "unavailable" {
		return false
	}
	return e.Agent.UnknownBehavior == "handoff" || !offersButtons(e.ChannelType)
}

/*
enforceRules hands the conversation off when the turn's rules demand
it and the agent did not: triage-only mode, or a tag that always goes
to a person on the conversation as the turn leaves it. It reports
whether it did.
*/
func enforceRules(st *run) bool {
	if st.handoff != nil {
		return false
	}
	if st.settings.Mode != ModeTriageOnly && !alwaysTagged(st) {
		return false
	}
	st.handoff = &handoffRequest{reason: "workspace_rule"}
	st.flags = append(st.flags, "enforced_handoff")
	return true
}

/*
alwaysTagged reports whether the conversation carries a tag that always
goes to a person, counting the triage the turn asked for.
*/
func alwaysTagged(st *run) bool {
	for _, id := range st.settings.AlwaysHandoffTags {
		_, on := st.env.Triage.tagAuthors[id]
		added := slices.Contains(st.changes.addTags, id)
		removed := slices.Contains(st.changes.removeTags, id)
		if (on || added) && !removed {
			return true
		}
	}
	return false
}
