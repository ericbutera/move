// Package fitness owns fitness calculation activities and workflow registration.
package fitness

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

type Repository interface {
	SaveLoad(context.Context, activity.Reference) error
	Publish(context.Context, uuid.UUID, time.Time) error
	RecordRebuildFailure(context.Context, uuid.UUID, string) error
	OwnerPage(context.Context, uuid.UUID) ([]uuid.UUID, error)
	PendingPage(context.Context, uuid.UUID, uuid.UUID) ([]activity.Reference, error)
}

type Activities struct {
	Repository Repository
	Sources    ActivitySources
}

type ActivitySources interface {
	SelectedPage(context.Context, uuid.UUID, uuid.UUID) ([]activity.Reference, error)
}

func (steps *Activities) CreateActivityLoad(ctx context.Context, reference activity.Reference) error {
	return steps.Repository.SaveLoad(ctx, reference)
}

func (steps *Activities) PublishFitnessDays(ctx context.Context, owner uuid.UUID) error {
	return steps.Repository.Publish(ctx, owner, time.Now().UTC())
}

func (steps *Activities) RecordFitnessRebuildFailure(ctx context.Context, owner uuid.UUID, message string) error {
	return steps.Repository.RecordRebuildFailure(ctx, owner, message)
}

func (steps *Activities) ListFitnessOwners(ctx context.Context, after uuid.UUID) ([]uuid.UUID, error) {
	return steps.Repository.OwnerPage(ctx, after)
}

func (steps *Activities) ListPendingActivityLoads(ctx context.Context, owner, after uuid.UUID,
) ([]activity.Reference, error) {
	return steps.Repository.PendingPage(ctx, owner, after)
}

func (steps *Activities) ListFitnessActivities(ctx context.Context, owner, after uuid.UUID,
) ([]activity.Reference, error) {
	return steps.Sources.SelectedPage(ctx, owner, after)
}
