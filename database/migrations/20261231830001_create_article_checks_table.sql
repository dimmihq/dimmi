-- migrate: phase=expand
-- Every time Operator checked an article's facts: what it found, each
-- fact with the words that prove it, and what it could not check. The
-- article keeps when it was last checked and what came of it, so the
-- next one due is found without reading them all.

-- +goose Up
CREATE TABLE article_checks (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    article_id uuid NOT NULL REFERENCES articles ON DELETE CASCADE,
    ai_run_id uuid REFERENCES ai_runs ON DELETE SET NULL,
    result text NOT NULL CHECK (result IN ('right', 'wrong', 'unsure')),
    facts jsonb NOT NULL DEFAULT '[]',
    unchecked jsonb NOT NULL DEFAULT '[]',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX article_checks_workspace_id_article_id_created_at_index
    ON article_checks (workspace_id, article_id, created_at DESC);
CREATE INDEX article_checks_article_id_index ON article_checks (article_id);
CREATE INDEX article_checks_ai_run_id_index ON article_checks (ai_run_id) WHERE ai_run_id IS NOT NULL;

ALTER TABLE article_checks ENABLE ROW LEVEL SECURITY;
CREATE POLICY article_checks_tenant ON article_checks
    USING (workspace_id = ANY (dimmi_visible_workspaces()));

ALTER TABLE articles
    ADD COLUMN fact_checked_at timestamptz,
    ADD COLUMN fact_check_result text,
    ADD COLUMN fact_checked_hash text;

-- +goose Down
ALTER TABLE articles
    DROP COLUMN fact_checked_hash,
    DROP COLUMN fact_check_result,
    DROP COLUMN fact_checked_at;
DROP TABLE article_checks;
