package segments

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent/segmentsummary"
	"github.com/google/uuid"
)

// Read one bounded batch of published summaries; never derive history on GET.
func (repository *Repository) statistics(ctx context.Context, owner uuid.UUID,
	segments []segment.SavedSegment,
) error {
	if len(segments) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, len(segments))
	indexes := make(map[uuid.UUID]int, len(segments))

	for index, saved := range segments {
		ids[index] = saved.ID
		indexes[saved.ID] = index
	}

	rows, err := repository.client.SegmentSummary.Query().Where(segmentsummary.UserPidEQ(owner), segmentsummary.SegmentIDIn(ids...)).All(ctx)
	if err != nil {
		return err
	}

	for _, row := range rows {
		segments[indexes[row.SegmentID]].Statistics = &segment.Statistics{
			EffortCount: row.EffortCount, TimedEffortCount: row.TimedEffortCount,
			BestSeconds: row.BestSeconds, CalculatedAt: row.CalculatedAt.UTC(),
		}
	}

	return nil
}
