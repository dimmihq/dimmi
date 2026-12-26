-- name: CreateVoiceCall :one
-- CreateVoiceCall opens a call with the agent.
INSERT INTO voice_calls (
    workspace_id, widget_id, contact_id, session_id, conversation_id, provider, model, own_key, started_at,
    created_at, updated_at
) VALUES (
    @workspace_id, @widget_id, @contact_id, @session_id, sqlc.narg(conversation_id), @provider, @model, @own_key,
    @now::timestamptz, @now::timestamptz, @now::timestamptz
)
RETURNING *;

-- name: FindVoiceCall :one
-- FindVoiceCall returns one call of the workspace.
SELECT * FROM voice_calls WHERE workspace_id = @workspace_id AND id = @id;

-- name: CountLiveVoiceCalls :one
-- CountLiveVoiceCalls counts the calls going on since a time, for the whole
-- workspace, waiting in its queue and for one visitor. Older ones lost their
-- server. A caller who waits takes no line, so the workspace's count leaves
-- them out.
SELECT count(*) FILTER (WHERE state NOT IN ('waiting', 'ringing') OR queued_at IS NULL)::bigint AS workspace,
    count(*) FILTER (WHERE state IN ('waiting', 'ringing') AND queued_at IS NOT NULL)::bigint AS queued,
    count(*) FILTER (WHERE contact_id = @contact_id)::bigint AS visitor
FROM voice_calls
WHERE workspace_id = @workspace_id AND state <> 'ended'
  AND greatest(started_at, answered_at, seen_at) > @since::timestamptz;

-- name: SetVoiceCallConversation :exec
-- SetVoiceCallConversation names the conversation the call is written in.
UPDATE voice_calls SET conversation_id = @conversation_id, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id;

-- name: AddVoiceCallCost :exec
-- AddVoiceCallCost adds what the voice spent.
UPDATE voice_calls SET cost_micros = cost_micros + @cost_micros, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id;

-- name: ListCallMembers :many
-- ListCallMembers returns the active members set to online who may answer
-- the inbox, of one team when it is given, and whether each is busy: on a
-- call, rung for another one, or just off one.
SELECT m.id, m.user_id, EXISTS (
    SELECT 1 FROM voice_calls c
    WHERE c.workspace_id = m.workspace_id AND (
        (c.state = 'teammate' AND c.member_id = m.id AND c.answered_at > @talking_since::timestamptz)
        OR (c.state = 'ringing' AND m.id = ANY (c.rung_member_ids) AND c.rang_at > @ringing_since::timestamptz)
        OR (c.state = 'ended' AND c.member_id = m.id AND c.ended_at > @ended_since::timestamptz)
    )
)::boolean AS busy
FROM workspace_members m
JOIN inboxes i ON i.workspace_id = m.workspace_id AND i.id = @inbox_id
WHERE m.workspace_id = @workspace_id AND m.status = 'active' AND m.availability = 'online'
  AND (sqlc.narg(team_id)::uuid IS NULL OR EXISTS (
      SELECT 1 FROM team_members t
      WHERE t.workspace_id = m.workspace_id AND t.workspace_member_id = m.id AND t.team_id = sqlc.narg(team_id)::uuid
  ))
  AND (i.access = 'everyone' OR EXISTS (
      SELECT 1 FROM inbox_access a
      WHERE a.workspace_id = i.workspace_id AND a.inbox_id = i.id
        AND (a.member_id = m.id OR a.team_id IN (
            SELECT tm.team_id FROM team_members tm
            WHERE tm.workspace_id = m.workspace_id AND tm.workspace_member_id = m.id
        ))
  ))
ORDER BY m.id
LIMIT 200;

-- name: RingVoiceCall :one
-- RingVoiceCall rings the members for a caller whose turn it is.
UPDATE voice_calls SET
    state = 'ringing', rung_member_ids = @member_ids::uuid[], rang_at = @now::timestamptz,
    rang_everyone = @everyone, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state = 'waiting'
RETURNING *;

-- name: AnswerVoiceCall :one
-- AnswerVoiceCall gives a waiting or ringing call to a member. Of two who
-- answer at once only the first gets it.
UPDATE voice_calls SET
    state = 'teammate', member_id = @member_id::uuid, answered_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state IN ('waiting', 'ringing') AND away_at IS NULL
  AND seen_at > @seen_since::timestamptz
RETURNING *;

-- name: DeclineVoiceCall :one
-- DeclineVoiceCall stops the call ringing for one member for good. The
-- caller waits on once it rings for nobody.
UPDATE voice_calls SET
    rung_member_ids = array_remove(rung_member_ids, @member_id::uuid),
    declined_member_ids = array_append(declined_member_ids, @member_id::uuid),
    state = CASE WHEN array_remove(rung_member_ids, @member_id::uuid) = '{}' THEN 'waiting' ELSE state END,
    updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state = 'ringing' AND @member_id::uuid = ANY (rung_member_ids)
