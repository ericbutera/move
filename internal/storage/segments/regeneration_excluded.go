package segments

import (
	"context"
	"errors"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/ent/predicate"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	segmentrow "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

func (repository *Repository) completeExcludedPage(ctx context.Context, page segment.RegenerationPage) ([]activity.Reference, error) {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return nil, err
	}

	remaining, err := completeExcludedPage(ctx, tx.Client(), page)
	if err != nil {
		return nil, errors.Join(err, tx.Rollback())
	}

	return remaining, tx.Commit()
}

func completeExcludedPage(ctx context.Context, client *ent.Client, page segment.RegenerationPage) ([]activity.Reference, error) {
	// Lock every recording first, in UUID order, before taking the shared
	// definition lock. Never hold a definition while acquiring another recording.
	_, err := client.Recording.Query().Where(recordingrow.IDIn(regenerationRecordingIDs(page.Activities)...)).
		Select(recordingrow.FieldID).Order(recordingrow.ByID()).ForUpdate().All(ctx)
	if err != nil {
		return nil, err
	}

	selected, err := regenerationSelections(ctx, client, page.Activities)
	if err != nil {
		return nil, err
	}

	definition := page.Definition

	_, err = client.Segment.Query().Where(segmentrow.IDEQ(definition.ID), segmentrow.UserPidEQ(definition.UserID),
		segmentrow.Sha256EQ(definition.SHA256), segmentrow.CreatedAtEQ(definition.CreatedAt)).Select(segmentrow.FieldID).ForShare().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, segment.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return classifyRegenerationPage(ctx, client, page, selected)
}

func regenerationSelections(ctx context.Context, client *ent.Client, references []activity.Reference) ([]*ent.Activity, error) {
	filters := make([]predicate.Activity, 0, len(references))
	for _, reference := range references {
		filters = append(filters, activityrow.And(activityrow.IDEQ(reference.ID), activityrow.UserPidEQ(reference.UserID),
			activityrow.RecordingIDEQ(reference.RecordingID), activityrow.RecordingSha256EQ(reference.SHA256)))
	}

	return client.Activity.Query().Where(activityrow.DeletedAtIsNil(), activityrow.Or(filters...)).
		Select(activityrow.FieldID, activityrow.FieldUserPid, activityrow.FieldRecordingID, activityrow.FieldRecordingSha256).
		Order(activityrow.ByID()).ForShare().All(ctx)
}

func classifyRegenerationPage(ctx context.Context, client *ent.Client, page segment.RegenerationPage, selected []*ent.Activity) ([]activity.Reference, error) {
	points, err := ReadPoints(ctx, client, page.Definition.ID)
	if err != nil {
		return nil, err
	}

	if len(points) < 2 {
		return nil, segment.ErrInvalidReference
	}

	if len(selected) == 0 {
		return nil, nil
	}

	ids := make([]uuid.UUID, 0, len(selected))
	for _, row := range selected {
		ids = append(ids, row.ID)
	}

	nearby, err := client.Activity.Query().Where(activityrow.IDIn(ids...), func(selector *sql.Selector) {
		selector.Where(nearbyRoute(selector, boundsFor(points)))
	}).IDs(ctx)
	if err != nil {
		return nil, err
	}

	near := make(map[uuid.UUID]bool, len(nearby))
	for _, id := range nearby {
		near[id] = true
	}

	positive, err := positiveRegenerationRecordings(ctx, client, page)
	if err != nil {
		return nil, err
	}

	remaining, excluded := []activity.Reference{}, []activity.Reference{}

	for _, row := range selected {
		reference := activity.Reference{ID: row.ID, UserID: row.UserPid, RecordingID: row.RecordingID, SHA256: row.RecordingSha256}
		if near[row.ID] || positive[row.RecordingID] {
			remaining = append(remaining, reference)
		} else {
			excluded = append(excluded, reference)
		}
	}

	return remaining, writeExcludedCompletions(ctx, client, page.Definition.ID, excluded)
}

func writeExcludedCompletions(ctx context.Context, client *ent.Client, id uuid.UUID, references []activity.Reference) error {
	if len(references) == 0 {
		return nil
	}

	private := sql.Dialect(dialect.Postgres).Insert("segment_match_results").Columns("recording_id", "segment_id", "effort_count")
	global := sql.Dialect(dialect.Postgres).Insert("segment_global_matches").Columns("recording_id", "segment_id", "activity_id")

	for _, reference := range references {
		private.Values(reference.RecordingID, id, 0)
		global.Values(reference.RecordingID, id, reference.ID)
	}

	for _, insert := range []*sql.InsertBuilder{private, global} {
		insert.OnConflict(sql.ConflictColumns("recording_id", "segment_id"), sql.DoNothing())

		query, args := insert.Query()
		if _, err := client.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}

	return nil
}
