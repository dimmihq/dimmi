-- name: CreateVoiceCallReading :exec
-- CreateVoiceCallReading keeps what the voice said and how that ended.
INSERT INTO voice_call_readings (workspace_id, voice_call_id, outcome, script, spoken, created_at)
VALUES (@workspace_id, @voice_call_id, @outcome, @script, @spoken, @now::timestamptz);

-- name: PruneVoiceCallReadings :execrows
-- PruneVoiceCallReadings deletes up to a batch of the workspace's readings
-- older than the cutoff.
DELETE FROM voice_call_readings WHERE id IN (
    SELECT r.id FROM voice_call_readings AS r
    WHERE r.workspace_id = @workspace_id AND r.created_at < @cutoff
    ORDER BY r.created_at LIMIT @batch::bigint
);
