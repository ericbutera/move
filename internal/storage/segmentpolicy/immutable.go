// Package segmentpolicy guards permanent definitions at the Ent mutation boundary.
package segmentpolicy

import (
	"context"
	"slices"

	"entgo.io/ent"
	"github.com/ericbutera/move/internal/segment"
)

// ImmutableDefinition permits creation, title changes and operational status only.
func ImmutableDefinition(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, mutation ent.Mutation) (ent.Value, error) {
		if mutation.Op().Is(ent.OpDelete | ent.OpDeleteOne) {
			return nil, segment.ErrImmutable
		}

		if mutation.Op().Is(ent.OpUpdate|ent.OpUpdateOne) && !mutableSegmentFields(mutation) {
			return nil, segment.ErrImmutable
		}

		return next.Mutate(ctx, mutation)
	})
}

func mutableSegmentFields(mutation ent.Mutation) bool {
	for _, name := range slices.Concat(mutation.Fields(), mutation.ClearedFields()) {
		if name != "title" && name != "processing_status" {
			return false
		}
	}

	return true
}
