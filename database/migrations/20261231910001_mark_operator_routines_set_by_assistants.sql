-- migrate: phase=expand
-- A routine whose instructions or schedule were last set by an assistant
-- over MCP, such as Claude. Its runs make no videos, which Claude's
-- store does not allow a connector to make.

-- +goose Up
ALTER TABLE operator_routines ADD COLUMN from_assistant boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE operator_routines DROP COLUMN from_assistant;
