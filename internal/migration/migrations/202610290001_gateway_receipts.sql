-- +goose Up
CREATE TABLE gateway_connections (
    id uuid PRIMARY KEY,
    owner_id bigint NOT NULL REFERENCES users(id),
    app_id text NOT NULL,
    link_id uuid NOT NULL,
    connection_id uuid NOT NULL,
    athlete_id bigint NOT NULL CHECK (athlete_id > 0),
    generation bigint NOT NULL CHECK (generation > 0),
    enabled boolean NOT NULL DEFAULT true
);
CREATE UNIQUE INDEX gatewayconnection_app_id_owner_id ON gateway_connections(app_id, owner_id);
CREATE UNIQUE INDEX gatewayconnection_app_id_link_id ON gateway_connections(app_id, link_id);

CREATE TABLE gateway_receipts (
    id uuid PRIMARY KEY,
    delivery_id uuid NOT NULL UNIQUE,
    event_id uuid NOT NULL,
    app_id text NOT NULL,
    owner_pid uuid NOT NULL,
    payload bytea NOT NULL CHECK (octet_length(payload) BETWEEN 1 AND 65536),
    payload_sha256 varchar(64) NOT NULL,
    workflow_id text NOT NULL,
    response bytea,
    created_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE gateway_receipts;
DROP TABLE gateway_connections;
