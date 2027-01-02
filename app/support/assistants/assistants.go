/*
Package assistants marks the work that an assistant outside dimmi, such
as Claude or ChatGPT, asked for over MCP.
*/
package assistants

/*
|--------------------------------------------------------------------------
| Work Asked For Over MCP
|--------------------------------------------------------------------------
|
| A tool call becomes an API request like any other, and mostly that is
| all there is to know about it. Claude's store does not allow a
| connector that makes video, voices or people with AI, though, so
| Operator has to know where an ask came from. The mark travels in the
| context, which no request can write to.
|
*/

import "context"

/*
key is the context key of the mark.
*/
type key struct{}

/*
dashboardKey is the context key of work that may not run an AI action.
*/
type dashboardKey struct{}

/*
readKey is the context key of a read that may not write.
*/
type readKey struct{}

/*
Asking marks the work under the context as asked for by an assistant.
*/
func Asking(ctx context.Context) context.Context {
	return context.WithValue(ctx, key{}, true)
}

/*
Asked reports whether an assistant asked for the work.
*/
func Asked(ctx context.Context) bool {
	asked, _ := ctx.Value(key{}).(bool)

	return asked
}

/*
WithoutActions marks the work under the context as asked for through a
store that takes no tool running a workspace's AI actions.
*/
func WithoutActions(ctx context.Context) context.Context {
	return context.WithValue(ctx, dashboardKey{}, true)
}

/*
ActionsBarred reports whether the work may not run an AI action.
*/
func ActionsBarred(ctx context.Context) bool {
	barred, _ := ctx.Value(dashboardKey{}).(bool)

	return barred
}

/*
Reading marks the work under the context as a read that writes nothing,
not even the defaults a part of the product makes when it is first
opened. OpenAI's store refuses a read-only tool that does.
*/
func Reading(ctx context.Context) context.Context {
	return context.WithValue(ctx, readKey{}, true)
}

/*
OnlyReads reports whether the work may not write anything.
*/
func OnlyReads(ctx context.Context) bool {
	reads, _ := ctx.Value(readKey{}).(bool)

	return reads
}
