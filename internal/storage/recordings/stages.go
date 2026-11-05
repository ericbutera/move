package recordings

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/ent"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/google/uuid"
)

// Draft reads the canonical retained source header for worker stages only.
// Public summary reads and selection require every output to be complete.
func (repository *Repository) Draft(ctx context.Context, source activity.Import,
	id string,
) (activity.Recording, error) {
	row, err := findHeader(ctx, repository.client, source, id)
	if err != nil {
		return activity.Recording{}, err
	}

	return fromHeader(row), nil
}

func findHeader(ctx context.Context,
	client *ent.Client,
	source activity.Import,
	id string) (*ent.Recording,
	error,
) {
	recordingID, err := uuid.Parse(id)
	if err != nil {
		return nil, activity.ErrInvalidReference
	}

	row, err := client.Recording.Query().Where(recordingrow.IDEQ(recordingID),
		recordingrow.UserPidEQ(source.UserID),
		recordingrow.SourceEQ(source.Source), recordingrow.SourceIDEQ(source.SourceID),
		recordingrow.SourceSha256EQ(source.SHA256),

		recordingrow.SourceURIEQ(source.RawActivity)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, activity.ErrInvalidReference
	}

	return row, err
}

// SaveDetail applies linked metadata exactly once to the canonical native header.
func (repository *Repository) SaveDetail(ctx context.Context, source activity.Import, id string,
	metadata activity.SourceMetadata,
) error {
	return repository.advance(ctx, source, id, activity.RecordingDetail, func(value *activity.Recording) {
		if metadata.Provider != "" {
			recording.Enrich(value, metadata)
		}
	})
}

func (repository *Repository) SaveSummary(ctx context.Context, source activity.Import, id string) error {
	return repository.advance(ctx, source, id, activity.RecordingSummary, nil)
}

func (repository *Repository) SaveRoute(ctx context.Context, source activity.Import, id string) error {
	return repository.advance(ctx, source, id, activity.RecordingComplete, nil)
}

// advance locks one recording for a single output transaction. Retries reuse the
// completed output; an earlier stage cannot alter a later or complete snapshot.
func (repository *Repository) advance(ctx context.Context, source activity.Import, id string, stage int,
	transform func(*activity.Recording),
) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := advance(ctx, tx.Client(), source, id, stage, transform); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func advance(ctx context.Context, client *ent.Client, source activity.Import, id string, stage int,
	transform func(*activity.Recording),
) error {
	recordingID, err := uuid.Parse(id)
	if err != nil {
		return activity.ErrInvalidReference
	}

	if err := lockRecording(ctx, client, recordingID); err != nil {
		return err
	}

	row, err := findHeader(ctx, client, source, id)
	if err != nil {
		return err
	}

	if row.Stage >= stage {
		return nil
	}

	if row.Stage != stage-1 {
		return activity.ErrIncompleteRecording
	}

	if stage == activity.RecordingComplete {
		return completeRoute(ctx, client, row.ID)
	}

	value := fromHeader(row)
	if err := readChildren(ctx, client, &value, row.ID); err != nil {
		return err
	}

	previous, err := identify(value)
	if err != nil {
		return err
	}

	if previous.SHA256 != row.Sha256 {
		return activity.ErrInvalidReference
	}

	if stage == activity.RecordingSummary {
		if err := summarizeSaved(ctx, client, &value, row.ID); err != nil {
			return err
		}
	} else if transform != nil {
		transform(&value)
	}

	reference, err := identify(value)
	if err != nil {
		return err
	}

	return updateHeader(ctx, client, value, reference, stage)
}

func lockRecording(ctx context.Context, client *ent.Client, id uuid.UUID) (resultErr error) {
	rows, err := client.QueryContext(ctx, "SELECT id FROM recordings WHERE id = $1 FOR UPDATE", id)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}

		return activity.ErrInvalidReference
	}

	return nil
}

func readChildren(ctx context.Context, client *ent.Client, value *activity.Recording, id uuid.UUID) error {
	var err error

	value.Samples, err = readSamples(ctx, client, id)
	if err != nil {
		return err
	}

	value.Laps, err = readLaps(ctx, client, id)
	if err != nil {
		return err
	}

	value.Events, err = readEvents(ctx, client, id)
	if err != nil {
		return err
	}

	value.Sessions, err = readSessions(ctx, client, id)

	return err
}

// Route output uses SQL directly; it never loads the full observation set into a worker payload.
func completeRoute(ctx context.Context, client *ent.Client, id uuid.UUID) error {
	if err := writeRoute(ctx, client, id); err != nil {
		return err
	}

	return client.Recording.UpdateOneID(id).SetStage(activity.RecordingComplete).Exec(ctx)
}
