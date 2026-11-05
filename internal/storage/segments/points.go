package segments

import (
	"context"
	"database/sql"
	"errors"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/ericbutera/move/internal/storage/segmentstate"
	"github.com/google/uuid"
)

func definitionID(owner uuid.UUID, hash string) uuid.UUID {
	return uuid.NewSHA1(owner, []byte("segment:"+hash))
}

func createDefinition(ctx context.Context, client *ent.Client, owner uuid.UUID, value segment.Definition) error {
	if err := segmentstate.LockDefinitionChanges(ctx, client, owner); err != nil {
		return err
	}

	id := definitionID(owner, value.SHA256)

	err := client.Segment.Create().SetID(id).
		SetUserPid(owner).SetSha256(value.SHA256).SetSourceURI(value.SourceURI).
		SetOriginalFilename(value.OriginalFilename).SetFormat(value.Format).SetTitle(value.Title).
		SetMode(value.Mode).SetDistanceMeters(value.DistanceMeters).
		OnConflict(entsql.ConflictColumns(row.FieldUserPid, row.FieldSha256)).DoNothing().Exec(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	if err := writePoints(ctx, client, id, value.Points); err != nil {
		return err
	}

	if err := writeBuilderSource(ctx, client, id, value.Builder); err != nil {
		return err
	}
	return segmentstate.InvalidateOwner(ctx, client, owner)
}

// Bounded inserts follow the recording observation writer's existing batch pattern.
func writePoints(ctx context.Context, client *ent.Client, id uuid.UUID, points []segment.Point) error {
	const batchSize = 1000

	for offset := 0; offset < len(points); offset += batchSize {
		insert := entsql.Dialect(dialect.Postgres).Insert("segment_points").
			Columns("segment_id", "point_no", "latitude", "longitude", "elevation_m", "distance_meters").
			OnConflict(entsql.ConflictColumns("segment_id", "point_no"), entsql.DoNothing())

		for index := offset; index < min(offset+batchSize, len(points)); index++ {
			point := points[index]
			insert.Values(id, index, point.Latitude, point.Longitude, point.Elevation, point.DistanceMeters)
		}

		query, arguments := insert.Query()
		if _, err := client.ExecContext(ctx, query, arguments...); err != nil {
			return err
		}
	}

	return nil
}
