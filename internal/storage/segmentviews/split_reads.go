package segmentviews

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (repository *Repository) Splits(ctx context.Context, owner uuid.UUID, request models.SegmentSplitsRequest) (models.SegmentSplits, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.SegmentSplits{}, err
	}

	result, err := (&Repository{client: tx.Client()}).splits(ctx, owner, request)
	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) splits(ctx context.Context, owner uuid.UUID, request models.SegmentSplitsRequest) (models.SegmentSplits, error) {
	result := models.SegmentSplits{SplitCount: request.Count, Status: models.SplitPending, SelectedStatus: models.SplitPending, Sections: []models.SegmentSplitSection{}}
	if err := repository.authorize(ctx, owner, request.ID); err != nil {
		return result, err
	}

	if request.EffortID != uuid.Nil {
		if err := repository.authorizeSplitEffort(ctx, owner, request); err != nil {
			return result, err
		}
	}

	reference, err := repository.splitSummary(ctx, owner, request, &result)
	if err != nil || result.CalculatedAt == nil {
		return result, err
	}

	if result.EffortCount == 0 {
		result.Status, result.SelectedStatus = models.SplitEmpty, models.SplitUnavailable

		return result, nil
	}

	sections, err := repository.bestSplitSections(ctx, owner, request)
	if err != nil {
		return result, err
	}

	for _, section := range sections {
		if section.Best == nil {
			result.TheoreticalSeconds = nil

			return result, nil
		}
	}

	result.Status, result.Sections = models.SplitReady, sections

	if request.EffortID == uuid.Nil {
		request.EffortID = reference
	}

	err = repository.selectedSplit(ctx, owner, request, &result)

	return result, err
}

func (repository *Repository) splitSummary(ctx context.Context, owner uuid.UUID, request models.SegmentSplitsRequest, result *models.SegmentSplits) (id uuid.UUID, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT effort_count,theoretical_seconds,reference_effort_id,calculated_at
 FROM segment_split_summaries WHERE segment_id=$1 AND user_pid=$2 AND split_count=$3`, request.ID, owner, request.Count)
	if err != nil {
		return id, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return id, rows.Err()
	}

	var reference *uuid.UUID
	if err := rows.Scan(&result.EffortCount, &result.TheoreticalSeconds, &reference, &result.CalculatedAt); err != nil {
		return id, err
	}

	if reference != nil {
		id = *reference
	}

	return id, rows.Err()
}

func (repository *Repository) authorizeSplitEffort(ctx context.Context, owner uuid.UUID, request models.SegmentSplitsRequest) (resultErr error) {
	rows, err := repository.client.QueryContext(ctx, "SELECT 1 FROM segment_efforts WHERE id=$1 AND segment_id=$2 AND user_pid=$3", request.EffortID, request.ID, owner)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return errors.Join(segment.ErrNotFound, rows.Err())
	}

	return rows.Err()
}
