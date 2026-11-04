-- +goose Up
ALTER TABLE users ADD COLUMN unit_system text NOT NULL DEFAULT 'imperial'
 CHECK(unit_system IN ('metric','imperial','mixed'));

-- +goose Down
ALTER TABLE users DROP COLUMN unit_system;
