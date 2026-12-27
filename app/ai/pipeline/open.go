/*
|--------------------------------------------------------------------------
| Opening A Run
|--------------------------------------------------------------------------
|
| The first short transaction: load the world, drop the runs that
| should not exist at all, open the run row and pass the gate. Every
| customer message queues its own job, so a burst of messages ends in
| one answer: each job but the newest finds a newer message and steps
| aside, and the newest answers all of them. A retried job finds the
| run that already decided its messages and steps aside too, and a job
| that finds a run answering its messages right now tries again later.
|
*/

package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/tickets"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
run is one run in flight: its environment, recorder and settings, and
what the turn produced: the loop's state, the search results numbered
for citation, the last search query, the handoff and the internal
changes the tools asked for, the workspace actions it offered and
called, whether it followed one of the team's procedures, the
procedures it already checked or handed over, and how well the
decision model found each procedure to fit. The cited chunks are the
passages the reply's markers name, each once; the cited claims are, by
chunk id, the reply's sentences citing it. The procedure the run follows
is proc, those it stopped following procEnded, and the simulator's setup
of a simulated run sim.
*/
type run struct {
	env            *env
	rec            *Recorder
	args           Args
	settings       *TurnSettings
	gate           *decision
	loop           *loop
	reply          *replyCheck
	sources        []source
	flags          []string
	query          string
	searched       bool
	searches       int
	ahead          bool
	lastSearch     searchTrace
	handoff        *handoffRequest
	askFirst       bool
	transfer       *transferRequest
	changes        changeSet
	teamNotes      []string
	actions        actionState
	followed       bool
	procedureAsked map[string]bool
	procedureFits  map[string]float64
	draft          bool
	ticket         *tickets.AgentTicket
	layer          *layerState
	carried        map[int]bool
	cited          []citation
	annotated      string
	citedChunks    []source
	citedClaims    map[string]string
	proc           *procRun
	procEnded      []*procRun
	sim            *simulation
}

/*
open loads the world and opens the run. It returns a finished result
instead of a run when there is nothing to do.
*/
func (r *Runner) open(ctx context.Context, args Args, settings *TurnSettings) (*run, *Result, error) {
	var st *run
	var early *Result

	err := r.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		e, err := r.loadEnv(ctx, tx, args)
		if errors.Is(err, errTriggerMissing) {
			early = &Result{Outcome: "skipped", SkipReason: "trigger_missing"}
			return nil
		}
		if err != nil {
			return err
		}
		if e == nil {
			early = &Result{Outcome: "skipped", SkipReason: "agent_missing"}
			return nil
		}

		reason, err := r.stepAside(ctx, tx, e)
		if err == nil && reason == inFlight {
			return ErrInFlight
		}
		if err != nil || reason != "" {
			early = &Result{Outcome: "skipped", SkipReason: reason}
			return err
		}

		if settings == nil {
			settings = settingsFor(e).speaking(args)
		}
		st, early, err = r.start(ctx, tx, &run{env: e, args: args, settings: settings})
		return err
	})
	return st, early, err
}

/*
inFlightFor is how long a run still counts as answering once it
started: longer than a queue job may run, so a run whose job died
stops holding its messages back.
*/
const inFlightFor = 2 * time.Minute

/*
inFlight is the reason a job waits for another run on its messages.
*/
const inFlight = "in_flight"

/*
ErrInFlight means another run is answering the same customer messages
right now, such as a workflow's answer and the message's own debounced
job. The job tries again a little later: by then that run decided the
messages and this one steps aside, or it died and this one answers.
*/
var ErrInFlight = errors.New("another run is answering these messages")

