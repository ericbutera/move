package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/activityachievement"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/ericbutera/move/internal/storage/ent/segmentsummary"
	"github.com/ericbutera/move/internal/storage/segmentstate"
	"github.com/google/uuid"
)

// Replace keeps the identity and metadata while replacing only this route's outputs.
func (repository *Repository) Replace(ctx context.Context, reference segment.Reference, value segment.Definition) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := replaceDefinition(ctx, tx.Client(), reference, value); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func replacementNeeded(ctx context.Context, client *ent.Client, reference segment.Reference, value segment.Definition) (bool, error) {
	if value.Builder == nil || reference.ID == uuid.Nil || reference.CreatedAt.IsZero() {
		return false, segment.ErrInvalidReference
	}

	if err := segmentstate.LockDefinitionChanges(ctx, client, reference.UserID); err != nil {
		return false, err
	}

	saved, err := client.Segment.Query().Where(row.IDEQ(reference.ID), row.UserPidEQ(reference.UserID), row.CreatedAtEQ(reference.CreatedAt)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return false, segment.ErrNotFound
	}

	if err != nil {
		return false, err
	}

	if saved.Sha256 == value.SHA256 {
		return false, nil
	}

	if saved.Sha256 != reference.SHA256 {
		return false, segment.ErrBuilderChanged
	}

	duplicate, err := client.Segment.Query().Where(row.UserPidEQ(reference.UserID), row.Sha256EQ(value.SHA256), row.IDNEQ(reference.ID)).Exist(ctx)
	if err != nil {
		return false, err
	}

	if duplicate {
		return false, segment.ErrInvalidEdit
	}

	return true, nil
}

func replaceDefinition(ctx context.Context, client *ent.Client, reference segment.Reference, value segment.Definition) error {
	needed, err := replacementNeeded(ctx, client, reference, value)
	if err != nil || !needed {
		return err
	}

	if err := clearDefinitionOutputs(ctx, client, reference); err != nil {
		return err
	}

	if err := client.Segment.UpdateOneID(reference.ID).
		SetSha256(value.SHA256).SetSourceURI(value.SourceURI).
		SetOriginalFilename(value.OriginalFilename).SetFormat(value.Format).SetTitle(value.Title).
		SetDistanceMeters(value.DistanceMeters).ClearElevationChangeM().ClearAverageGradePercent().
		SetNillableElevationChangeM(value.ElevationChangeM).SetNillableAverageGradePercent(value.AverageGradePercent).
		SetProcessingStatus(string(segment.ProcessingPending)).Exec(ctx); err != nil {
		return err
	}

	if err := writePoints(ctx, client, reference.ID, value.Points); err != nil {
		return err
	}

	if err := writeBuilderSource(ctx, client, reference.ID, value.Builder); err != nil {
		return err
	}

	return segmentstate.InvalidateOwner(ctx, client, reference.UserID)
}

func clearDefinitionOutputs(ctx context.Context, client *ent.Client, reference segment.Reference) error {
	ids, err := affectedActivities(ctx, client, reference.UserID, reference.ID)
	if err != nil {
		return err
	}
	// Match-result cascades remove efforts, awards, views, yearly bests and split facts.
	for _, query := range []string{
		"DELETE FROM segment_match_results WHERE segment_id=$1",
		"DELETE FROM segment_split_summaries WHERE segment_id=$1",
		"DELETE FROM segment_points WHERE segment_id=$1",
	} {
		if _, err := client.ExecContext(ctx, query, reference.ID); err != nil {
			return err
		}
	}

	if _, err := client.SegmentSummary.Delete().Where(segmentsummary.IDEQ(reference.ID)).Exec(ctx); err != nil {
		return err
	}

	_, err = client.ActivityAchievement.Delete().Where(activityachievement.IDIn(ids...),
		activityachievement.UserPidEQ(reference.UserID)).Exec(ctx)

	return err
}
