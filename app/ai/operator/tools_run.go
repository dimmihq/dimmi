/*
|--------------------------------------------------------------------------
| Running Tool Calls
|--------------------------------------------------------------------------
|
| A model often asks for several lookups at once, such as reading five
| conversations. Reading tools touch nothing the others depend on, so a
| run of them goes out together and the teammate waits for the slowest
| instead of the sum. A writing tool runs alone, after every call before
| it has finished, since what it may do depends on what was read. The
| model reads the results, and the teammate sees the steps, in the order
| the calls were made.
|
*/

package operator

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/dimmihq/dimmi/app/ai/toolset"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/enums"
)

/*
pending is one tool call on its way: the call, the tool it names, when
it started, and what it returned.
*/
type pending struct {
	call    contracts.ToolCall
	tool    tool
	known   bool
	layer   bool
	ran     string
	started time.Time
	out     result
	err     error
}

/*
callTools runs one model turn's tool calls and returns the messages
the model reads next, one per call in call order.
*/
func (e *Engine) callTools(ctx context.Context, s *session, calls []contracts.ToolCall) []contracts.ChatMessage {
	registry := e.registry(s)
	batch := make([]*pending, len(calls))
	for i, call := range calls {
		batch[i] = e.resolve(s, registry, call)
	}
	out := make([]contracts.ChatMessage, 0, len(calls))
	for start := 0; start < len(batch); {
		end := start + 1
		if !batch[start].writes() {
			for end < len(batch) && !batch[end].writes() {
				end++
			}
		}
		e.runGroup(ctx, s, batch[start:end])
		for _, p := range batch[start:end] {
			out = append(out, e.finishCall(ctx, s, p))
		}
		start = end
	}
	return out
}

/*
resolve finds the tool a call runs. A call_tool request resolves to the
tool it names, so a writing tool behind the layer still runs alone; with
the layer on, only the fixed tools may be called by name.
*/
func (e *Engine) resolve(s *session, registry map[string]tool, call contracts.ToolCall) *pending {
	if s.layer != nil && (call.Name == toolset.LoadTool || call.Name == toolset.CallTool) {
		t, ok := lookup(registry, innerName(call.Arguments))
		return &pending{call: call, tool: t, known: ok && e.offers(s, t), layer: true}
	}
	t, ok := lookup(registry, call.Name)
	fixed := s.layer == nil || slices.Contains(s.layer.fixed, t.spec.Name)
	return &pending{call: call, tool: t, known: ok && e.offers(s, t) && fixed}
}

/*
writes reports whether the call may change anything, so it runs alone.
*/
func (p *pending) writes() bool {
	return p.known && (len(p.tool.writes) > 0 || p.tool.alone)
}

/*
runGroup runs a group of calls: a single call in place, several reading
calls together, each on its own copy of the session so they never
share state, and what they learned folded back once all are done.
*/
func (e *Engine) runGroup(ctx context.Context, s *session, group []*pending) {
	if len(group) == 1 {
		e.runCall(ctx, s, group[0])
		return
	}
	copies := make([]session, len(group))
	var wg sync.WaitGroup
	for i, p := range group {
		copies[i] = *s
		wg.Go(func() { e.runCall(ctx, &copies[i], p) })
	}
	wg.Wait()
	for i := range copies {
		s.tainted = s.tainted || copies[i].tainted
	}
}

/*
execCall runs one call's handler, or refuses a tool the run does not
offer.
*/
func (e *Engine) execCall(ctx context.Context, s *session, p *pending) {
	p.started = e.Clock.Now()
	p.err = errors.New("unknown tool " + p.call.Name)
	reopens := p.known && p.tool.spec.Name == "get_article_by_id" && len(s.openArticles()) > 0
	if s.closing && p.known && !closes(p.tool.spec.Name) && !reopens {
		p.err = errSpent
		return
	}
	if p.layer {
		p.out, p.err = e.layerCall(ctx, s, p)
		return
	}
	if !p.known {
		return
	}
	args := p.call.Arguments
	if s.layer != nil {
		if args, p.err = s.layer.set.Expand(args); p.err != nil {
			p.err = errors.Join(errBadArguments, p.err)
			return
		}
	}
	p.out, p.err = p.tool.handle(ctx, s, args)
}

/*
keepFigures keeps the figures a reading tool returned. What subagents
report is left out: they kept what they read themselves, and a report
may repeat a guess.
*/
func (e *Engine) keepFigures(s *session, p *pending, text string) {
	if len(p.tool.writes) == 0 && p.tool.spec.Name != toolSubagents {
		s.evidence.saw(text)
	}
}

/*
finishCall counts and records a finished call, streams its step and
returns what the model reads, saying what went wrong when it failed.
*/
func (e *Engine) finishCall(ctx context.Context, s *session, p *pending) contracts.ChatMessage {
	s.toolCalls++
	out, err := p.out, p.err
	if out.step.Tool == "" {
		out.step = Step{Tool: p.call.Name, Summary: p.call.Name}
	}
	out.step.OK = err == nil
	if err != nil {
		out.text, out.step.Summary = refusal(err), out.step.Summary+": "+refusal(err)
	} else {
		e.keepFigures(s, p, out.text)
		s.keepReading(p.tool.spec.Name, out)
	}
	if err == nil && s.layer != nil {
		out.text = s.layer.set.Compact(out.text)
	}
	if !out.quiet || err != nil {
		e.addStep(ctx, s, out.step)
	}
	name := p.call.Name
	if p.ran != "" {
		name = p.ran
	}
	e.record(ctx, s, step{
		kind: enums.AIRunStepKindToolCall, name: name, started: p.started,
		request: string(p.call.Arguments), response: out.text, err: err,
	})
	return contracts.ChatMessage{
		Role: contracts.ChatRoleTool, ToolCallID: p.call.ID, ToolError: err != nil,
		Parts: []contracts.ContentPart{{Text: out.text}},
	}
}
