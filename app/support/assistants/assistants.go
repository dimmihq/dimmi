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
| all there is to know about it. The stores that list our connector do
| not allow one that makes video, voices or people with AI, though, so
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
