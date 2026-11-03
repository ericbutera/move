// Package uploadhistory persists receipts independently of workflow retention.
package uploadhistory

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func New(client *ent.Client) *Repository { return &Repository{client: client} }

func (repository *Repository) Create(ctx context.Context, owner uuid.UUID, upload activity.Upload) error {
	_, err := repository.client.ExecContext(ctx, `INSERT INTO activity_uploads
 (id, user_pid, filename, size_bytes, created_at, status) VALUES ($1,$2,$3,$4,$5,$6)`,
		upload.ID, owner, upload.Filename, upload.SizeBytes, upload.CreatedAt, upload.Status)

	return err
}

// Update only advances active receipts; stale/retried processing cannot undo a terminal result.
func (repository *Repository) Update(ctx context.Context, outcome activity.UploadOutcome) error {
	_, err := repository.client.ExecContext(ctx, `UPDATE activity_uploads
 SET status=$3, message=$4, activity_id=(
 SELECT id FROM activities WHERE id=$5 AND user_pid=$2 AND deleted_at IS NULL
 ) WHERE id=$1 AND user_pid=$2 AND status IN ('queued','processing')`,
		outcome.ID, outcome.Owner, outcome.Status, outcome.Message, outcome.ActivityID)

	return err
}

func (repository *Repository) FindPage(ctx context.Context, owner uuid.UUID, request models.UploadListRequest,
) (result []activity.Upload, resultErr error) {
	query, args := historyQuery(owner, request).Query()

	rows, err := repository.client.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []activity.Upload{}

	for rows.Next() {
		var upload activity.Upload
		if err := rows.Scan(&upload.ID,
			&upload.Filename,
			&upload.SizeBytes,
			&upload.CreatedAt,
			&upload.Status,
			&upload.Message,
			&upload.ActivityID); err != nil {
			return result, err
		}

		result = append(result, upload)
	}

	if err := rows.Err(); err != nil {
		return result, err
	}

	return result, nil
}
