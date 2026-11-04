-- +goose Up
ALTER TABLE route_parts ADD COLUMN display_route geometry(LineString, 4326);

-- +goose Down
ALTER TABLE route_parts DROP COLUMN display_route;
