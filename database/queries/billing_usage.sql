-- name: BillingConversationUsage :one
-- BillingConversationUsage counts a workspace's billable conversations
-- that began in a period, by the published counting rules. A unit opens
-- at a customer message after 7 days without a message, or the first;
-- outbound threads open none until the customer writes. A unit is AI
-- when the agent replied in it. A long one adds further units: one per
-- 10 replies, or one per micros_per_unit its replies cost on dimmi's
-- models, whichever comes to more. It is priced as AI on dimmi's models when one of the agent's runs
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
    SELECT ar.id, ar.conversation_id, ar.created_at, sum(s.cost_micros) AS cost_micros
    FROM ai_runs ar
    JOIN active a ON a.conversation_id = ar.conversation_id
    JOIN ai_run_steps s ON s.run_id = ar.id AND s.workspace_id = ar.workspace_id
    JOIN ai_provider_keys k ON k.id = s.provider_key_id
    WHERE ar.workspace_id = @workspace_id AND ar.kind = 'conversation' AND k.auth_type = 'managed'
      AND ar.created_at < @until
    GROUP BY ar.id, ar.conversation_id, ar.created_at
), replies AS (
    SELECT u.conversation_id, u.opened_at, count(g.created_at) AS ai_replies
    FROM units u
    LEFT JOIN agent g ON g.conversation_id = u.conversation_id
        AND g.created_at >= u.opened_at AND g.created_at < u.closed_at
    WHERE u.opened_at >= @since AND u.opened_at < @until
    GROUP BY u.conversation_id, u.opened_at
), managed_units AS (
    SELECT u.conversation_id, u.opened_at, sum(r.cost_micros) AS cost_micros
    FROM units u
    JOIN managed_runs r ON r.conversation_id = u.conversation_id
        AND r.created_at >= u.opened_at AND r.created_at < u.closed_at
    WHERE u.opened_at >= @since AND u.opened_at < @until
    GROUP BY u.conversation_id, u.opened_at
), rated AS (
    SELECT r.ai_replies, floor(coalesce(mu.cost_micros, 0) / nullif(@micros_per_unit::bigint, 0)) AS cost_units, mu.conversation_id IS NOT NULL AS managed
    FROM replies r
    LEFT JOIN managed_units mu ON mu.conversation_id = r.conversation_id AND mu.opened_at = r.opened_at
)
SELECT
    count(*) FILTER (WHERE ai_replies > 0 AND managed)::bigint AS ai_managed,
    count(*) FILTER (WHERE ai_replies > 0 AND NOT managed)::bigint AS ai_own,
    count(*) FILTER (WHERE ai_replies = 0)::bigint AS human,
    coalesce(sum(greatest(ai_replies / 10, cost_units)) FILTER (WHERE ai_replies > 0 AND managed), 0)::bigint AS ai_managed_extra,
    coalesce(sum(ai_replies / 10) FILTER (WHERE ai_replies > 0 AND NOT managed), 0)::bigint AS ai_own_extra
FROM rated;

-- name: BillingCreditUsage :one
-- BillingCreditUsage sums what Operator runs, routines and simulations
-- cost on dimmi's managed models in a period, and counts the runs. Runs
-- on the workspace's own key cost nothing and are left out, except for
-- the hosted browser they opened, which is dimmi's whoever's key it is.
-- Runs that make videos are counted apart, by BillingVideoUsage.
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
-- BillingVideoUsage counts the videos that were made in a period, each new
-- recording of one too. A video that failed has no such step.
SELECT count(*)::bigint
FROM ai_runs r
JOIN ai_run_steps s ON s.run_id = r.id
WHERE r.workspace_id = @workspace_id AND r.kind = 'task' AND r.config_snapshot->>'purpose' = 'video'
  AND s.provider = 'video:made' AND r.created_at >= @since AND r.created_at < @until;

-- name: BillingVideosUnderway :one
-- BillingVideosUnderway counts the videos that are being made now.
SELECT count(*)::bigint FROM article_videos
WHERE workspace_id = @workspace_id AND status NOT IN ('ready', 'failed');

-- name: BillingEmailUsage :one
-- BillingEmailUsage counts the broadcast and series emails the workspace
-- sent in a period. Replies to customers are free and never counted.
SELECT count(*)::bigint
FROM broadcast_recipients br
JOIN broadcasts b ON b.id = br.broadcast_id
WHERE br.workspace_id = @workspace_id AND b.channel = 'email'
  AND br.sent_at >= @since AND br.sent_at < @until;
