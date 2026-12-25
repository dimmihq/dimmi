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
-- workspace and for one visitor. Older ones lost their server.
SELECT count(*)::bigint AS workspace, count(*) FILTER (WHERE contact_id = @contact_id)::bigint AS visitor
FROM voice_calls
WHERE workspace_id = @workspace_id AND state <> 'ended' AND started_at > @since::timestamptz;

-- name: SetVoiceCallConversation :exec
-- SetVoiceCallConversation names the conversation the call is written in.
UPDATE voice_calls SET conversation_id = @conversation_id, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id;

-- name: AddVoiceCallCost :exec
-- AddVoiceCallCost adds what the voice spent.
UPDATE voice_calls SET cost_micros = cost_micros + @cost_micros, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id;

-- name: ListRingableMembers :many
-- ListRingableMembers returns the active members set to online who may
-- answer the inbox and are on no call, of one team when it is given.
SELECT m.id, m.user_id FROM workspace_members m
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
  AND NOT EXISTS (
      SELECT 1 FROM voice_calls c
      WHERE c.workspace_id = m.workspace_id AND c.member_id = m.id AND c.state = 'teammate'
        AND c.started_at > @since::timestamptz
  )
ORDER BY m.id
LIMIT 50;

-- name: RingVoiceCall :one
-- RingVoiceCall rings the members for a call the agent holds.
UPDATE voice_calls SET
    state = 'ringing', rung_member_ids = @member_ids::uuid[], rang_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state = 'agent'
RETURNING *;

-- name: AnswerVoiceCall :one
-- AnswerVoiceCall gives a ringing call to one of the members it rings.
-- Of two who answer at once only the first gets it.
UPDATE voice_calls SET
    state = 'teammate', member_id = @member_id::uuid, answered_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state = 'ringing' AND @member_id::uuid = ANY (rung_member_ids)
RETURNING *;

-- name: DeclineVoiceCall :one
-- DeclineVoiceCall stops the call ringing for one member.
UPDATE voice_calls SET
    rung_member_ids = array_remove(rung_member_ids, @member_id::uuid), updated_at = @now::timestamptz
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

-- name: StopRingingVoiceCall :one
-- StopRingingVoiceCall gives a call nobody answered back to the agent.
UPDATE voice_calls SET state = 'agent', updated_at = @now::timestamptz
WHERE workspace_id = @workspace_id AND id = @id AND state = 'ringing'
RETURNING *;

-- name: WorkspaceCallsBlocked :one
-- WorkspaceCallsBlocked says whether dimmi took calls away from the
-- workspace.
SELECT (calls_blocked_at IS NOT NULL)::boolean AS blocked FROM workspaces WHERE id = @workspace_id;
