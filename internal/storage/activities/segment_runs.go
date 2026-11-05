package activities

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func (repository *Repository) SegmentRuns(ctx context.Context, owner uuid.UUID,
	request models.ActivitySegmentRunsRequest, recordingID uuid.UUID,
) (models.ActivitySegmentRuns, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.ActivitySegmentRuns{}, err
	}

	selection, published, err := selectedSegmentGroups(ctx, tx.Client(), owner,
		request.ActivitySegmentsRequest, recordingID)

	result := models.ActivitySegmentRuns{
		RecordingID: recordingID, RecordingSHA256: selection.RecordingSHA256,
		Status: selection.Status, Error: selection.Error, Page: request.Page, PerPage: models.AnalysisPageSize,
		Efforts: []models.ActivitySegmentEffort{},
	}
	if err == nil && published {
		err = (&Repository{client: tx.Client()}).readSegmentRuns(ctx, request, &result)
	}

	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) readSegmentRuns(ctx context.Context, request models.ActivitySegmentRunsRequest,
	result *models.ActivitySegmentRuns,
) error {
	total, err := repository.segmentRunCount(ctx, result.RecordingID, request.SegmentID)
	if err != nil {
		return err
	}

	result.Total = total
	request.RecordingID = result.RecordingID.String()
	result.Efforts, err = readEffortPage(ctx, repository.client, request, result.Error)

	return err
}

func (repository *Repository) segmentRunCount(ctx context.Context, recordingID, segmentID uuid.UUID,
) (count int, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT effort_count FROM segment_match_results
 WHERE recording_id=$1 AND segment_id=$2 AND effort_count>0`, recordingID, segmentID)
	if err != nil {
		return 0, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return 0, errors.Join(activity.ErrNotFound, rows.Err())
	}

	if err := rows.Scan(&count); err != nil {
		return 0, err
	}

	return count, rows.Err()
}
