package segments

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (repository *Repository) EditBuilder(ctx context.Context, owner uuid.UUID, request models.SegmentRequest) (models.SegmentBuilder, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.SegmentBuilder{}, err
	}

	result, err := (&Repository{client: tx.Client()}).editBuilder(ctx, owner, request.ID)
	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) editBuilder(ctx context.Context, owner, id uuid.UUID) (models.SegmentBuilder, error) {
	saved, err := repository.Get(ctx, owner, id)
	if err != nil {
		return models.SegmentBuilder{}, err
	}

	source, err := repository.BuilderOrigin(ctx, owner, id)
	if err != nil {
		return models.SegmentBuilder{}, err
	}

	page, err := repository.builderSourcePage(ctx, source)
	if err != nil {
		return models.SegmentBuilder{}, err
	}

	result, err := repository.builder(ctx, owner, models.SegmentBuilderRequest{ID: source.ActivityID, Page: page})
	if err != nil {
		return result, err
	}

	if result.RecordingID != source.RecordingID || result.SHA256 != source.SHA256 || result.PartNo != source.PartNo {
		return result, segment.ErrBuilderChanged
	}

	if result.Status == "ready" && (!slices.ContainsFunc(result.Points, func(point segment.BuilderPoint) bool { return point.SampleNo == source.FirstSample }) || !slices.ContainsFunc(result.Points, func(point segment.BuilderPoint) bool { return point.SampleNo == source.LastSample })) {
		return result, segment.ErrBuilderChanged
	}

	result.Edit = &models.SegmentBuilderEdit{ID: id, SHA256: saved.SourceSHA256, Title: saved.Title, FirstSample: source.FirstSample, LastSample: source.LastSample}

	return result, nil
}

func (repository *Repository) builderSourcePage(ctx context.Context, source segment.BuilderSource) (page int, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, "SELECT count(*) FROM route_parts WHERE recording_id=$1 AND part_no<=$2", source.RecordingID, source.PartNo)
	if err != nil {
		return 0, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return 0, errors.Join(segment.ErrInvalid, rows.Err())
	}

	if err := rows.Scan(&page); err != nil {
		return 0, err
	}

	return page, rows.Err()
}
