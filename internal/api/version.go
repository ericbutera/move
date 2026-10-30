package api

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
)

func (handler *systemHandler) version(_ context.Context, _ *models.EmptyRequest) (*models.VersionResponse, error) {
	return &models.VersionResponse{Body: models.Version{
		Service: handler.serviceName, Version: handler.applicationVersion,
	}}, nil
}
