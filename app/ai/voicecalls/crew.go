/*
|--------------------------------------------------------------------------
| Who Takes A Call
|--------------------------------------------------------------------------
|
| The teammates who could take a caller's conversation: those of its
| team, or of the inbox's default team, or everyone, then those of the
| inbox's overflow team. They are set to online, may open the inbox, and
| have dimmi open or dimmi's app on their phone. One on a call, or just
| off one, counts as soon free.
|
*/

package voicecalls

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/assignment"
	"github.com/dimmihq/dimmi/app/actions/notifications"
	"github.com/dimmihq/dimmi/app/models"
)

/*
crew is who can take a conversation's calls, the pools in the order they
are tried, and their phones. The first pool names it: callers of one
pool are counted together.
*/
type crew struct {
	pool   string
	pools  []callPool
	phones notifications.CallPhones
}

/*
callPool is one pool and its members who take calls now.
*/
type callPool struct {
	in      assignment.PickInput
	members []callMember
}

/*
callMember is a teammate who takes calls, busy while they can't take
another.
*/
type callMember struct {
	id   ids.UUID
	busy bool
}

/*
crew returns who can take the conversation's calls. One turn reads each
crew once until it rings someone.
*/
func (t *turn) crew(ctx context.Context, conv models.Conversation) (*crew, error) {
	in, err := assignment.CallPool(ctx, t.q, conv, t.now)
	if err != nil {
		return nil, err
	}
	key := in.InboxID.String()
	if in.TeamID != nil {
		key = in.TeamID.String() + ":" + key
	}
	if known, ok := t.crews[key]; ok {
		return known, nil
	}
	out := &crew{pool: key, phones: notifications.CallPhones{}}
	if err := t.addPool(ctx, out, in); err != nil {
		return nil, err
	}
	if in.Settings.OverflowTeamID != nil {
		in.TeamID = in.Settings.OverflowTeamID
		if err := t.addPool(ctx, out, in); err != nil {
			return nil, err
		}
	}
	t.crews[key] = out
	return out, nil
}

/*
addPool reads who of the pool takes calls now.
*/
func (t *turn) addPool(ctx context.Context, to *crew, in assignment.PickInput) error {
	rows, err := t.q.ListCallMembers(ctx, models.ListCallMembersParams{
		TalkingSince: t.calls.oldestLive(), RingingSince: t.now.Add(-t.calls.Config.RingFor),
		EndedSince: t.now.Add(-wrapUp), InboxID: in.InboxID, WorkspaceID: t.ws, TeamID: in.TeamID,
	})
	if err != nil {
		return fmt.Errorf("list members who take calls: %w", err)
	}
	all := make([]ids.UUID, len(rows))
	for i, m := range rows {
		all[i] = m.ID
	}
	phones, err := t.calls.Phones.Of(ctx, t.q, t.ws, all)
	if err != nil {
		return fmt.Errorf("find phones to ring: %w", err)
	}
	p := callPool{in: in}
	for _, m := range rows {
		if m.Busy || t.present[models.PublicID(models.PrefixUser, m.UserID)] || len(phones[m.ID]) > 0 {
			p.members = append(p.members, callMember{id: m.ID, busy: m.Busy})
		}
	}
	maps.Copy(to.phones, phones)
	to.pools = append(to.pools, p)
	return nil
}

/*
each returns the members the test holds for, each once.
*/
func (w *crew) each(test func(callMember) bool) []ids.UUID {
	var out []ids.UUID
	for _, p := range w.pools {
		for _, m := range p.members {
			if test(m) && !slices.Contains(out, m.id) {
				out = append(out, m.id)
			}
		}
	}
	return out
}

/*
free returns who can take a call now, without those listed.
*/
func (w *crew) free(without ...[]ids.UUID) []ids.UUID {
	return w.each(func(m callMember) bool {
		return !m.busy && !slices.ContainsFunc(without, func(s []ids.UUID) bool { return slices.Contains(s, m.id) })
	})
}

/*
mayFree reports whether someone busy now may still take the call.
*/
func (w *crew) mayFree(call models.VoiceCall) bool {
	again := !call.RangEveryone && len(call.MissedMemberIds) >= missesForLast
	return len(w.each(func(m callMember) bool {
		return m.busy && !slices.Contains(call.DeclinedMemberIds, m.id) &&
			(again || !slices.Contains(call.MissedMemberIds, m.id))
	})) > 0
}

/*
takers is how many teammates share the callers.
*/
func (w *crew) takers(call models.VoiceCall) int {
	return len(w.each(func(m callMember) bool { return !slices.Contains(call.DeclinedMemberIds, m.id) }))
}
