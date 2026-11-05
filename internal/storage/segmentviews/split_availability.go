package segmentviews

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func writeSplitAvailability(ctx context.Context, client *ent.Client, attempts []segment.SplitAttempt) error {
	ids := make([]uuid.UUID, 0, len(attempts))
	totals := make([]float64, 0, len(attempts))
	splitIDs := []uuid.UUID{}
	sections := []int{}
	deltas := []float64{}

	for _, attempt := range attempts {
		ids, totals = append(ids, attempt.ID), append(totals, *attempt.AvailableSeconds)
		for _, split := range attempt.Splits {
			splitIDs = append(splitIDs, attempt.ID)
			sections, deltas = append(sections, split.Section), append(deltas, *split.AvailableSeconds)
		}
	}

	_, err := client.ExecContext(ctx, `UPDATE segment_split_efforts e SET available_seconds=p.available
 FROM unnest($1::uuid[],$2::double precision[]) p(id,available) WHERE e.effort_id=p.id AND e.split_count=$3`,
		ids, totals, attempts[0].Count)
	if err != nil {
		return err
	}

	_, err = client.ExecContext(ctx, `UPDATE segment_effort_splits s SET available_seconds=p.available
 FROM unnest($1::uuid[],$2::integer[],$3::double precision[]) p(id,section,available)
 WHERE s.effort_id=p.id AND s.section_no=p.section AND s.split_count=$4`,
		splitIDs, sections, deltas, attempts[0].Count)

	return err
}
