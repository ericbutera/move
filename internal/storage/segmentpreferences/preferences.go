// Package segmentpreferences reads rider-owned display preferences through Ent.
package segmentpreferences

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/segmentpreference"
	"github.com/google/uuid"
)

func Stars(ctx context.Context, client *ent.Client, owner uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	result := make(map[uuid.UUID]bool, len(ids))

	if len(ids) == 0 {
		return result, nil
	}

	rows, err := client.SegmentPreference.Query().Where(segmentpreference.UserPidEQ(owner),
		segmentpreference.SegmentIDIn(ids...)).All(ctx)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		result[row.SegmentID] = row.Starred
	}

	return result, nil
}
