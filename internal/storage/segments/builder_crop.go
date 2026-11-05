package segments

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func (repository *Repository) Crop(ctx context.Context, owner uuid.UUID, request models.CreateSegmentFromActivityRequest) ([]segment.BuilderPoint, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}

	result, err := (&Repository{client: tx.Client()}).crop(ctx, owner, request)
	if err != nil {
		return nil, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) crop(ctx context.Context, owner uuid.UUID, request models.CreateSegmentFromActivityRequest) ([]segment.BuilderPoint, error) {
	selected, err := repository.builderHeader(ctx, owner, request.ID)
	if err != nil {
		return nil, err
	}

	if selected.RecordingID != request.Body.RecordingID || selected.SHA256 != request.Body.SHA256 {
		return nil, segment.ErrBuilderChanged
	}

	if selected.Status != "ready" {
		return nil, segment.ErrInvalid
	}

	points, err := repository.builderPoints(ctx, selected.RecordingID, builderPart{number: request.Body.PartNo, first: request.Body.FirstSample, last: request.Body.LastSample})
	if err != nil {
		return nil, err
	}

	if len(points) < 2 || points[0].SampleNo != request.Body.FirstSample || points[len(points)-1].SampleNo != request.Body.LastSample {
		return nil, segment.ErrInvalid
	}

	return points, nil
}

func writeBuilderSource(ctx context.Context, client *ent.Client, id uuid.UUID, source *segment.BuilderSource) error {
	if source == nil {
		return nil
	}

	_, err := client.ExecContext(ctx, `INSERT INTO segment_builder_sources(segment_id,activity_id,recording_id,recording_sha256,part_no,first_sample,last_sample) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(segment_id) DO UPDATE SET activity_id=EXCLUDED.activity_id,recording_id=EXCLUDED.recording_id,recording_sha256=EXCLUDED.recording_sha256,part_no=EXCLUDED.part_no,first_sample=EXCLUDED.first_sample,last_sample=EXCLUDED.last_sample`,
		id, source.ActivityID, source.RecordingID, source.SHA256, source.PartNo, source.FirstSample, source.LastSample)

	return err
}