RETURNING *;

-- name: EndVoiceCall :one
-- EndVoiceCall ends a call once.
UPDATE voice_calls SET
    state = 'ended', ended_at = @now::timestamptz, end_reason = @end_reason, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state <> 'ended'
RETURNING *;

-- name: BillingVoiceCallUsage :one
-- BillingVoiceCallUsage sums what the calls started in a period cost on
-- the install's key.
SELECT count(*)::bigint AS calls, coalesce(sum(cost_micros), 0)::bigint AS cost_micros
FROM voice_calls
WHERE workspace_id = @workspace_id AND started_at >= @since AND started_at < @until AND cost_micros > 0
  AND NOT own_key;

-- name: MissVoiceCall :one
-- MissVoiceCall puts a caller nobody picked up for back at their place.
UPDATE voice_calls SET
    state = 'waiting', missed_member_ids = missed_member_ids || rung_member_ids, rung_member_ids = '{}',
    updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state = 'ringing'
RETURNING *;

-- name: QueueVoiceCall :one
-- QueueVoiceCall puts a caller the agent holds at the end of the queue.
UPDATE voice_calls SET
    state = 'waiting', holder_id = @holder_id::uuid, queued_at = @now::timestamptz,
    seen_at = @now::timestamptz, rung_member_ids = '{}',
    missed_member_ids = '{}', declined_member_ids = '{}', rang_everyone = false, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state = 'agent'
RETURNING *;

-- name: LeaveVoiceCallQueue :one
-- LeaveVoiceCallQueue gives a caller nobody can take back to the agent.
UPDATE voice_calls SET state = 'agent', updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state IN ('waiting', 'ringing')
RETURNING *;

-- name: HoldVoiceCallPlace :one
-- HoldVoiceCallPlace notes that a server still holds the caller's socket.
UPDATE voice_calls SET seen_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state IN ('waiting', 'ringing')
  AND holder_id = @holder_id::uuid
RETURNING *;

-- name: LoseVoiceCall :one
-- LoseVoiceCall keeps the place of a caller whose connection broke. The
-- call rings for nobody meanwhile.
UPDATE voice_calls SET
    state = 'waiting', away_at = @now::timestamptz, seen_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state IN ('waiting', 'ringing')
  AND holder_id = @holder_id::uuid
RETURNING *;

-- name: ResumeVoiceCall :one
-- ResumeVoiceCall gives a caller who came back their place.
UPDATE voice_calls SET
    state = 'waiting', holder_id = @holder_id::uuid, rung_member_ids = '{}', away_at = NULL,
    seen_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state IN ('waiting', 'ringing')
  AND seen_at > @seen_since::timestamptz
RETURNING *;

-- name: LockVoiceCallQueue :exec
-- LockVoiceCallQueue has one process at a time hand out a workspace's calls.
SELECT pg_advisory_xact_lock(hashtext('voice_call_queue:' || @workspace_id::text));

-- name: ListQueuedVoiceCalls :many
-- ListQueuedVoiceCalls returns the callers waiting for a teammate, the one
-- who waited longest first. One nobody saw lately lost their server.
SELECT sqlc.embed(c), sqlc.embed(v), ct.name AS visitor
FROM voice_calls c
JOIN conversations v ON v.workspace_id = c.workspace_id AND v.id = c.conversation_id
JOIN contacts ct ON ct.workspace_id = c.workspace_id AND ct.id = c.contact_id
WHERE c.workspace_id = @workspace_id AND c.state IN ('waiting', 'ringing') AND c.queued_at IS NOT NULL
  AND c.seen_at > @seen_since::timestamptz
ORDER BY c.queued_at, c.id
LIMIT 200;

-- name: VoiceCallTalkTime :one
-- VoiceCallTalkTime returns how many calls teammates finished since a time
-- and how long, in seconds, half of them stayed under.
SELECT count(*)::bigint AS calls,
    coalesce(percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM ended_at - answered_at)), 0)::float8
        AS seconds
FROM voice_calls
WHERE workspace_id = @workspace_id AND started_at > @since::timestamptz AND state = 'ended'
  AND answered_at IS NOT NULL;

-- name: ConversationHasLiveCall :one
-- ConversationHasLiveCall says whether a call goes on in the conversation,
-- so its caller decides who takes it.
SELECT EXISTS (
    SELECT 1 FROM voice_calls
    WHERE workspace_id = @workspace_id AND conversation_id = @conversation_id AND state <> 'ended'
      AND greatest(started_at, answered_at, seen_at) > @since::timestamptz
)::boolean AS live;

-- name: WorkspaceCallsBlocked :one
-- WorkspaceCallsBlocked says whether dimmi took calls away from the
-- workspace.
SELECT (calls_blocked_at IS NOT NULL)::boolean AS blocked FROM workspaces WHERE id = @workspace_id;
