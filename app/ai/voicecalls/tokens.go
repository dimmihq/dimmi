/*
|--------------------------------------------------------------------------
| Call Tokens
|--------------------------------------------------------------------------
|
| A browser proves who it is over the API and gets a token that opens one
| side of one call, once, within a minute. The socket carries the token
| as a subprotocol, so it never lands in an access log.
|
*/

package voicecalls

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/jwt"

	"github.com/dimmihq/dimmi/app/models"
)

/*
The one use a call token is good for, how long it works and the clock
skew it tolerates.
*/
const (
	tokenAudience = "voice.call"
	tokenTTL      = time.Minute
	tokenLeeway   = 5 * time.Second
)

/*
errToken refuses a token that opens nothing.
*/
var errToken = errors.New("voicecalls: token opens no call")

/*
The sides of a call as topics and keys name them.
*/
const (
	visitorSide  = "visitor"
	teammateSide = "teammate"
)

/*
side is who a token speaks for: the visitor, or the teammate named.
*/
type side struct {
	member *ids.UUID
}

/*
name is the side as topics and keys name it.
*/
func (s side) name() string {
	if s.member == nil {
		return visitorSide
	}
	return teammateSide
}

/*
NewKey returns the key call tokens are signed with, from secret bytes
derived for that use alone.
*/
func NewKey(secret []byte) (jwt.Key, error) {
	return jwt.NewKey("voice-call", jwt.HS256, secret)
}

/*
issue signs a token for one side of the call.
*/
func (c *Calls) issue(call models.VoiceCall, s side) (string, error) {
	now := c.Clock.Now()
	extra := map[string]any{"wsp": call.WorkspaceID.String()}
	if s.member != nil {
		extra["mem"] = s.member.String()
	}
	token, err := jwt.Sign(jwt.Claims{
		Subject: call.ID.String(), Audience: []string{tokenAudience}, IssuedAt: now, Expiry: now.Add(tokenTTL),
		Extra: extra,
	}, c.Key)
	if err != nil {
		return "", fmt.Errorf("sign call token: %w", err)
	}
	return token, nil
}

/*
open reads a token and returns its call and side. A token opens its side
once.
*/
func (c *Calls) open(ctx context.Context, token string) (models.VoiceCall, side, error) {
	claims, err := jwt.Verify(token, []jwt.Key{c.Key}, jwt.Options{
		Algorithms: []jwt.Algorithm{jwt.HS256}, Audience: tokenAudience, Leeway: tokenLeeway,
		MaxLifetime: tokenTTL + tokenLeeway, Clock: c.Clock,
	})
	if err != nil {
		return models.VoiceCall{}, side{}, errToken
	}
	call, who, err := c.named(ctx, claims)
	if err != nil {
		return call, who, err
	}
	first, err := c.Cache.Add(ctx, openedKey(call, who), []byte("1"), c.Config.MaxLength)
	if err != nil {
		return call, who, fmt.Errorf("open call once: %w", err)
	}
	if !first || call.State == StateEnded {
		return call, who, errToken
	}
	return call, who, nil
}

/*
openedKey remembers that a side of the call was opened.
*/
func openedKey(call models.VoiceCall, s side) string {
	return "voice_call:" + call.ID.String() + ":" + s.name()
}

/*
named reads the call and the side the claims name.
*/
func (c *Calls) named(ctx context.Context, claims jwt.Claims) (models.VoiceCall, side, error) {
	workspace, _ := claims.Extra["wsp"].(string)
	ws, err := ids.Parse(workspace)
	if err != nil {
		return models.VoiceCall{}, side{}, errToken
	}
	id, err := ids.Parse(claims.Subject)
	if err != nil {
		return models.VoiceCall{}, side{}, errToken
	}
	var who side
	if member, ok := claims.Extra["mem"].(string); ok {
		parsed, err := ids.Parse(member)
		if err != nil {
			return models.VoiceCall{}, side{}, errToken
		}
		who.member = &parsed
	}
	call, err := c.find(ctx, ws, id)
	return call, who, err
}
