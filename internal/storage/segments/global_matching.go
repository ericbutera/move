package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

func (repository *Repository) matchGlobalActivity(ctx context.Context, reference activity.Reference, input matchingInput) error {
	after := uuid.Nil
	for {
		definitions, err := repository.client.Segment.Query().Where(row.IDGT(after)).Order(row.ByID()).Limit(25).All(ctx)
		if err != nil {
			return err
		}

		for _, definition := range definitions {
			found, err := repository.globalMatchPublished(ctx, reference.RecordingID, definition.ID)
			if err != nil {
				return err
			}

			if found {
				after = definition.ID

				continue
			}

			if err := repository.matchGlobalRoute(ctx, reference, input, definition); err != nil {
				return err
			}

			after = definition.ID
		}

		if len(definitions) < 25 {
			return nil
		}
	}
}

func (repository *Repository) matchGlobalDefinition(ctx context.Context, reference activity.Reference, id uuid.UUID, rematch bool) error {
	if !rematch {
		found, err := repository.globalMatchPublished(ctx, reference.RecordingID, id)
		if err != nil || found {
			return err
		}
	}

	definition, err := repository.client.Segment.Query().Where(row.IDEQ(id)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}

	if err != nil {
		return err
	}

	input, err := repository.matchingInput(ctx, reference)
	if errors.Is(err, activity.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	return repository.matchGlobalRoute(ctx, reference, input, definition)
}

func (repository *Repository) globalMatchPublished(ctx context.Context, recordingID, id uuid.UUID) (found bool, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, "SELECT 1 FROM segment_global_matches WHERE recording_id=$1 AND segment_id=$2", recordingID, id)
	if err != nil {
		return false, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	return rows.Next(), rows.Err()
}

func (repository *Repository) matchGlobalRoute(ctx context.Context, reference activity.Reference, input matchingInput, saved *ent.Segment) error {
	points, err := ReadPoints(ctx, repository.client, saved.ID)
	if err != nil {
		return err
	}

	definition := segment.Definition{SavedSegment: summary(saved), Points: points}

	projection, err := input.match(definition)
	if err != nil {
		return err
	}

	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := writeGlobalMatch(ctx, tx.Client(), reference, definition.Reference(saved.UserPid), projection, input.sport); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func writeGlobalMatch(ctx context.Context, client *ent.Client, reference activity.Reference, definition segment.Reference, projection matchProjection, sport activity.Sport) error {
	publish, err := lockMatchPublication(ctx, client, reference, definition, sport, true)
	if err != nil || !publish {
		return err
	}

	if _, err := client.ExecContext(ctx, "DELETE FROM segment_global_matches WHERE recording_id=$1 AND segment_id=$2", reference.RecordingID, definition.ID); err != nil {
		return err
	}

	if _, err := client.ExecContext(ctx, "INSERT INTO segment_global_matches(recording_id,segment_id,activity_id) VALUES($1,$2,$3)", reference.RecordingID, definition.ID, reference.ID); err != nil {
		return err
	}

	for offset := 0; offset < len(projection.efforts); offset += 1000 {
		builders := make([]*ent.SegmentGlobalEffortCreate, 0, min(1000, len(projection.efforts)-offset))
		for _, effort := range projection.efforts[offset:min(offset+1000, len(projection.efforts))] {
			if effort.StartedAt == nil || effort.DurationSeconds == nil {
				continue
			}

			builders = append(builders, client.SegmentGlobalEffort.Create().
				SetID(effortID(reference.RecordingID, definition.ID, effort)).SetSegmentID(definition.ID).
				SetRecordingID(reference.RecordingID).SetActivityID(reference.ID).SetUserPid(reference.UserID).
				SetStartedAt(*timestamp.Microseconds(effort.StartedAt)).SetStartedAtNs(timestamp.Nanoseconds(effort.StartedAt)).SetDurationSeconds(*effort.DurationSeconds))
		}

		if len(builders) > 0 {
			if err := client.SegmentGlobalEffort.CreateBulk(builders...).Exec(ctx); err != nil {
				return err
			}
		}
	}

	return nil
}
