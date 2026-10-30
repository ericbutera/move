package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/models"
)

const (
	readyStatus                = "ready"
	databaseUnavailableMessage = "database unavailable"
)

func (handler *systemHandler) ready(ctx context.Context, _ *models.EmptyRequest) (*models.StatusResponse, error) {
	if handler.readiness == nil || handler.readiness(ctx) != nil {
		return nil, huma.NewError(http.StatusServiceUnavailable, databaseUnavailableMessage)
	}

	return &models.StatusResponse{Body: models.Status{Status: readyStatus}}, nil
}
