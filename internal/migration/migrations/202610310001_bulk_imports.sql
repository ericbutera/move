-- +goose Up
CREATE TABLE bulk_jobs (
 id uuid PRIMARY KEY,
 owner_pid uuid NOT NULL REFERENCES users(pid),
 filename text NOT NULL,
 provider text NOT NULL CHECK (provider IN ('garmin', 'strava')),
 status text NOT NULL DEFAULT 'uploading',
 error text NOT NULL DEFAULT '',
 attempt_id text NOT NULL DEFAULT '',
 scan jsonb NOT NULL DEFAULT '{"Outer":0,"Inner":0,"Total":0,"Expanded":0}',
 inventoried boolean NOT NULL DEFAULT false,
 retained_bytes bigint NOT NULL DEFAULT 0 CHECK (retained_bytes >= 0),
 next bigint NOT NULL DEFAULT 0 CHECK (next >= 0),
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (id, owner_pid)
);
CREATE INDEX bulk_jobs_owner_created ON bulk_jobs(owner_pid, created_at DESC, id DESC);
CREATE TABLE bulk_items (
 id uuid PRIMARY KEY,
 job_id uuid NOT NULL,
 owner_pid uuid NOT NULL,
 sequence bigint NOT NULL CHECK (sequence >= 0),
 entry jsonb NOT NULL,
 status text NOT NULL DEFAULT 'pending',
 error text NOT NULL DEFAULT '',
 result jsonb,
 source_size bigint NOT NULL DEFAULT 0 CHECK (source_size >= 0),
 UNIQUE (job_id, sequence),
 FOREIGN KEY (job_id, owner_pid) REFERENCES bulk_jobs(id, owner_pid)
);
CREATE INDEX bulk_items_owner_pending ON bulk_items(owner_pid, job_id, status, sequence);

-- +goose Down
DROP TABLE bulk_items;
DROP TABLE bulk_jobs;
