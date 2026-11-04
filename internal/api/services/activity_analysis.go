package services

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/google/uuid"
)

// Analysis authorizes the selected recording before reading saved detail views.
func (service *Activities) Analysis(ctx context.Context, owner uuid.UUID, request models.AnalysisRequest,
) (models.ActivityAnalysis, error) {
	recordingID, err := service.repository.SelectedRecording(ctx, owner, request.ID)
	if err != nil {
		return models.ActivityAnalysis{}, err
	}

	if request.RecordingID != "" && request.RecordingID != recordingID.String() {
		return models.ActivityAnalysis{}, pagination.ErrInvalidCursor
	}

	return service.repository.Analysis(ctx, owner, request, recordingID)
}

func (service *Activities) ClimbRoute(ctx context.Context, owner uuid.UUID, request models.ClimbRouteRequest,
) (activity.Route, error) {
	return service.repository.ClimbRoute(ctx, owner, request)
}
