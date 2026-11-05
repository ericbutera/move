package recordings

import (
	"context"
	"errors"
	"math"
	"slices"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/spatial"
	"github.com/google/uuid"
)

type Bounds struct{ West, South, East, North float64 }

type Part struct {
	ActivityID  uuid.UUID
	RecordingID uuid.UUID
	PartNo      int
	FirstSample int
	LastSample  int
}

// WithinBounds uses the spatial index and only the owner's current, non-indoor/non-virtual recordings.
func (repository *Repository) WithinBounds(ctx context.Context, owner uuid.UUID, area Bounds,
) (result []Part, resultErr error) {
	if area.West < -180 || area.East > 180 || area.South < -90 || area.North > 90 ||
		area.West > area.East || area.South > area.North {
		return nil, activity.ErrInvalidRecording
	}

	if slices.ContainsFunc([]float64{area.West, area.South, area.East, area.North}, math.IsNaN) {
		return nil, activity.ErrInvalidRecording
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT a.id, p.recording_id, p.part_no,
 p.first_sample, p.last_sample FROM route_parts p
 JOIN activities a ON a.recording_id = p.recording_id
 JOIN recordings r ON r.id = p.recording_id
 WHERE a.user_pid = $1 AND a.deleted_at IS NULL AND r.indoor IS NOT TRUE AND r.virtual IS NOT TRUE
 AND ST_Intersects(p.route, ST_MakeEnvelope($2, $3, $4, $5, $6))
 ORDER BY a.id, p.part_no LIMIT 1000`, owner, area.West, area.South, area.East, area.North, spatial.SRIDWGS84)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []Part{}

	for rows.Next() {
		part := Part{}

		if err := rows.Scan(&part.ActivityID, &part.RecordingID, &part.PartNo,
			&part.FirstSample, &part.LastSample); err != nil {
			return nil, err
		}

		result = append(result, part)
	}

	return result, rows.Err()
}

// Samples reads an owner-checked, ordered window without loading the remaining recording.
func (repository *Repository) Samples(ctx context.Context, source activity.Import,
	reference activity.Reference, first, count int,
) ([]activity.Sample, error) {
	if first < 0 || count < 1 || count > 10000 {
		return nil, activity.ErrInvalidRecording
	}

	_, verified, err := repository.Summary(ctx, source, reference.RecordingID.String())
	if err != nil {
		return nil, err
	}

	if verified != reference {
		return nil, activity.ErrInvalidReference
	}

	return sampleWindow(ctx, repository.client, reference.RecordingID, first, count)
}
