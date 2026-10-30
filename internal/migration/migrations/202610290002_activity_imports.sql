-- +goose Up
CREATE TABLE recording_sources (
 id uuid PRIMARY KEY,
 owner_pid uuid NOT NULL REFERENCES users(pid),
 filename text NOT NULL,
 sha256 varchar(64) NOT NULL,
 size bigint NOT NULL CHECK (size > 0),
 created_at timestamptz NOT NULL
);
CREATE INDEX recordingsource_owner_pid_sha256 ON recording_sources(owner_pid, sha256);
CREATE TABLE activities (
 id uuid PRIMARY KEY,
 owner_pid uuid NOT NULL REFERENCES users(pid),
 title text NOT NULL,
 start_at timestamptz NOT NULL,
 location text NOT NULL DEFAULT '',
 activity_type text NOT NULL,
 created_at timestamptz NOT NULL
);
CREATE INDEX activity_owner_pid_start_at_id ON activities(owner_pid, start_at, id);
CREATE TABLE activity_imports (
 id uuid PRIMARY KEY,
 owner_pid uuid NOT NULL REFERENCES users(pid),
 source_id uuid NOT NULL REFERENCES recording_sources(id),
 allow_duplicates boolean NOT NULL,
 status text NOT NULL,
 start_at timestamptz NOT NULL,
 end_at timestamptz NOT NULL,
 activity_id uuid REFERENCES activities(id),
 metadata jsonb NOT NULL,
 duplicates jsonb NOT NULL,
 created_at timestamptz NOT NULL
);
CREATE INDEX activityimport_owner_pid_source_id ON activity_imports(owner_pid, source_id);
CREATE INDEX activityimport_owner_pid_end_at_start_at ON activity_imports(owner_pid, end_at, start_at);

-- +goose Down
DROP TABLE activity_imports;
DROP TABLE activities;
DROP TABLE recording_sources;
