-- +goose Up
CREATE TABLE activity_loads (
 activity_id uuid PRIMARY KEY REFERENCES activities(id),
 user_pid uuid NOT NULL REFERENCES users(pid),
 recording_id uuid NOT NULL REFERENCES recordings(id),
 recording_sha256 text NOT NULL,
 day date NOT NULL,
 training_load double precision NOT NULL CHECK(training_load>=0),
 method text NOT NULL CHECK(method IN ('duration-assumption','heart-rate-default-maximum','heart-rate-ratio'))
);
CREATE INDEX activity_loads_owner_day ON activity_loads(user_pid,day);
CREATE TABLE fitness_state (
 user_pid uuid PRIMARY KEY REFERENCES users(pid),
 dirty_from date,
 through_day date,
 last_error text
);
CREATE TABLE fitness_daily (
 user_pid uuid NOT NULL REFERENCES users(pid),
 day date NOT NULL,
 training_load double precision NOT NULL,
 activity_count integer NOT NULL,
 estimated_count integer NOT NULL,
 fitness double precision NOT NULL,
 fatigue double precision NOT NULL,
 form double precision NOT NULL,
 PRIMARY KEY(user_pid,day)
);

-- +goose Down
DROP TABLE fitness_daily;
DROP TABLE fitness_state;
DROP TABLE activity_loads;