/*
stepAside names why this job should not run at all: its message is
not the newest pending one, it was already answered, a run already
decided it, or a run is answering it now. The conversation's row is
held from that check until the run row is written, so of two jobs that
open at once the second sees the first's run.
*/
func (r *Runner) stepAside(ctx context.Context, tx *database.Tx, e *env) (string, error) {
	if e.Trigger.AuthorType != string(enums.AuthorTypeContact) {
		return "not_customer_message", nil
	}

	at := slices.IndexFunc(e.Pending, func(m models.Message) bool { return m.ID == e.Trigger.ID })
	switch {
	case at >= 0 && at < len(e.Pending)-1:
		return "debounced", nil
	case at < 0 && e.ReplyAfter == string(enums.AuthorTypeAgent):
		return "already_answered", nil
	case at < 0 && e.ReplyAfter == "":
		return "trigger_stale", nil
	}

	if len(e.Pending) == 0 {
		return "", nil
	}

	q := models.New(tx)
	conv := e.Conversation
	if _, err := q.LockConversationForAi(ctx, models.LockConversationForAiParams{
		WorkspaceID: conv.WorkspaceID, ID: conv.ID,
	}); err != nil {
		return "", fmt.Errorf("lock conversation: %w", err)
	}

	newest := e.Pending[len(e.Pending)-1].ID
	done, err := q.RunFinishedForMessage(ctx, models.RunFinishedForMessageParams{
		WorkspaceID: conv.WorkspaceID, ConversationID: &conv.ID, MessageID: newest,
	})
	if err != nil {
		return "", err
	}
	if done {
		return "duplicate", nil
	}

	busy, err := q.RunInFlightForMessage(ctx, models.RunInFlightForMessageParams{
		WorkspaceID: conv.WorkspaceID, ConversationID: &conv.ID, MessageID: newest,
		Since: e.now.Add(-inFlightFor),
	})
	if err != nil || !busy {
		return "", err
	}
	return inFlight, nil
}

/*
start opens the run row and runs the gate. A gate skip finishes the
run right here; a gate pass hands the conversation to the agent.
*/
func (r *Runner) start(ctx context.Context, tx *database.Tx, st *run) (*run, *Result, error) {
	e := st.env
	row, err := r.createRun(ctx, tx, e, st.args)
	if err != nil {
		return nil, nil, err
	}

	st.rec = r.newRecorder(row)
	st.gate = inDelay(r.gate(e, st.settings), st.args)

	if st.gate != nil && st.gate.outcome == outcomeSkipped {
		if err := r.finishRun(ctx, tx, st, st.gate); err != nil {
			return nil, nil, err
		}
		return nil, st.gate.result(row.ID), nil
	}

	if e.Conversation.AiState == aiStateOff {
		if err := models.New(tx).ActivateConversationAi(ctx, models.ActivateConversationAiParams{
			WorkspaceID: e.Conversation.WorkspaceID, ID: e.Conversation.ID, Now: e.now,
		}); err != nil {
			return nil, nil, err
		}
		e.Conversation.AiState = aiStateActive
	}
	return st, nil, nil
}

/*
createRun writes the run row with the prompt version actually loaded,
its file hashes and a snapshot of the settings that shaped the run.
*/
func (r *Runner) createRun(ctx context.Context, tx *database.Tx, e *env, args Args) (models.AiRun, error) {
	hashes := json.RawMessage("{}")
	if r.Prompts != nil {
		if fp, err := r.Prompts.Fingerprint(e.Version, r.family(e.AnswerKey, e.Agent.AnswerModel),
			[]string{rootOf(e)}); err == nil {
			hashes, _ = json.Marshal(fp.Hashes)
		}
	}

	snapshot, _ := json.Marshal(map[string]any{
		"answer_model": strv(e.Agent.AnswerModel),
		"tone":         e.Agent.Tone, "grounding_mode": e.Agent.GroundingMode,
		"require_citations": e.Agent.RequireCitations, "pii_redaction": e.Agent.PiiRedaction,
		"unknown_behavior": e.Agent.UnknownBehavior, "max_ai_replies": e.Agent.MaxAiReplies,
	})

	kind := args.Kind
	if kind == "" {
		kind = "conversation"
	}
	conversation, trigger, actor := runSubject(e, kind)
	actorType := "contact"
	if kind == simulationKind || kind == judgeKind {
		actorType, actor = "member", args.MemberID
	}
	now := r.Clock.Now()
	return models.New(tx).CreateRun(ctx, models.CreateRunParams{
		WorkspaceID: e.Workspace.ID, AgentID: e.Agent.ID, Kind: kind,
		ConversationID: conversation, TriggerMessageID: trigger,
		IncludedMessageIds: e.included(), ActorType: &actorType, ActorID: actor,
		ChannelType: new(e.ChannelType), Status: "running",
		PromptVersion: e.Version, PromptHashes: hashes, ConfigSnapshot: snapshot,
		StartedAt: &now, Now: now,
	})
}

/*
runSubject is what a run is about: the conversation, the message that
triggered it and the customer. A simulation or a run with no
conversation has none.
*/
func runSubject(e *env, kind string) (*ids.UUID, *ids.UUID, *ids.UUID) {
	if kind == simulationKind || e.Conversation.ID == (ids.UUID{}) {
		return nil, nil, nil
	}
	var trigger *ids.UUID
	if e.Trigger.ID != (ids.UUID{}) {
		trigger = &e.Trigger.ID
	}
	return &e.Conversation.ID, trigger, &e.Conversation.ContactID
}
