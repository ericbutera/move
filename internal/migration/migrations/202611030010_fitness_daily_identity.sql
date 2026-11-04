-- +goose Up
-- Ent uses a single row identifier; the owner/day pair remains unique.
ALTER TABLE fitness_daily ADD COLUMN id uuid NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE fitness_daily DROP CONSTRAINT fitness_daily_pkey;
ALTER TABLE fitness_daily ADD PRIMARY KEY(id);
ALTER TABLE fitness_daily ADD CONSTRAINT fitness_daily_owner_day_key UNIQUE(user_pid,day);
ALTER TABLE fitness_daily ALTER COLUMN id DROP DEFAULT;

-- +goose Down
ALTER TABLE fitness_daily DROP CONSTRAINT fitness_daily_pkey;
ALTER TABLE fitness_daily DROP CONSTRAINT fitness_daily_owner_day_key;
ALTER TABLE fitness_daily ADD PRIMARY KEY(user_pid,day);
ALTER TABLE fitness_daily DROP COLUMN id;
