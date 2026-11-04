// Package heatmaps persists selected-route contributions and serves bounded private tiles.
package heatmaps

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func New(client *ent.Client) *Repository { return &Repository{client: client} }

// Prepare publishes only eligible current selections; saved route parts preserve all GPS breaks.
func (repository *Repository) Prepare(ctx context.Context, reference activity.Reference) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	selected, err := tx.Activity.Query().Where(activityrow.IDEQ(reference.ID), activityrow.UserPidEQ(reference.UserID),
		activityrow.RecordingIDEQ(reference.RecordingID), activityrow.RecordingSha256EQ(reference.SHA256),
		activityrow.DeletedAtIsNil()).ForShare().Only(ctx)
	if ent.IsNotFound(err) {
		return tx.Rollback()
	}

	if err != nil {
		return errors.Join(err, tx.Rollback())
	}

	if !selected.Sport.IsCycling() || selected.Sport == activity.SportIndoorTrainerRide ||
		selected.Sport == activity.SportVirtualRide {
		return tx.Rollback()
	}

	_, err = tx.ExecContext(ctx, `INSERT INTO heatmap_contributions(activity_id,recording_id,route)
 SELECT a.id,a.recording_id,ST_Multi(ST_Collect(p.route)) FROM activities a
 JOIN recordings r ON r.id=a.recording_id JOIN route_parts p ON p.recording_id=r.id
 WHERE a.id=$1 AND a.user_pid=$2 AND a.recording_id=$3 AND a.recording_sha256=$4
 AND a.deleted_at IS NULL AND a.sport IN
 ('ride','mountain_bike','gravel_ride','road_ride','cyclocross_ride',
 'bmx_ride','track_ride','handcycle','recumbent_ride','velomobile','mixed_surface_ride')
 AND r.indoor IS NOT TRUE AND r.virtual IS NOT TRUE
 GROUP BY a.id,a.recording_id ON CONFLICT(activity_id) DO UPDATE
 SET recording_id=EXCLUDED.recording_id,route=EXCLUDED.route`, reference.ID, reference.UserID,
		reference.RecordingID, reference.SHA256)
	if err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

const filters = ` AND ($2='' OR a.sport=$2)
 AND (NULLIF($3,'' )::timestamptz IS NULL OR a.started_at >= NULLIF($3,'')::timestamptz)
 AND (NULLIF($4,'')::timestamptz IS NULL OR a.started_at < NULLIF($4,'')::timestamptz)`

func (repository *Repository) Metadata(ctx context.Context, owner uuid.UUID, request models.HeatmapRequest,
) (result models.HeatmapMetadata, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT count(h.activity_id),
 count(*) FILTER(WHERE h.activity_id IS NULL),ST_XMin(ST_Extent(h.route)),ST_YMin(ST_Extent(h.route)),
 ST_XMax(ST_Extent(h.route)),ST_YMax(ST_Extent(h.route)) FROM activities a
 JOIN recordings r ON r.id=a.recording_id LEFT JOIN heatmap_contributions h
 ON h.activity_id=a.id AND h.recording_id=a.recording_id
 WHERE a.user_pid=$1 AND a.deleted_at IS NULL AND r.indoor IS NOT TRUE AND r.virtual IS NOT TRUE
 AND EXISTS(SELECT 1 FROM route_parts p WHERE p.recording_id=a.recording_id)
 AND a.sport IN ('ride','mountain_bike','gravel_ride','road_ride','cyclocross_ride',
 'bmx_ride','track_ride','handcycle','recumbent_ride','velomobile','mixed_surface_ride')`+
		filters, owner, request.Sport, request.From, request.To)
	if err != nil {
		return result, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if rows.Next() {
		if err := rows.Scan(&result.Count, &result.Pending, &result.West, &result.South,
			&result.East, &result.North); err != nil {
			return result, err
		}
	}

	return result, rows.Err()
}
