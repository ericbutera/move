package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/google/uuid"
)

func (service *Activities) SegmentGroups(ctx context.Context, owner uuid.UUID,
	request models.ActivitySegmentsRequest,
) (models.ActivitySegmentGroups, error) {
	id, err := service.selectedSegmentRecording(ctx, owner, request)
	if err != nil {
		return models.ActivitySegmentGroups{}, err
	}

	return service.repository.SegmentGroups(ctx, owner, request, id)
}

func (service *Activities) SegmentRuns(ctx context.Context, owner uuid.UUID,
	request models.ActivitySegmentRunsRequest,
) (models.ActivitySegmentRuns, error) {
	id, err := service.selectedSegmentRecording(ctx, owner, request.ActivitySegmentsRequest)
	if err != nil {
		return models.ActivitySegmentRuns{}, err
	}

	return service.repository.SegmentRuns(ctx, owner, request, id)
}

func (service *Activities) selectedSegmentRecording(ctx context.Context, owner uuid.UUID,
	request models.ActivitySegmentsRequest,
) (uuid.UUID, error) {
	id, err := service.repository.SelectedRecording(ctx, owner, request.ID)
	if err != nil {
		return uuid.Nil, err
	}

	if request.RecordingID != "" && request.RecordingID != id.String() {
		return uuid.Nil, pagination.ErrInvalidCursor
	}

	return id, nil
}
