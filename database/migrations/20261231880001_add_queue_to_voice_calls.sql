-- migrate: phase=contract
-- A caller who asked for a person waits their turn when nobody is free.
-- queued_at is when they started to, and keeps their place. seen_at is
-- moved while a server holds their socket, so a caller whose server died
-- leaves the queue, and away_at is when they lost the connection and may
-- still come back to their place. holder_id names the socket that holds
-- them, so an old one can't let go of a caller who already came back. Those who missed or declined the call
-- are not rung for it one by one again. Widening the state check replaces
-- it, which the lint counts as a contract change; no code relies on the
-- narrower check.

-- +goose Up
ALTER TABLE voice_calls
    ADD COLUMN IF NOT EXISTS queued_at timestamptz,
    ADD COLUMN IF NOT EXISTS seen_at timestamptz,
    ADD COLUMN IF NOT EXISTS away_at timestamptz,
    ADD COLUMN IF NOT EXISTS holder_id uuid,
    ADD COLUMN IF NOT EXISTS missed_member_ids uuid[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS declined_member_ids uuid[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS rang_everyone boolean NOT NULL DEFAULT false;
ALTER TABLE voice_calls
    DROP CONSTRAINT voice_calls_state_check,
    ADD CONSTRAINT voice_calls_state_check
        CHECK (state IN ('agent', 'waiting', 'ringing', 'teammate', 'ended'));

CREATE INDEX voice_calls_queue_index ON voice_calls (workspace_id, queued_at)
    WHERE state IN ('waiting', 'ringing');

-- +goose Down
DROP INDEX voice_calls_queue_index;
UPDATE voice_calls SET state = 'agent' WHERE state = 'waiting';
ALTER TABLE voice_calls
    DROP CONSTRAINT voice_calls_state_check,
    ADD CONSTRAINT voice_calls_state_check
        CHECK (state IN ('agent', 'ringing', 'teammate', 'ended'));
ALTER TABLE voice_calls
    DROP COLUMN rang_everyone,
    DROP COLUMN declined_member_ids,
    DROP COLUMN missed_member_ids,
    DROP COLUMN holder_id,
    DROP COLUMN away_at,
    DROP COLUMN seen_at,
    DROP COLUMN queued_at;
