-- +goose Up
ALTER TABLE recordings ADD COLUMN stage integer NOT NULL DEFAULT 4 CHECK (stage BETWEEN 1 AND 4);

-- +goose Down
ALTER TABLE recordings DROP COLUMN stage;
