package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/fitness"
	"github.com/google/uuid"
)

// selectSourceRecording saves any input identified by an owner, source and producer ID.
func selectSourceRecording(ctx context.Context, client *ent.Client,
	value activity.Recording, reference activity.Reference,
) error {
	existing, err := client.Activity.Query().Where(activityrow.IDEQ(reference.ID)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		err = client.Activity.Create().
			SetID(reference.ID).SetUserPid(reference.UserID).SetSha256(value.Source.SHA256).
			SetSource(value.Source.SourceName()).SetSourceID(value.Source.SourceID).
			SetRecordingID(reference.RecordingID).SetRecordingSha256(reference.SHA256).
			SetSport(value.Summary.Sport).SetNillableStartedAt(value.Summary.StartedAt).Exec(ctx)
		if err != nil {
			return err
		}

		return fitness.InvalidateActivity(ctx, client, reference.UserID, reference.ID)
	}

	if err != nil {
		return err
	}

	if existing.UserPid != reference.UserID {
		return activity.ErrInvalidReference
	}

	// Re-delivering identical source bytes must not undo an explicit native reprocessing.
	// That operation publishes its replacement through the separate expected-selection guard.
	if existing.DeletedAt != nil || existing.Sha256 == value.Source.SHA256 {
		return nil
	}

	update := client.Activity.UpdateOneID(reference.ID).
		SetSha256(value.Source.SHA256).SetRecordingID(reference.RecordingID).SetRecordingSha256(reference.SHA256).
		ClearMatchingError().ClearViewsError().ClearFitnessError().ClearClimbsError().ClearHeartRateZonesError().
		ClearResolvedLocationName().ClearResolvedLocationSource()

	if value.Summary.StartedAt == nil {
		update.ClearStartedAt()
	} else {
		update.SetStartedAt(*value.Summary.StartedAt)
	}

	if existing.EditedSport == nil {
		update.SetSport(value.Summary.Sport)
	}

	if err := update.Exec(ctx); err != nil {
		return err
	}

	return invalidateOutputs(ctx, client, reference.ID, reference.UserID, existing.RecordingID)
}

// DeleteSource uses normal owner-scoped activity deletion for an external source identifier.
func (repository *Repository) DeleteSource(ctx context.Context, owner uuid.UUID, source, sourceID string) error {
	row, err := repository.client.Activity.Query().Where(activityrow.UserPidEQ(owner),
		activityrow.SourceEQ(source), activityrow.SourceIDEQ(sourceID)).Only(ctx)
	if ent.IsNotFound(err) {
		return activity.ErrNotFound
	}

	if err != nil {
		return err
	}

	return repository.Delete(ctx, owner, row.ID)
}
