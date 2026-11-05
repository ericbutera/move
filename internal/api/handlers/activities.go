package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

// ActivityService always receives the authenticated owner, never a caller-supplied owner ID.
type ActivityService interface {
	Map(context.Context, uuid.UUID, uuid.UUID) (models.ActivityMap, error)
	SegmentGroups(context.Context, uuid.UUID, models.ActivitySegmentsRequest) (models.ActivitySegmentGroups, error)
	SegmentRuns(context.Context, uuid.UUID, models.ActivitySegmentRunsRequest) (models.ActivitySegmentRuns, error)
	ClimbRoute(context.Context, uuid.UUID, models.ClimbRouteRequest) (activity.Route, error)
	Analysis(context.Context, uuid.UUID, models.AnalysisRequest) (models.ActivityAnalysis, error)
	List(context.Context, uuid.UUID, models.ListRequest) ([]activity.Saved, error)
	Get(context.Context, uuid.UUID, uuid.UUID) (models.ActivityDetails, error)
	Route(context.Context, uuid.UUID, uuid.UUID) (activity.Route, error)
}

type Activities struct{ service ActivityService }

func NewActivities(service ActivityService) *Activities { return &Activities{service: service} }

func (handler *Activities) List(ctx context.Context,
	user identity.Principal,
	request *models.ListRequest) (*models.ActivityListResponse,
	error,
) {
	prepared, err := request.Prepare()
	if err != nil {
		return nil, problem.From(err)
	}

	rows, err := handler.service.List(ctx, user.ID, prepared)
	if err != nil {
		return nil, problem.From(err)
	}

	page, err := models.NewActivityPage(prepared, rows)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivityListResponse{CacheControl: "no-store", Body: page}, nil
}

func (handler *Activities) Detail(ctx context.Context,
	user identity.Principal,
	request *models.ActivityDetailRequest) (*models.ActivityDetailResponse,
	error,
) {
	saved, err := handler.service.Get(ctx, user.ID, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivityDetailResponse{CacheControl: "no-store", Body: saved}, nil
}

func (handler *Activities) Route(ctx context.Context,
	user identity.Principal,
	request *models.ActivityDetailRequest) (*models.ActivityRouteResponse,
	error,
) {
	route, err := handler.service.Route(ctx, user.ID, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivityRouteResponse{CacheControl: "no-store", Body: route}, nil
}
