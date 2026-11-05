-- +goose Up
CREATE TABLE recording_route_displays (
 recording_id uuid PRIMARY KEY REFERENCES recordings(id) ON DELETE CASCADE,
 source_part_count integer NOT NULL CHECK (source_part_count>=0),
 source_point_count integer NOT NULL CHECK (source_point_count>=0),
 simplified boolean NOT NULL,
 route geometry(MultiLineString,4326),
 part_count integer GENERATED ALWAYS AS (COALESCE(ST_NumGeometries(route),0)) STORED,
 point_count integer GENERATED ALWAYS AS (COALESCE(ST_NPoints(route),0)) STORED,
 status text GENERATED ALWAYS AS (CASE
 WHEN COALESCE(ST_NumGeometries(route),0)=0 THEN 'empty'
 WHEN ST_NumGeometries(route)>1000 OR ST_NPoints(route)>100000 THEN 'unavailable'
 ELSE 'ready' END) STORED,
 unavailable_reason text GENERATED ALWAYS AS (CASE
 WHEN ST_NumGeometries(route)>1000 THEN 'part_limit'
 WHEN ST_NPoints(route)>100000 THEN 'point_limit'
 ELSE '' END) STORED
);
-- Move the existing display, including legacy unsimplified geometry, without
-- parsing originals or changing native route parts.
INSERT INTO recording_route_displays(recording_id,source_part_count,source_point_count,simplified,route)
SELECT r.id,count(p.recording_id),COALESCE(sum(ST_NPoints(p.route)),0),
 COALESCE(bool_or(p.display_route IS NOT NULL),false),
 ST_Multi(ST_Collect(COALESCE(p.display_route,p.route) ORDER BY p.part_no))
 FROM recordings r LEFT JOIN route_parts p ON p.recording_id=r.id
 WHERE r.stage=4 GROUP BY r.id;
ALTER TABLE route_parts DROP COLUMN display_route;

ALTER TABLE recording_climbs
 ADD COLUMN route_source_part_count integer CHECK (route_source_part_count>=0),
 ADD COLUMN route_source_point_count integer CHECK (route_source_point_count>=0),
 ADD COLUMN route_part_count integer GENERATED ALWAYS AS (COALESCE(ST_NumGeometries(route),0)) STORED,
 ADD COLUMN route_point_count integer GENERATED ALWAYS AS (COALESCE(ST_NPoints(route),0)) STORED,
 ADD COLUMN display_status text GENERATED ALWAYS AS (CASE
 WHEN ST_NumGeometries(route)>1000 OR ST_NPoints(route)>100000 THEN 'unavailable'
 ELSE route_status END) STORED,
 ADD COLUMN display_unavailable_reason text GENERATED ALWAYS AS (CASE
 WHEN ST_NumGeometries(route)>1000 THEN 'part_limit'
 WHEN ST_NPoints(route)>100000 THEN 'point_limit'
 ELSE route_unavailable_reason END) STORED;
-- An older unavailable overlay did not retain its complete source size.
-- Preserve that unknown until the ordinary climb stage republishes it.
UPDATE recording_climbs SET route_source_part_count=route_part_count,
 route_source_point_count=route_point_count WHERE route_status<>'unavailable';

-- +goose Down
ALTER TABLE recording_climbs
 DROP COLUMN display_unavailable_reason,
 DROP COLUMN display_status,
 DROP COLUMN route_point_count,
 DROP COLUMN route_part_count,
 DROP COLUMN route_source_point_count,
 DROP COLUMN route_source_part_count;
ALTER TABLE route_parts ADD COLUMN display_route geometry(LineString,4326);
WITH ordered AS (
 SELECT recording_id,part_no,row_number() OVER(PARTITION BY recording_id ORDER BY part_no)::integer ordinal
 FROM route_parts
)
UPDATE route_parts p SET display_route=ST_GeometryN(d.route,o.ordinal)
 FROM ordered o JOIN recording_route_displays d ON d.recording_id=o.recording_id
 WHERE p.recording_id=o.recording_id AND p.part_no=o.part_no AND d.simplified;
DROP TABLE recording_route_displays;
