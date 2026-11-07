package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

type WorkflowRunService interface {
	List(context.Context, models.WorkflowListRequest) (models.WorkflowPage, error)
	Details(context.Context, models.WorkflowRunRequest) (models.WorkflowDetails, error)
	History(context.Context, models.WorkflowHistoryRequest) (models.WorkflowHistoryPage, error)
}

type WorkflowRuns struct{ service WorkflowRunService }

func NewWorkflowRuns(service WorkflowRunService) *WorkflowRuns {
	return &WorkflowRuns{service: service}
}

func (handler *WorkflowRuns) List(ctx context.Context, _ identity.Principal, request *models.WorkflowListRequest) (*models.WorkflowListResponse, error) {
	result, err := handler.service.List(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.WorkflowListResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *WorkflowRuns) Details(ctx context.Context, _ identity.Principal, request *models.WorkflowRunRequest) (*models.WorkflowDetailsResponse, error) {
	decoded, err := request.Decode()
	if err != nil {
		return nil, problem.From(err)
	}

	result, err := handler.service.Details(ctx, decoded)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.WorkflowDetailsResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *WorkflowRuns) History(ctx context.Context, _ identity.Principal, request *models.WorkflowHistoryRequest) (*models.WorkflowHistoryResponse, error) {
	decoded, err := request.Decode()
	if err != nil {
		return nil, problem.From(err)
	}

	request.WorkflowRunRequest = decoded

	result, err := handler.service.History(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.WorkflowHistoryResponse{CacheControl: "no-store", Body: result}, nil
}
