/*
|--------------------------------------------------------------------------
| Calls That Take Minutes
|--------------------------------------------------------------------------
|
| Operator may work on a task for minutes, and a run of tests may too.
| Assistants give up on a tool long before that, some after a minute, and
| a request that is given up stops the work. So a call that may take long
| runs on its own: an answer that comes soon is the result as always, and
| otherwise the result says that the work goes on and where to read it.
|
*/

package mcpserver

import (
	"context"
	"strings"
	"time"
)

/*
patience is how long an assistant waits for a call before it is told
that the work goes on, and laterLimit how long that work may take.
*/
const (
	patience   = 45 * time.Second
	laterLimit = 15 * time.Minute
)

/*
outcome is what a call came to.
*/
type outcome struct {
	result any
	err    error
}

/*
patiently runs work that outlives the request, and returns what it came
to, or still when it takes longer than an assistant waits. Work goes on
when the assistant gives up, too.
*/
func patiently(ctx context.Context, still Output, work func(context.Context) (any, error)) (any, error) {
	done := make(chan outcome, 1)

	go func() {
		own, cancel := context.WithTimeout(context.WithoutCancel(ctx), laterLimit)
		defer cancel()

		result, err := work(own)
		done <- outcome{result: result, err: err}
	}()

	wait, stop := context.WithTimeout(ctx, patience)
	defer stop()

	select {
	case got := <-done:
		return got.result, got.err
	case <-wait.Done():
		return still, ctx.Err()
	}
}

/*
working is the result of a call whose work goes on, with the arguments
that name what it works on.
*/
func working(later string, args map[string]any) Output {
	data := map[string]any{"status": "working", "message": later}
	text := strings.Builder{}
	text.WriteString(later)

	for _, name := range []string{"thread", "procedure", "agent", "workflow"} {
		if id, ok := args[name].(string); ok && id != "" {
			data[name] = id
			text.WriteString("\n\n- " + name + ": " + id)
		}
	}

	return Output{text: text.String(), data: data}
}
