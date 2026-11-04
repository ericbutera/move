-- +goose Up
ALTER TABLE activities ADD COLUMN source text NOT NULL DEFAULT 'file';
ALTER TABLE activities ADD COLUMN source_id text NOT NULL DEFAULT '';
CREATE INDEX activities_user_source ON activities(user_pid,source,source_id);
CREATE TABLE strava_connections (
 id uuid PRIMARY KEY, user_id bigint NOT NULL REFERENCES users(id), app_id text NOT NULL,
 link_id uuid NOT NULL, connection_id uuid NOT NULL, athlete_id bigint NOT NULL CHECK (athlete_id>0),
 generation bigint NOT NULL CHECK (generation>0),
 connected_at timestamptz NOT NULL DEFAULT now(), backfill_pending boolean NOT NULL DEFAULT true,
 UNIQUE(app_id,user_id), UNIQUE(app_id,link_id)
);
CREATE TABLE strava_user_authorizations (
 id uuid PRIMARY KEY, user_id bigint NOT NULL REFERENCES users(id), app_id text NOT NULL,
 authorization_id text NOT NULL, state_hash text NOT NULL, browser_hash text NOT NULL,
 expires_at timestamptz NOT NULL, completed boolean NOT NULL DEFAULT false, UNIQUE(app_id,user_id)
);
CREATE TABLE strava_receipts (
 id uuid PRIMARY KEY, delivery_id uuid NOT NULL UNIQUE, event_id uuid NOT NULL, app_id text NOT NULL,
 user_pid uuid NOT NULL, payload bytea NOT NULL, payload_sha256 text NOT NULL,
 workflow_id text NOT NULL, response bytea, created_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE recordings ADD COLUMN source text NOT NULL DEFAULT '';
ALTER TABLE recordings ADD COLUMN source_id text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE activities DROP COLUMN source_id;
ALTER TABLE activities DROP COLUMN source;
ALTER TABLE recordings DROP COLUMN source_id;
ALTER TABLE recordings DROP COLUMN source;
DROP TABLE strava_receipts;
DROP TABLE strava_user_authorizations;
DROP TABLE strava_connections;
