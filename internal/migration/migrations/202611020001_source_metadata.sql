-- +goose Up
ALTER TABLE recordings
 ADD COLUMN metadata_uri text,
 ADD COLUMN metadata_sha256 varchar(64),
 ADD CONSTRAINT recording_metadata_reference CHECK (
  (metadata_uri IS NULL AND metadata_sha256 IS NULL) OR
  (metadata_uri IS NOT NULL AND metadata_uri <> '' AND metadata_sha256 IS NOT NULL
   AND metadata_sha256 ~ '^[a-f0-9]{64}$')
 );

-- +goose Down
ALTER TABLE recordings DROP CONSTRAINT recording_metadata_reference,
 DROP COLUMN metadata_sha256, DROP COLUMN metadata_uri;
