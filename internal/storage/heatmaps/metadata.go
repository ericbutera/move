package heatmaps

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/heatmap"
	"github.com/google/uuid"
)

// Metadata counts and locations describe the same completed contribution snapshot.
func (repository *Repository) Metadata(ctx context.Context, owner uuid.UUID,
	request models.HeatmapRequest,
) (models.HeatmapMetadata, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.HeatmapMetadata{}, err
	}

	snapshot := &Repository{client: tx.Client()}

	result, err := snapshot.metadata(ctx, owner, request)
	if err == nil {
		err = snapshot.overview(ctx, owner, request, &result)
	}

	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

// Metadata combines scalar facts for the requested filters, without source or geometry reads.
func (repository *Repository) metadata(ctx context.Context, owner uuid.UUID, request models.HeatmapRequest,
) (result models.HeatmapMetadata, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT count(*) FILTER(WHERE h.route IS NOT NULL),
 count(*) FILTER(WHERE h.route IS NULL),min(h.west),min(h.south),max(h.east),max(h.north)
 FROM heatmap_contributions h WHERE h.user_pid=$1 AND h.eligible`+filters,
		owner, request.Sport, request.From, request.To)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if rows.Next() {
		if err := rows.Scan(&result.Count, &result.Pending, &result.West, &result.South,
			&result.East, &result.North); err != nil {
			return result, err
		}
	}

	return result, rows.Err()
}

func (repository *Repository) overview(ctx context.Context, owner uuid.UUID,
	request models.HeatmapRequest, result *models.HeatmapMetadata,
) (resultErr error) {
	if result.Count > heatmap.MaxOverviewActivities {
		result.OverviewLimited = true

		return nil
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT h.west,h.south,h.east,h.north FROM heatmap_contributions h
 WHERE h.user_pid=$1 AND h.eligible AND h.route IS NOT NULL`+filters+" ORDER BY h.activity_id LIMIT $5",
		owner, request.Sport, request.From, request.To, heatmap.MaxOverviewActivities)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var west, south, east, north *float64
		if err := rows.Scan(&west, &south, &east, &north); err != nil {
			return err
		}

		if west == nil || south == nil || east == nil || north == nil {
			continue
		}

		if location, valid := heatmap.BoundsCenter([4]float64{*west, *south, *east, *north}); valid {
			result.Locations = append(result.Locations, location)
		}
	}

	if len(result.Locations) != result.Count {
		result.Locations = nil
		result.OverviewLimited = true
	}

	return rows.Err()
}
