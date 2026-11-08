package heatmaps

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/heatmap"
	"github.com/google/uuid"
)

var ErrDenseTile = errors.New("heatmap tile contains too many contributions; zoom in")

func (repository *Repository) Tile(ctx context.Context, owner uuid.UUID,
	request models.HeatmapTileRequest,
) (result []byte, resultErr error) {
	bounds := heatmap.TileBounds(request.Z, request.X, request.Y)

	rows, err := repository.client.QueryContext(ctx, `SELECT ST_AsGeoJSON(ST_Intersection(
 ST_Simplify(h.route,$8),ST_Expand(ST_TileEnvelope($5,$6,$7),$9)))
 FROM heatmap_contributions h WHERE h.user_pid=$1 AND h.eligible`+filters+`
 AND h.route && ST_Expand(ST_TileEnvelope($5,$6,$7),$9)
 ORDER BY h.activity_id LIMIT 5001`, owner, request.Sport, request.From, request.To,
		request.Z, request.X, request.Y, (bounds[2]-bounds[0])/1024,
		heatmap.TileBuffer(request.Z, bounds))
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	raster := heatmap.NewRaster(request.Z)

	count := 0
	for rows.Next() {
		count++
		if count > 5000 {
			return nil, ErrDenseTile
		}

		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}

		lines, err := heatmap.DecodeLines(raw)
		if err != nil {
			return nil, err
		}

		raster.Add(lines, bounds)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return raster.PNG(request.Emphasis, request.Palette)
}
