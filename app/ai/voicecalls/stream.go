/*
|--------------------------------------------------------------------------
| Call Sockets
|--------------------------------------------------------------------------
|
| Both sides of a call open the same address. The token they offer says
| which call and which side.
|
*/

package voicecalls

import (
	"context"
	"errors"
	"time"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/tenancy"
	"github.com/dimmihq/dimmi/framework/websocket"

	"github.com/dimmihq/dimmi/app/models"
)

/*
finishGrace is how long the visitor's side has to write down their last
words and end the call before the teammate's side ends it for them.
*/
const finishGrace = 5 * time.Second

/*
ServeHTTP opens one side of a call and holds it until the call ends.
*/
func (c *Calls) ServeHTTP(w fhttp.ResponseWriter, r *fhttp.Request) {
	offered := websocket.Offered(r)
	if len(offered) != 2 || offered[0] != Protocol { //nolint:mnd // The protocol and the token.
		w.WriteHeader(fhttp.StatusUnauthorized)
		return
	}
	ctx := r.Context()
	call, who, err := c.open(ctx, offered[1])
	if errors.Is(err, errToken) {
		w.WriteHeader(fhttp.StatusUnauthorized)
		return
	}
	if err != nil {
		log.From(ctx).ErrorContext(ctx, "open call", log.Err(err))
		w.WriteHeader(fhttp.StatusInternalServerError)
		return
	}
	conn, err := websocket.Accept(w, r, websocket.AcceptOptions{Subprotocols: []string{Protocol}, ReadLimit: maxFrame})
	if err != nil {
		log.From(ctx).InfoContext(ctx, "accept call", log.Err(err))
		return
	}
	defer func() { _ = conn.Close() }()
	ctx = tenancy.With(ctx, call.WorkspaceID.String())

	if who.member != nil {
		c.serveTeammate(ctx, conn, call, *who.member)
		_ = sleep(context.WithoutCancel(ctx), c.Clock, finishGrace)
		c.finish(ctx, call, EndTeammate)
		return
	}
	c.holdVisitor(ctx, conn, call)
}

/*
holdVisitor runs the visitor's side and ends the call after it, unless
they may still come back to their place in the queue.
*/
func (c *Calls) holdVisitor(ctx context.Context, conn *websocket.Conn, call models.VoiceCall) {
	holder := ids.New()
	reason := c.serveVisitor(ctx, conn, call, holder)
	if reason != endElsewhere {
		c.finish(ctx, call, reason)
		return
	}
	_ = conn.Close()
	c.finishLost(ctx, call, holder)
}
