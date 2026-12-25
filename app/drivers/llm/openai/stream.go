/*
|--------------------------------------------------------------------------
| OpenAI Stream
|--------------------------------------------------------------------------
|
| Each wire chunk becomes events as it arrives: text at once, tool
| calls whole once the model finishes them, with a progress event for
| each piece until then, usage when the provider reports it, and a
| final done carrying why the model stopped. Text is never held back,
| so the first token reaches the customer as soon as the provider
| sends it.
|
*/

package openai

import (
	"cmp"
	"context"
	"io"
	"slices"
	"strings"
	"sync"

	oai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/ssestream"

	"github.com/dimmihq/dimmi/framework/clock"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
chatStream replays SDK chunks as contract events.
*/
type chatStream struct {
	mu     sync.Mutex
	stream *ssestream.Stream[oai.ChatCompletionChunk]
	clock  clock.Clock
	calls  []*pendingCall
	usage  *contracts.StreamEvent
	pend   []contracts.StreamEvent
	stop   contracts.StopReason
	done   bool
}

/*
pendingCall is a tool call whose arguments are still arriving. Index is
the number the provider gives the call it adds to.
*/
type pendingCall struct {
	index int64
	id    string
	name  string
	args  strings.Builder
}

/*
newChatStream wraps the SDK stream.
*/
func newChatStream(stream *ssestream.Stream[oai.ChatCompletionChunk], clk clock.Clock) *chatStream {
	return &chatStream{stream: stream, clock: clk}
}

/*
Next blocks for the next event, ending with io.EOF after done.
*/
func (s *chatStream) Next(_ context.Context) (contracts.StreamEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for len(s.pend) == 0 {
		if s.done {
			return contracts.StreamEvent{}, io.EOF
		}
		if err := s.advance(); err != nil {
			s.done = true
			return contracts.StreamEvent{}, err
		}
	}

	ev := s.pend[0]
	s.pend = s.pend[1:]
	return ev, nil
}

/*
advance reads one chunk, or finishes the stream when the provider
ended it.
*/
func (s *chatStream) advance() error {
	if s.stream.Next() {
		s.handle(s.stream.Current())
		return nil
	}
	if err := s.stream.Err(); err != nil {
		return MapError(err, s.clock.Now())
	}
	s.finish()
	return nil
}

/*
handle queues the events one chunk carries. Usage is kept for the end:
most providers send it once, Google a running count on every chunk, and
only the last one is the call's.
*/
func (s *chatStream) handle(chunk oai.ChatCompletionChunk) {
	for _, choice := range chunk.Choices {
		if choice.Index != 0 {
			continue
		}
		if choice.Delta.Content != "" {
			s.pend = append(s.pend, contracts.StreamEvent{
				Kind: contracts.StreamEventTextDelta, Text: choice.Delta.Content,
			})
		}
		for _, delta := range choice.Delta.ToolCalls {
			s.collect(delta)
		}
		if len(choice.Delta.ToolCalls) > 0 {
			s.pend = append(s.pend, contracts.StreamEvent{Kind: contracts.StreamEventProgress})
		}
		if choice.FinishReason != "" {
			s.stop = MapFinish(choice.FinishReason)
			s.flushCalls()
		}
	}

	if chunk.Usage.PromptTokens > 0 || chunk.Usage.CompletionTokens > 0 {
		usage := usageOf(chunk.Usage)
		s.usage = &contracts.StreamEvent{
			Kind: contracts.StreamEventUsage, Usage: &usage, RequestID: chunk.ID, Model: chunk.Model,
		}
	}
}

/*
collect appends one tool-call fragment to its call. A provider numbers
its calls, but Google sends each whole and leaves the number out, so an
id other than the numbered call's own starts another call.
*/
func (s *chatStream) collect(delta oai.ChatCompletionChunkChoiceDeltaToolCall) {
	call := s.callAt(delta.Index)
	if call == nil || (delta.ID != "" && call.id != "" && delta.ID != call.id) {
		call = &pendingCall{index: delta.Index}
		s.calls = append(s.calls, call)
	}
	if delta.ID != "" {
		call.id = delta.ID
	}
	if delta.Function.Name != "" {
		call.name = delta.Function.Name
	}
	call.args.WriteString(delta.Function.Arguments)
}

/*
callAt is the newest call with the number, nil when none has it yet.
*/
func (s *chatStream) callAt(index int64) *pendingCall {
	for _, call := range slices.Backward(s.calls) {
		if call.index == index {
			return call
		}
	}
	return nil
}

/*
flushCalls emits every collected tool call in the provider's order.
*/
func (s *chatStream) flushCalls() {
	slices.SortStableFunc(s.calls, func(a, b *pendingCall) int { return cmp.Compare(a.index, b.index) })

	for _, call := range s.calls {
		done := contracts.ToolCall{ID: call.id, Name: call.name, Arguments: rawArgs(call.args.String())}
		s.pend = append(s.pend, contracts.StreamEvent{Kind: contracts.StreamEventToolCallDone, ToolCall: &done})
	}
	if len(s.calls) > 0 && s.stop == contracts.StopReasonEnd {
		s.stop = contracts.StopReasonToolUse
	}
	s.calls = nil
}

/*
finish emits calls the provider never closed, the usage and the final
done.
*/
func (s *chatStream) finish() {
	if len(s.calls) > 0 {
		s.flushCalls()
	}
	if s.stop == "" {
		s.stop = contracts.StopReasonOther
	}
	if s.usage != nil {
		s.pend = append(s.pend, *s.usage)
	}
	s.pend = append(s.pend, contracts.StreamEvent{Kind: contracts.StreamEventDone, StopReason: s.stop})
	s.done = true
}

/*
Close releases the connection; it never waits for a blocked Next,
which then fails on the closed body.
*/
func (s *chatStream) Close() error {
	return s.stream.Close()
}
