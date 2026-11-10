package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

// SegmentOutputs persists matching and pages the selected history for new definitions.
type SegmentOutputs interface {
	Replace(context.Context, segment.Reference, segment.Definition) error
	SetProcessing(context.Context, segment.Reference, segment.ProcessingStatus) (bool, error)
	Delete(context.Context, segment.Reference) error
	MatchActivity(context.Context, activity.Reference) error
	MatchDefinition(context.Context, activity.Reference, uuid.UUID) error
	MatchRegenerationPage(context.Context, segment.RegenerationPage) ([]activity.Reference, error)
	RegenerationRiders(context.Context, []uuid.UUID, uuid.UUID) ([]uuid.UUID, error)
	EnsureDefinition(context.Context, activity.Reference, uuid.UUID) error
	DefinitionIDs(context.Context, uuid.UUID, uuid.UUID) ([]uuid.UUID, error)
	GlobalDefinitionIDs(context.Context, uuid.UUID) ([]uuid.UUID, error)
	ActivityPage(context.Context, uuid.UUID, uuid.UUID) ([]activity.Reference, error)
	GlobalActivityPage(context.Context, uuid.UUID) ([]activity.Reference, error)
	MatchingActivityPage(context.Context, uuid.UUID, uuid.UUID) ([]activity.Reference, error)
}

func (steps *Activities) CreateActivityViews(ctx context.Context, source activity.Import, id string) error {
	return contentError(steps.Recordings.SaveViews(ctx, source, id))
}

func (steps *Activities) MatchActivitySegments(ctx context.Context, reference activity.Reference) error {
	return contentError(steps.Segments.MatchActivity(ctx, reference))
}

func (steps *Activities) MatchSegment(ctx context.Context, reference activity.Reference, id uuid.UUID) error {
	return contentError(steps.Segments.EnsureDefinition(ctx, reference, id))
}

func (steps *Activities) ListSegmentDefinitions(ctx context.Context, owner, after uuid.UUID) ([]uuid.UUID, error) {
	return steps.Segments.DefinitionIDs(ctx, owner, after)
}

func (steps *Activities) ListSegmentActivities(ctx context.Context, owner, after uuid.UUID,
) ([]activity.Reference, error) {
	return steps.Segments.ActivityPage(ctx, owner, after)
}

func (steps *Activities) RematchSegment(ctx context.Context, reference activity.Reference, id uuid.UUID) error {
	return contentError(steps.Segments.MatchDefinition(ctx, reference, id))
}

// ListGlobalSegmentActivities is intentionally separate from owner-only maintenance.
func (steps *Activities) ListGlobalSegmentActivities(ctx context.Context, after, id uuid.UUID) ([]activity.Reference, error) {
	// A missing target in a previously scheduled activity retains its original global page.
	if id == uuid.Nil {
		return steps.Segments.GlobalActivityPage(ctx, after)
	}

	return steps.Segments.MatchingActivityPage(ctx, id, after)
}

func (steps *Activities) ListGlobalSegmentDefinitions(ctx context.Context, after uuid.UUID) ([]uuid.UUID, error) {
	return steps.Segments.GlobalDefinitionIDs(ctx, after)
}
