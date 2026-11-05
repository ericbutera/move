package segments

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/spatial"
	"github.com/google/uuid"
)

func writeMatchRoute(ctx context.Context, client *ent.Client, reference activity.Reference, id uuid.UUID,
	route recording.WindowRouteResult,
) error {
	encoded, err := spatial.EncodeRoute(route.Route)
	if err != nil {
		return err
	}

	_, err = client.ExecContext(ctx, `UPDATE segment_match_results SET
 route=CASE WHEN $3='ready' THEN ST_GeomFromGeoJSON($4::text) END,
 route_source_part_count=$5,route_source_point_count=$6 WHERE recording_id=$1 AND segment_id=$2`,
		reference.RecordingID, id, route.Status, string(encoded), route.SourcePartCount, route.SourcePointCount)

	return err
}
