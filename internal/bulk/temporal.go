package bulk

import (
	"context"
	"errors"

	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

type TemporalSubmitter struct{ client client.Client }

func NewTemporalSubmitter(connection client.Client) *TemporalSubmitter {
	return &TemporalSubmitter{client: connection}
}

func (submitter *TemporalSubmitter) Start(ctx context.Context, job Job) (string, error) {
	name := GarminWorkflow

	switch job.Provider {
	case Garmin:
	case Strava:
		name = StravaWorkflow
	default:
		return "", ErrProvider
	}

	run, err := submitter.client.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: job.WorkflowID(), TaskQueue: TaskQueue,
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, name, Run{Key: job.Key})
	if _, ok := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); ok {
		return "", ErrRunning
	}

	if err != nil {
		return "", err
	}

	return run.GetRunID(), nil
}
