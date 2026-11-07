// Package services coordinates API reads through repositories and shared request models.
package services

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

// ActivityRepository supplies saved rows and owner-scoped recording selection.
type ActivityRepository interface {
	Map(context.Context, uuid.UUID, uuid.UUID) (models.ActivityMap, error)
	SegmentGroups(context.Context, uuid.UUID, models.ActivitySegmentsRequest,
		uuid.UUID) (models.ActivitySegmentGroups, error)
	SegmentRuns(context.Context, uuid.UUID, models.ActivitySegmentRunsRequest,
		uuid.UUID) (models.ActivitySegmentRuns, error)
	ClimbRoute(context.Context, uuid.UUID, models.ClimbRouteRequest) (activity.Route, error)
	Analysis(context.Context, uuid.UUID, models.AnalysisRequest, uuid.UUID) (models.ActivityAnalysis, error)
	FindPage(context.Context, uuid.UUID, models.ActivityListRequest) ([]activity.Saved, error)
	Count(context.Context, uuid.UUID, models.ActivityListRequest) (int, error)
	Detail(context.Context, uuid.UUID, uuid.UUID) (models.ActivityDetails, error)
	SelectedRecording(context.Context, uuid.UUID, uuid.UUID) (uuid.UUID, error)
	RouteParts(context.Context, uuid.UUID) (activity.Route, error)
}

// Activities authorizes access before reading saved activities and their route geometry.
type Activities struct {
	repository ActivityRepository
}

func NewActivities(repository ActivityRepository) *Activities {
	return &Activities{repository: repository}
}

func (service *Activities) List(ctx context.Context, owner uuid.UUID, request models.ActivityListRequest) (models.ActivityPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.ActivityPage{}, err
	}

	total, err := service.repository.Count(ctx, owner, prepared)
	if err != nil {
		return models.ActivityPage{}, err
	}

	rows, err := service.repository.FindPage(ctx, owner, prepared)
	if err != nil {
		return models.ActivityPage{}, err
	}

	return models.NewActivityPage(prepared, rows, total), nil
}

func (service *Activities) Get(ctx context.Context, owner, id uuid.UUID) (models.ActivityDetails, error) {
	return service.repository.Detail(ctx, owner, id)
}

func (service *Activities) Route(ctx context.Context, owner, id uuid.UUID) (activity.Route, error) {
	recordingID, err := service.repository.SelectedRecording(ctx, owner, id)
	if err != nil {
		return activity.Route{}, err
	}

	return service.repository.RouteParts(ctx, recordingID)
}
