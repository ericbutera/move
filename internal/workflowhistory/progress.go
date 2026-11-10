package workflowhistory

import (
	"context"
	"errors"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
)

func (repository *Repository) progress(ctx context.Context, description *workflowservice.DescribeWorkflowExecutionResponse) (models.WorkflowProgress, bool, error) {
	info := description.GetWorkflowExecutionInfo()
	if info.GetStatus() == enums.WORKFLOW_EXECUTION_STATUS_CONTINUED_AS_NEW {
		return models.WorkflowProgress{}, false, nil
	}

	run := *reference(info.GetExecution())
	name := info.GetType().GetName()
	running := info.GetStatus() == enums.WORKFLOW_EXECUTION_STATUS_RUNNING

	if name == workflows.ReprocessUserWorkflow {
		var summary activity.UserReprocessSummary

		available, err := repository.readProgress(ctx, run, progressRead{
			Running: running,
			Query:   workflows.UserReprocessProgressQuery, Failure: "UserReprocessFailed", Destination: &summary,
		})

		return models.WorkflowProgress{
			Processed: summary.Result.Processed, Failed: summary.Result.Failed,
			Skipped: summary.Result.Skipped, Phase: summary.Result.Phase,
		}, available, err
	}

	if name == workflows.SegmentRegenerationWorkflow || name == "segments.regenerate" {
		var summary segment.Regeneration

		available, err := repository.readProgress(ctx, run, progressRead{
			Running: running, Query: workflows.SegmentRegenerationProgressQuery, Failure: workflows.SegmentRegenerationFailed, Destination: &summary,
		})

		return models.WorkflowProgress{Processed: summary.Processed, Failed: summary.Failed, Phase: summary.Phase}, available, err
	}

	if strings.HasPrefix(name, workflows.BulkUploadWorkflow) {
		return repository.archiveProgress(ctx, description)
	}

	return models.WorkflowProgress{}, false, nil
}

func (repository *Repository) archiveProgress(ctx context.Context, description *workflowservice.DescribeWorkflowExecutionResponse) (models.WorkflowProgress, bool, error) {
	info := description.GetWorkflowExecutionInfo()
	run := *reference(info.GetExecution())

	running := info.GetStatus() == enums.WORKFLOW_EXECUTION_STATUS_RUNNING
	if running && info.GetType().GetName() == workflows.BulkUploadWorkflow {
		found := false

		for _, child := range description.GetPendingChildren() {
			if strings.HasPrefix(child.GetWorkflowTypeName(), workflows.BulkUploadWorkflow+".") {
				// Pending children retain their first run ID across continuations. Query the active chain.
				run = models.WorkflowReference{WorkflowID: child.GetWorkflowId()}
				found = true

				break
			}
		}

		if !found {
			return models.WorkflowProgress{}, false, nil
		}
	}

	var summary activity.ArchiveResult

	available, err := repository.readProgress(ctx, run, progressRead{
		Running: running,
		Query:   workflows.ArchiveProgressQuery, Failure: "ArchiveFailed", Destination: &summary,
	})

	return models.WorkflowProgress{Processed: summary.Processed, Failed: summary.Failed, Skipped: summary.Skipped}, available, err
}

type progressRead struct {
	Running     bool
	Query       string
	Failure     string
	Destination any
}

func (repository *Repository) readProgress(ctx context.Context, run models.WorkflowReference, read progressRead) (bool, error) {
	if read.Running {
		value, err := repository.connection.QueryWorkflow(ctx, run.WorkflowID, run.RunID, read.Query)
		if _, starting := errors.AsType[*serviceerror.QueryFailed](err); starting {
			return false, nil
		}

		if err != nil {
			return false, readError(err)
		}

		return true, value.Get(read.Destination)
	}

	err := repository.connection.GetWorkflow(ctx, run.WorkflowID, run.RunID).GetWithOptions(ctx, read.Destination, client.WorkflowRunGetOptions{DisableFollowingRuns: true})
	if err == nil {
		return true, nil
	}

	if failure, ok := errors.AsType[*temporal.ApplicationError](err); ok && failure.Type() == read.Failure {
		return true, failure.Details(read.Destination)
	}

	if _, failed := errors.AsType[*temporal.WorkflowExecutionError](err); failed {
		return false, nil
	}

	return false, readError(err)
}
