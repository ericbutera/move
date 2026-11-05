package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Activities) SegmentGroups(ctx context.Context, user identity.Principal,
	request *models.ActivitySegmentsRequest,
) (*models.ActivitySegmentGroupsResponse, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return nil, problem.From(err)
	}

	result, err := handler.service.SegmentGroups(ctx, user.ID, prepared)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivitySegmentGroupsResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Activities) SegmentRuns(ctx context.Context, user identity.Principal,
	request *models.ActivitySegmentRunsRequest,
) (*models.ActivitySegmentRunsResponse, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return nil, problem.From(err)
	}

	input := *request
	input.ActivitySegmentsRequest = prepared

	result, err := handler.service.SegmentRuns(ctx, user.ID, input)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivitySegmentRunsResponse{CacheControl: "no-store", Body: result}, nil
}
