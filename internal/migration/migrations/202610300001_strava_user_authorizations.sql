-- +goose Up
CREATE TABLE strava_user_authorizations (
    id uuid PRIMARY KEY,
    owner_id bigint NOT NULL REFERENCES users(id),
    app_id text NOT NULL,
    authorization_id text NOT NULL,
    state_hash varchar(64) NOT NULL,
    browser_hash varchar(64) NOT NULL,
    expires_at timestamptz NOT NULL,
    completed boolean NOT NULL DEFAULT false
);
CREATE UNIQUE INDEX stravauserauthorization_app_id_owner_id ON strava_user_authorizations(app_id, owner_id);

-- +goose Down
DROP TABLE strava_user_authorizations;
