-- +goose Up
ALTER TABLE activity_imports DROP COLUMN allow_duplicates;
UPDATE activity_imports SET status = 'ignored' WHERE status = 'rejected_duplicate';

-- +goose Down
ALTER TABLE activity_imports ADD COLUMN allow_duplicates boolean NOT NULL DEFAULT false;
UPDATE activity_imports SET status = 'rejected_duplicate' WHERE status = 'ignored';
