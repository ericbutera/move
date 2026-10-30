package api

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
)

const healthyStatus = "healthy"

func (*systemHandler) health(_ context.Context, _ *models.EmptyRequest) (*models.StatusResponse, error) {
	return &models.StatusResponse{Body: models.Status{Status: healthyStatus}}, nil
}
