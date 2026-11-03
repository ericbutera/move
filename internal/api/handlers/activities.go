package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

// ActivityReader always receives the authenticated owner, never a caller-supplied owner ID.
type ActivityReader interface {
	List(context.Context, uuid.UUID, activity.PageRequest) (activity.Page, error)
	Get(context.Context, uuid.UUID, uuid.UUID) (activity.Saved, error)
	Route(context.Context, uuid.UUID, uuid.UUID) (activity.Route, error)
}

type Activities struct{ reader ActivityReader }

func NewActivities(reader ActivityReader) *Activities { return &Activities{reader: reader} }

func (handler *Activities) List(ctx context.Context,
	user identity.Principal,
	request *models.ActivityListRequest) (*models.ActivityListResponse,
	error,
) {
	page,
		err := handler.reader.List(ctx,
		user.ID,
		activity.PageRequest{
			Cursor: request.Cursor,
			Limit:  request.Limit,
			Sport:  activity.Sport(request.Sport),
		})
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
	saved, err := handler.reader.Get(ctx, user.ID, request.ID)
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
	route, err := handler.reader.Route(ctx, user.ID, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivityRouteResponse{CacheControl: "no-store", Body: route}, nil
}
