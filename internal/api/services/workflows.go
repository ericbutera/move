package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/workflowhistory"
	"github.com/google/uuid"
)

type WorkflowRepository interface {
	List(context.Context, models.WorkflowListRequest) (models.WorkflowPage, error)
	Details(context.Context, models.WorkflowRunRequest) (models.WorkflowDetails, error)
	History(context.Context, models.WorkflowHistoryRequest) (models.WorkflowHistoryPage, error)
}

type WorkflowUsers interface {
	WorkflowUserNames(context.Context, []uuid.UUID) (map[uuid.UUID]string, error)
}

type WorkflowRuns struct {
	repository WorkflowRepository
	users      WorkflowUsers
	indexed    bool
}

func NewWorkflowRuns(repository WorkflowRepository, users WorkflowUsers, indexed bool) *WorkflowRuns {
	return &WorkflowRuns{repository: repository, users: users, indexed: indexed}
}

func (service *WorkflowRuns) List(ctx context.Context, request models.WorkflowListRequest) (models.WorkflowPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.WorkflowPage{}, err
	}

	request.PageRequest = prepared
	if err := workflowhistory.Validate(request, service.indexed); err != nil {
		return models.WorkflowPage{}, err
	}

	result, err := service.repository.List(ctx, request)
	if err != nil {
		return result, err
	}

	result.Executions, err = service.userNames(ctx, result.Executions)

	return result, err
}

func (service *WorkflowRuns) userNames(ctx context.Context, runs []models.WorkflowRun) ([]models.WorkflowRun, error) {
	ids := []uuid.UUID{}

	for _, run := range runs {
		if id, err := uuid.Parse(run.UserID); err == nil {
			ids = append(ids, id)
		}
	}

	if len(ids) == 0 {
		return runs, nil
	}

	names, err := service.users.WorkflowUserNames(ctx, ids)
	if err != nil {
		return nil, err
	}

	for index := range runs {
		id, _ := uuid.Parse(runs[index].UserID)
		runs[index].UserName = names[id]
	}

	return runs, nil
}

func (service *WorkflowRuns) Details(ctx context.Context, request models.WorkflowRunRequest) (models.WorkflowDetails, error) {
	result, err := service.repository.Details(ctx, request)
	if err != nil {
		return result, err
	}

	runs, err := service.userNames(ctx, []models.WorkflowRun{result.WorkflowRun})
	if err != nil {
		return result, err
	}

	result.WorkflowRun = runs[0]

	return result, nil
}

func (service *WorkflowRuns) History(ctx context.Context, request models.WorkflowHistoryRequest) (models.WorkflowHistoryPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.WorkflowHistoryPage{}, err
	}

	request.PageRequest = prepared

	return service.repository.History(ctx, request)
}
