package ingestion

import (
	"context"
	"errors"
	"sort"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (steps *Activities) RematchSegmentPage(ctx context.Context, page segment.RegenerationPage) ([]activity.Reference, error) {
	references, err := steps.Segments.MatchRegenerationPage(ctx, page)

	return references, contentError(err)
}

// PublishRegenerationMatching groups a global page into the owner-scoped
// readiness producer; a page may contain several riders.
func (steps *Activities) PublishRegenerationMatching(ctx context.Context, references []activity.Reference) error {
	groups := make(map[uuid.UUID][]activity.Reference)
	owners := []uuid.UUID{}

	for _, reference := range references {
		if _, exists := groups[reference.UserID]; !exists {
			owners = append(owners, reference.UserID)
		}

		groups[reference.UserID] = append(groups[reference.UserID], reference)
	}

	sort.Slice(owners, func(i, j int) bool { return owners[i].String() < owners[j].String() })

	var result error
	for _, owner := range owners {
		result = errors.Join(result, steps.Readiness.CreateMatchingSummaries(ctx, groups[owner]))
	}

	return contentError(result)
}

func (steps *Activities) CreateRegenerationViews(ctx context.Context, references []activity.Reference, id uuid.UUID) error {
	var result error
	for _, reference := range references {
		result = errors.Join(result, steps.SegmentViews.CreateEffortViews(ctx, reference, id))
	}

	return contentError(result)
}

func (steps *Activities) ListRegenerationRiders(ctx context.Context, ids []uuid.UUID, after uuid.UUID) ([]uuid.UUID, error) {
	return steps.Segments.RegenerationRiders(ctx, ids, after)
}
