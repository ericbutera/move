// Package heatmaps persists selected-route contributions and serves bounded private tiles.
package heatmaps

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/spatial"
)

type Repository struct{ client *ent.Client }

func New(client *ent.Client) *Repository { return &Repository{client: client} }

// Prepare publishes full multipart geography, its bounds and one static map transform.
// Activity mutations hold the conflicting selection lock and reset only this row.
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

	_, err = tx.ExecContext(ctx, `WITH geography AS (
 SELECT ST_Multi(ST_Collect(route ORDER BY part_no)) shape FROM route_parts p WHERE recording_id=$3
 AND ($5<>$8 OR EXISTS(SELECT 1 FROM recording_sessions s WHERE s.recording_id=p.recording_id
 AND p.first_sample>=s.first_sample AND p.last_sample<s.first_sample+s.sample_count
 AND s.sport=ANY($9) AND s.indoor IS NOT TRUE AND s.virtual IS NOT TRUE))
 )
 UPDATE heatmap_contributions h SET route=ST_Transform(g.shape,$7::integer),
 west=ST_XMin(g.shape),south=ST_YMin(g.shape),east=ST_XMax(g.shape),north=ST_YMax(g.shape)
 FROM geography g WHERE h.activity_id=$1 AND h.user_pid=$2 AND h.recording_id=$3
 AND h.recording_sha256=$4 AND h.sport=$5 AND h.eligible
 AND EXISTS(SELECT 1 FROM recordings r WHERE r.id=$3 AND r.user_pid=$2 AND r.sha256=$4 AND r.stage=$6)`,
		reference.ID, reference.UserID, reference.RecordingID, reference.SHA256,
		selected.Sport, activity.RecordingComplete, spatial.SRIDWebMercator,
		activity.SportMultisport, activity.CyclingRouteSports())
	if err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

const filters = ` AND ($2='' OR h.sport=$2)
 AND (NULLIF($3,'')::timestamptz IS NULL OR h.started_at >= NULLIF($3,'')::timestamptz)
 AND (NULLIF($4,'')::timestamptz IS NULL OR h.started_at < NULLIF($4,'')::timestamptz)`
