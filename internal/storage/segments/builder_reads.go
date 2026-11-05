package segments

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (repository *Repository) Builder(ctx context.Context, owner uuid.UUID, request models.SegmentBuilderRequest) (models.SegmentBuilder, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.SegmentBuilder{}, err
	}

	result, err := (&Repository{client: tx.Client()}).builder(ctx, owner, request)
	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) builder(ctx context.Context, owner uuid.UUID, request models.SegmentBuilderRequest) (models.SegmentBuilder, error) {
	result, err := repository.builderHeader(ctx, owner, request.ID)

	result.Page = max(1, request.Page)
	if err != nil || result.Status != "ready" {
		return result, err
	}

	if result.Page > result.TotalParts {
		return result, segment.ErrInvalid
	}

	part, err := repository.builderPart(ctx, result.RecordingID, result.Page)
	if err != nil {
		return result, err
	}

	result.PartNo, result.PointCount = part.number, part.count
	if part.count > activity.MaxRouteDisplayPoints {
		result.Status = "unavailable"

		return result, nil
	}

	result.Points, err = repository.builderPoints(ctx, result.RecordingID, part)
	if err == nil && len(result.Points) != part.count {
		return result, activity.ErrIncompleteRecording
	}

	return result, err
}

func (repository *Repository) builderHeader(ctx context.Context, owner, id uuid.UUID) (result models.SegmentBuilder, resultErr error) {
	result = models.SegmentBuilder{ActivityID: id, Points: []segment.BuilderPoint{}, Status: "pending"}

	rows, err := repository.client.QueryContext(ctx, `SELECT a.recording_id,a.recording_sha256,COALESCE(a.edited_title,r.title),d.source_part_count
 FROM activities a JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 LEFT JOIN recording_route_displays d ON d.recording_id=r.id
 WHERE a.id=$1 AND a.user_pid=$2 AND a.deleted_at IS NULL`, id, owner)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return result, errors.Join(activity.ErrNotFound, rows.Err())
	}

	var count *int
	if err := rows.Scan(&result.RecordingID, &result.SHA256, &result.Title, &count); err != nil {
		return result, err
	}

	if count != nil {
		result.TotalParts = *count

		result.Status = "ready"
		if *count == 0 {
			result.Status = "empty"
		}
	}

	return result, rows.Err()
}
