package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (repository *Repository) BuilderOrigin(ctx context.Context, owner, id uuid.UUID) (result segment.BuilderSource, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT b.activity_id,b.recording_id,b.recording_sha256,b.part_no,b.first_sample,b.last_sample FROM segment_builder_sources b JOIN segments s ON s.id=b.segment_id WHERE s.user_pid=$1 AND s.id=$2`, owner, id)
	if err != nil {
		return result, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return result, errors.Join(segment.ErrNotFound, rows.Err())
	}

	if err := rows.Scan(&result.ActivityID, &result.RecordingID, &result.SHA256, &result.PartNo, &result.FirstSample, &result.LastSample); err != nil {
		return result, err
	}

	return result, rows.Err()
}

func (repository *Repository) decorate(ctx context.Context, owner uuid.UUID, values []segment.SavedSegment) error {
	if err := repository.decorateStars(ctx, owner, values); err != nil {
		return err
	}

	return repository.statistics(ctx, owner, values)
}
