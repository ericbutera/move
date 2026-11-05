package recordings

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

// writeRoute retains full source parts and publishes their separate display in
// the same recording transaction. Only oversized sources are simplified.
func writeRoute(ctx context.Context, client *ent.Client, id uuid.UUID) error {
	_, err := client.ExecContext(ctx, `INSERT INTO route_parts
 (recording_id,part_no,first_sample,last_sample,sample_count,route)
 SELECT recording_id,part_no,min(sample_no),max(sample_no),count(*),ST_MakeLine(position ORDER BY sample_no)
 FROM activity_samples WHERE recording_id=$1 AND position IS NOT NULL AND gps_accepted
 GROUP BY recording_id,part_no HAVING count(*)>=2`, id)
	if err != nil {
		return err
	}

	return writeRouteDisplay(ctx, client, id)
}

func writeRouteDisplay(ctx context.Context, client *ent.Client, id uuid.UUID) error {
	const displayToleranceDegrees = 0.00005

	_, err := client.ExecContext(ctx, `WITH sizes AS (
 SELECT count(*) parts,COALESCE(sum(ST_NPoints(route)),0) points FROM route_parts WHERE recording_id=$1
 ), display AS (
 SELECT p.part_no,
 CASE WHEN s.points>$2 AND s.parts<=$3 THEN ST_SimplifyPreserveTopology(p.route,$4) ELSE p.route END shape
 FROM route_parts p CROSS JOIN sizes s WHERE p.recording_id=$1
 )
 INSERT INTO recording_route_displays(recording_id,source_part_count,source_point_count,simplified,route)
 SELECT $1,s.parts,s.points,s.points>$2 AND s.parts<=$3,
 (SELECT ST_Multi(ST_Collect(shape ORDER BY part_no)) FROM display) FROM sizes s`,
		id, activity.MaxRouteDisplayPoints, activity.MaxRouteDisplayParts, displayToleranceDegrees)

	return err
}
