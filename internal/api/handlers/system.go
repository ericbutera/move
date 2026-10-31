package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/models"
)

type System struct {
	readiness          func(context.Context) error
	serviceName        string
	applicationVersion string
}

func NewSystem(readiness func(context.Context) error, serviceName, version string) *System {
	return &System{
		readiness: readiness, serviceName: serviceName,
		applicationVersion: version,
	}
}

const healthyStatus = "healthy"

func (*System) Health(_ context.Context, _ *models.EmptyRequest) (*models.StatusResponse, error) {
	return &models.StatusResponse{Body: models.Status{Status: healthyStatus}}, nil
}

const (
	readyStatus                = "ready"
	databaseUnavailableMessage = "database unavailable"
)

func (handler *System) Ready(ctx context.Context, _ *models.EmptyRequest) (*models.StatusResponse, error) {
	if handler.readiness == nil || handler.readiness(ctx) != nil {
		return nil, huma.NewError(http.StatusServiceUnavailable, databaseUnavailableMessage)
	}

	return &models.StatusResponse{Body: models.Status{Status: readyStatus}}, nil
}

func (handler *System) Version(_ context.Context, _ *models.EmptyRequest) (*models.VersionResponse, error) {
	return &models.VersionResponse{Body: models.Version{
		Service: handler.serviceName, Version: handler.applicationVersion,
	}}, nil
}
