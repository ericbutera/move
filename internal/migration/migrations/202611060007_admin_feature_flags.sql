-- +goose Up
CREATE TABLE feature_flags (
    key varchar(100) PRIMARY KEY,
    enabled boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE feature_flags;

