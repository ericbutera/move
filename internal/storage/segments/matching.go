package segments

import (
	"context"
	"errors"
	"strconv"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
)

// MatchActivity consumes the exact selected native snapshot and its saved edges.
// A late activity task cannot publish into a replacement or deleted activity.
func (repository *Repository) MatchActivity(ctx context.Context, reference activity.Reference) error {
	selected, err := selectedRecording(ctx, repository.client, reference)
	if err != nil || !selected {
		return err
	}

	value, decisions, err := recordings.New(repository.client).DerivedInput(ctx, reference.UserID, reference.RecordingID)
	if err != nil {
		return err
	}

	observations, err := segment.Observations(value.Samples, decisions)
	if err != nil {
		return err
	}

	if (value.Summary.Context.Indoor != nil && *value.Summary.Context.Indoor) ||
		(value.Summary.Context.Virtual != nil && *value.Summary.Context.Virtual) {
		observations = nil
	}

	after := uuid.Nil
	for {
		definitions, err := repository.definitions(ctx, reference.UserID, after)
		if err != nil {
			return err
		}

		for _, definition := range definitions {
			efforts := segment.Match(definition, observations)
			if err := repository.replaceEfforts(ctx, reference, definition.ID, efforts); err != nil {
				return err
			}

			after = definition.ID
		}

		if len(definitions) < 25 {
			return nil
		}
	}
}

func selectedRecording(ctx context.Context, client *ent.Client, reference activity.Reference) (bool, error) {
	return client.Activity.Query().Where(activityrow.IDEQ(reference.ID), activityrow.UserPidEQ(reference.UserID),
		activityrow.RecordingIDEQ(reference.RecordingID), activityrow.RecordingSha256EQ(reference.SHA256),
		activityrow.DeletedAtIsNil()).Exist(ctx)
}

func (repository *Repository) replaceEfforts(ctx context.Context, reference activity.Reference,
	id uuid.UUID, efforts []segment.Effort,
) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := replaceEfforts(ctx, tx.Client(), reference, id, efforts); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func replaceEfforts(ctx context.Context, client *ent.Client, reference activity.Reference,
	id uuid.UUID, efforts []segment.Effort,
) error {
	// Serialize replacements on this recording; transactions never nest segment locks.
	if _, err := client.ExecContext(ctx, "SELECT id FROM recordings WHERE id=$1 FOR UPDATE",
		reference.RecordingID); err != nil {
		return err
	}

	selected, err := selectedRecording(ctx, client, reference)
	if err != nil || !selected {
		return err
	}

	exists, err := lockDefinition(ctx, client, reference.UserID, id)
	if err != nil || !exists {
		return err
	}

	if _, err := client.ExecContext(ctx, `INSERT INTO segment_match_results(recording_id,segment_id)
 VALUES($1,$2) ON CONFLICT DO NOTHING`, reference.RecordingID, id); err != nil {
		return err
	}

	if _, err := client.ExecContext(ctx, "DELETE FROM segment_efforts WHERE recording_id=$1 AND segment_id=$2",
		reference.RecordingID, id); err != nil {
		return err
	}

	for _, effort := range efforts {
		key := id.String() + ":" +
			strconv.Itoa(effort.FirstSample) + ":" + strconv.Itoa(effort.LastSample)

		effortID := uuid.NewSHA1(reference.RecordingID, []byte(key))
		if _, err := client.ExecContext(ctx, `INSERT INTO segment_efforts
  (id,segment_id,recording_id,first_sample,last_sample,distance_m,duration_seconds)
  VALUES($1,$2,$3,$4,$5,$6,$7)`, effortID, id, reference.RecordingID,
			effort.FirstSample, effort.LastSample, effort.DistanceMeters, effort.DurationSeconds); err != nil {
			return err
		}
	}

	return nil
}

// Hold the definition through publication so a concurrent delete cannot leave
// either a result or effort for a definition that no longer exists.
func lockDefinition(ctx context.Context, client *ent.Client, owner, id uuid.UUID) (found bool, resultErr error) {
	rows, err := client.QueryContext(ctx, "SELECT id FROM segments WHERE id=$1 AND user_pid=$2 FOR SHARE", id, owner)
	if err != nil {
		return false, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	return rows.Next(), rows.Err()
}
