-- name: BillingConversationUsage :one
-- BillingConversationUsage counts a workspace's billable conversations
-- that began in a period, by the published counting rules. A unit opens
-- at a customer message after 7 days without a message, or the first;
-- outbound threads open none until the customer writes. A unit is AI
-- when the agent replied in it, and its replies add one more unit per
-- 10. It is priced as AI on dimmi's models when one of the agent's runs
-- in it used a managed key, otherwise at the human rate. Test, spam,
-- deleted, merged and imported conversations are never counted.
WITH active AS (
    SELECT DISTINCT m.conversation_id
    FROM messages m
    JOIN conversations c ON c.id = m.conversation_id AND c.workspace_id = m.workspace_id
    LEFT JOIN conversation_facts f ON f.conversation_id = c.id
    WHERE m.workspace_id = @workspace_id AND m.type = 'message' AND m.author_type = 'contact'
      AND m.deleted_at IS NULL AND m.created_at >= @since AND m.created_at < @until
      AND NOT c.is_test AND NOT c.spam AND c.deleted_at IS NULL AND c.merged_into_id IS NULL
      AND NOT coalesce(f.imported, false)
), timeline AS (
    SELECT m.conversation_id, m.author_type, m.created_at,
        lag(m.created_at) OVER (PARTITION BY m.conversation_id ORDER BY m.created_at, m.id) AS previous_at
    FROM messages m
    JOIN active a ON a.conversation_id = m.conversation_id
    WHERE m.workspace_id = @workspace_id AND m.type = 'message' AND m.deleted_at IS NULL
      AND m.created_at < @until
), openings AS (
    SELECT conversation_id, created_at AS opened_at
    FROM timeline
    WHERE author_type = 'contact' AND (previous_at IS NULL OR created_at - previous_at >= interval '7 days')
), units AS (
    SELECT conversation_id, opened_at,
        coalesce(lead(opened_at) OVER (PARTITION BY conversation_id ORDER BY opened_at), @until::timestamptz) AS closed_at
    FROM openings
), agent AS (
    SELECT m.conversation_id, m.created_at
    FROM messages m
    JOIN active a ON a.conversation_id = m.conversation_id
    WHERE m.workspace_id = @workspace_id AND m.type = 'message' AND m.author_type = 'agent'
      AND m.deleted_at IS NULL AND m.created_at < @until
), managed_runs AS (
    SELECT DISTINCT ar.conversation_id, ar.created_at
    FROM ai_runs ar
    JOIN active a ON a.conversation_id = ar.conversation_id
    JOIN ai_run_steps s ON s.run_id = ar.id AND s.workspace_id = ar.workspace_id
    JOIN ai_provider_keys k ON k.id = s.provider_key_id
    WHERE ar.workspace_id = @workspace_id AND ar.kind = 'conversation' AND k.auth_type = 'managed'
      AND ar.created_at < @until
), replies AS (
    SELECT u.conversation_id, u.opened_at, count(g.created_at) AS ai_replies
    FROM units u
    LEFT JOIN agent g ON g.conversation_id = u.conversation_id
        AND g.created_at >= u.opened_at AND g.created_at < u.closed_at
    WHERE u.opened_at >= @since AND u.opened_at < @until
    GROUP BY u.conversation_id, u.opened_at
), managed_units AS (
    SELECT DISTINCT u.conversation_id, u.opened_at
    FROM units u
    JOIN managed_runs r ON r.conversation_id = u.conversation_id
        AND r.created_at >= u.opened_at AND r.created_at < u.closed_at
    WHERE u.opened_at >= @since AND u.opened_at < @until
), rated AS (
    SELECT r.ai_replies, mu.conversation_id IS NOT NULL AS managed
    FROM replies r
    LEFT JOIN managed_units mu ON mu.conversation_id = r.conversation_id AND mu.opened_at = r.opened_at
)
SELECT
    count(*) FILTER (WHERE ai_replies > 0 AND managed)::bigint AS ai_managed,
    count(*) FILTER (WHERE ai_replies > 0 AND NOT managed)::bigint AS ai_own,
    count(*) FILTER (WHERE ai_replies = 0)::bigint AS human,
    coalesce(sum(ai_replies / 10) FILTER (WHERE ai_replies > 0 AND managed), 0)::bigint AS ai_managed_extra,
    coalesce(sum(ai_replies / 10) FILTER (WHERE ai_replies > 0 AND NOT managed), 0)::bigint AS ai_own_extra
FROM rated;

-- name: BillingCreditUsage :one
-- BillingCreditUsage sums what Operator runs, routines and simulations
-- cost on dimmi's managed models in a period, and counts the runs. Runs
-- on the workspace's own key cost nothing and are left out, except for
-- the hosted browser they opened, which is dimmi's whoever's key it is.
-- Runs that make videos are billed apart, by BillingVideoUsage.
SELECT
    count(DISTINCT r.id)::bigint AS runs,
    coalesce(sum(s.cost_micros), 0)::bigint AS cost_micros
FROM ai_runs r
JOIN ai_run_steps s ON s.run_id = r.id
LEFT JOIN ai_provider_keys k ON k.id = s.provider_key_id
WHERE r.workspace_id = @workspace_id AND r.kind IN ('task', 'simulation', 'judge')
  AND (k.auth_type = 'managed' OR s.provider = 'cloudflare:browser-run') AND r.created_at >= @since AND r.created_at < @until
  AND r.config_snapshot->>'purpose' IS DISTINCT FROM 'video';

-- name: BillingVideoUsage :one
-- BillingVideoUsage sums what making videos cost in a period: the model
-- calls on dimmi's managed models, the voice and the presenter. The machines that browse,
-- record and render are charged for only when a presenter is in the video,
-- by BillingPresenterVideoUsage.
SELECT
    count(DISTINCT r.id)::bigint AS runs,
    coalesce(sum(s.cost_micros), 0)::bigint AS cost_micros
FROM ai_runs r
JOIN ai_run_steps s ON s.run_id = r.id
LEFT JOIN ai_provider_keys k ON k.id = s.provider_key_id
WHERE r.workspace_id = @workspace_id AND r.kind = 'task' AND r.config_snapshot->>'purpose' = 'video'
  AND (k.auth_type = 'managed' OR s.provider LIKE 'voice:%' OR s.provider LIKE 'presenter:%') AND r.created_at >= @since AND r.created_at < @until;

-- name: BillingPresenterVideoUsage :one
-- BillingPresenterVideoUsage counts the videos with a presenter that were
-- made in a period, new recordings too, and sums the flat price each had.
SELECT count(*)::bigint AS videos, coalesce(sum(s.cost_micros), 0)::bigint AS cost_micros
FROM ai_runs r
JOIN ai_run_steps s ON s.run_id = r.id
WHERE r.workspace_id = @workspace_id AND r.kind = 'task' AND r.config_snapshot->>'purpose' = 'video'
  AND s.provider = 'video:presenter' AND r.created_at >= @since AND r.created_at < @until;

-- name: BillingEmailUsage :one
-- BillingEmailUsage counts the broadcast and series emails the workspace
-- sent in a period. Replies to customers are free and never counted.
SELECT count(*)::bigint
FROM broadcast_recipients br
JOIN broadcasts b ON b.id = br.broadcast_id
WHERE br.workspace_id = @workspace_id AND b.channel = 'email'
  AND br.sent_at >= @since AND br.sent_at < @until;
