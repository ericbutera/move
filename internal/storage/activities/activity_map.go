package activities

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

// Map reads the base route and both completed overlay layers from one snapshot.
func (repository *Repository) Map(ctx context.Context, owner, id uuid.UUID) (models.ActivityMap, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.ActivityMap{}, err
	}

	result, err := (&Repository{client: tx.Client()}).readMap(ctx, owner, id)
	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) readMap(ctx context.Context, owner, id uuid.UUID) (models.ActivityMap, error) {
	result, err := repository.mapSelection(ctx, owner, id)
	if err != nil {
		return result, err
	}

	result.Route, err = repository.RouteParts(ctx, result.RecordingID)
	if err != nil {
		return result, err
	}

	if result.Segments.Status == "ready" {
		result.Segments.Overlays, err = repository.mapSegments(ctx, result.RecordingID)
		if err != nil {
			return result, err
		}
	}

	if result.Climbs.Status == "ready" {
		result.Climbs.Overlays, err = repository.mapClimbs(ctx, result.RecordingID)
	}

	return result, err
}
