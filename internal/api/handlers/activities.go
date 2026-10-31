// Package handlers contains the browser API HTTP endpoints.
package handlers

import (
	"context"
	"net/http"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type ActivityService interface {
	List(context.Context, uuid.UUID, activities.ActivityQuery) (pagination.CursorPage[activities.Activity], error)
}

type Activities struct{ service ActivityService }

func NewActivities(service ActivityService) *Activities { return &Activities{service: service} }

func (handler *Activities) List(
	ctx context.Context, owner identity.Principal, input *models.ActivitiesRequest,
) (*models.ActivitiesResponse, error) {
	if handler.service == nil {
		return nil, problem.From(echo.NewHTTPError(http.StatusServiceUnavailable, "activities are unavailable"))
	}

	page, err := handler.service.List(ctx, owner.ID, input.Query())
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivitiesResponse{CacheControl: "no-store", Body: pagination.MapCursor(page, models.NewActivity)}, nil
}
