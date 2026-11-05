package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
)

// ReplacementSource authorizes the selected original without loading observations.
func (repository *Repository) ReplacementSource(ctx context.Context,
	owner, id uuid.UUID,
) (activity.Replacement, error) {
	row, err := repository.ownedQuery(owner, id).WithRecording().Only(ctx)
	if ent.IsNotFound(err) {
		return activity.Replacement{}, activity.ErrNotFound
	}

	if err != nil {
		return activity.Replacement{}, err
	}

	source := recordings.Source(row.Edges.Recording)

	return activity.Replacement{Source: activity.Import(source), Expected: activity.Reference{
		ID: id, UserID: owner, RecordingID: row.RecordingID, SHA256: row.RecordingSha256,
	}}, nil
}

// Replace publishes only over the selection the request originally authorized.
// Older snapshots and user edits remain intact; deletion and concurrent replacements win.
func (repository *Repository) Replace(ctx context.Context, value activity.Recording,
	reference, expected activity.Reference,
) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := replaceSelection(ctx, tx.Client(), value, reference, expected); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	if err := heatmaps.InitializeContribution(ctx, tx.Client(), reference); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func replaceSelection(ctx context.Context, client *ent.Client, value activity.Recording,
	reference, expected activity.Reference,
) error {
	row, err := client.Activity.Query().Where(activityrow.IDEQ(expected.ID),
		activityrow.UserPidEQ(expected.UserID), activityrow.DeletedAtIsNil()).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return activity.ErrInvalidReference
	}

	if err != nil {
		return err
	}

	if row.RecordingID == reference.RecordingID && row.RecordingSha256 == reference.SHA256 {
		return nil
	}

	if row.RecordingID != expected.RecordingID || row.RecordingSha256 != expected.SHA256 {
		return activity.ErrInvalidReference
	}

	if reference.ID != expected.ID || reference.UserID != expected.UserID {
		return activity.ErrInvalidReference
	}

	completed, err := client.Recording.Query().Where(
		recordingrow.IDEQ(reference.RecordingID), recordingrow.UserPidEQ(reference.UserID),
		recordingrow.SourceSha256EQ(value.Source.SHA256), recordingrow.SourceURIEQ(value.Source.RawActivity),
		recordingrow.Sha256EQ(reference.SHA256), recordingrow.StageEQ(activity.RecordingComplete)).Exist(ctx)
	if err != nil {
		return err
	}

	if !completed {
		return activity.ErrInvalidReference
	}

	_, err = client.ExecContext(ctx,
		`UPDATE activities SET recording_id=$1,recording_sha256=$2,started_at=$3,sport=COALESCE(edited_sport,$4),
 matching_error=NULL,views_error=NULL,fitness_error=NULL,climbs_error=NULL,heart_rate_zones_error=NULL,
 resolved_location_name=NULL,resolved_location_source=NULL
 WHERE id=$5`,
		reference.RecordingID, reference.SHA256, value.Summary.StartedAt, value.Summary.Sport, expected.ID)
	if err != nil {
		return err
	}

	return invalidateOutputs(ctx, client, expected.ID, expected.UserID, expected.RecordingID)
}
