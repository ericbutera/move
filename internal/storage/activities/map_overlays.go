package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func (repository *Repository) mapSegments(ctx context.Context, id uuid.UUID) ([]models.ActivityMapOverlay, error) {
	return repository.mapOverlays(ctx, id, `SELECT m.segment_id,s.title,m.effort_count,0,ST_AsGeoJSON(m.route,15)
 FROM segment_match_results m JOIN segments s ON s.id=m.segment_id
 WHERE m.recording_id=$1 AND m.route IS NOT NULL ORDER BY lower(s.title),s.id LIMIT $2`)
}

func (repository *Repository) mapClimbs(ctx context.Context, id uuid.UUID) ([]models.ActivityMapOverlay, error) {
	return repository.mapOverlays(ctx, id, `SELECT id,'Climb '||sequence,1,sequence,ST_AsGeoJSON(route,15)
 FROM recording_climbs WHERE recording_id=$1 AND route IS NOT NULL ORDER BY sequence LIMIT $2`)
}

// Each row contains at least one line part; the saved layer budget bounds both rows and vertices.
func (repository *Repository) mapOverlays(ctx context.Context, id uuid.UUID, query string) (
	result []models.ActivityMapOverlay, resultErr error,
) {
	rows, err := repository.client.QueryContext(ctx, query, id, activity.MaxRouteDisplayParts)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []models.ActivityMapOverlay{}

	for rows.Next() {
		var overlay models.ActivityMapOverlay

		var encoded string
		if err := rows.Scan(&overlay.ID, &overlay.Title, &overlay.EffortCount, &overlay.Sequence, &encoded); err != nil {
			return nil, err
		}

		overlay.Parts, err = decodeRouteGeometry(encoded)
		if err != nil {
			return nil, err
		}

		result = append(result, overlay)
	}

	return result, rows.Err()
}
