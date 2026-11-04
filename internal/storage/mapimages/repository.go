// Package mapimages publishes cached snapshots and authorizes current image reads.
package mapimages

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

type Renderer interface {
	Enabled() bool
	Render(context.Context, []activity.Coordinate, string) ([]byte, error)
}

type Repository struct {
	client   *ent.Client
	renderer Renderer
}

func New(client *ent.Client, renderer Renderer) *Repository {
	return &Repository{client: client, renderer: renderer}
}

func (repository *Repository) Prepare(ctx context.Context, reference activity.Reference) error {
	if !repository.renderer.Enabled() {
		return nil
	}

	current, err := activities.NewRepository(repository.client).ReplacementSource(ctx, reference.UserID, reference.ID)
	if errors.Is(err, activity.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	if current.Expected != reference {
		return nil
	}

	route, err := activities.NewRepository(repository.client).RouteParts(ctx, reference.RecordingID)
	if err != nil {
		return err
	}
	// Bike's current worker accepts one continuous line. Never join disconnected parts.
	if len(route.Parts) != 1 {
		return nil
	}

	images := make(map[string][]byte, 2)

	for _, theme := range []string{"light", "dark"} {
		data, err := repository.renderer.Render(ctx, route.Parts[0].Points, theme)
		if err != nil {
			return err
		}

		images[theme] = data
	}

	return repository.publish(ctx, reference, images)
}

func (repository *Repository) publish(ctx context.Context, reference activity.Reference,
	images map[string][]byte,
) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	for _, theme := range []string{"light", "dark"} {
		if _, err := tx.ExecContext(ctx, `INSERT INTO activity_map_images(activity_id,recording_id,theme,png)
  SELECT id,recording_id,$5,$6 FROM activities WHERE id=$1 AND user_pid=$2 AND recording_id=$3
  AND recording_sha256=$4 AND deleted_at IS NULL FOR SHARE
  ON CONFLICT(activity_id,theme) DO UPDATE SET recording_id=EXCLUDED.recording_id,png=EXCLUDED.png`,
			reference.ID, reference.UserID, reference.RecordingID, reference.SHA256, theme, images[theme]); err != nil {
			return errors.Join(err, tx.Rollback())
		}
	}

	return tx.Commit()
}

func (repository *Repository) Image(ctx context.Context, owner, id uuid.UUID,
	theme string,
) (result []byte, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT m.png FROM activity_map_images m
 JOIN activities a ON a.id=m.activity_id AND a.recording_id=m.recording_id
 WHERE a.id=$1 AND a.user_pid=$2 AND a.deleted_at IS NULL AND m.theme=$3`, id, owner, theme)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return nil, errors.Join(activity.ErrNotFound, rows.Err())
	}

	if err := rows.Scan(&result); err != nil {
		return nil, err
	}

	return result, rows.Err()
}
