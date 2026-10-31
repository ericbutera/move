// Package workflows contains deterministic bulk-import DAGs, never provider or file I/O.
package workflows

import (
	"errors"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/google/uuid"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const itemsPerRun = 128

type providerDAG struct {
	provider  bulk.Provider
	inventory string
	retain    string
	name      string
}

func (dag providerDAG) run(ctx workflow.Context, input bulk.Run) (err error) {
	if input.ID == uuid.Nil || input.OwnerID == uuid.Nil {
		return bulk.ErrNotFound
	}

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 24 * time.Hour, ScheduleToCloseTimeout: 48 * time.Hour, HeartbeatTimeout: time.Minute,
		RetryPolicy: &temporal.RetryPolicy{InitialInterval: time.Second, MaximumInterval: time.Minute},
	})
	// Fast DB operations do not need heartbeats; inventory/extraction use their own options below.
	database := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute, ScheduleToCloseTimeout: time.Hour,
	})

	defer func() {
		if err == nil || workflow.IsContinueAsNewError(err) {
			return
		}

		detached, _ := workflow.NewDisconnectedContext(database)
		reason, message := failureMessage(err)
		final := bulk.Final{Key: input.Key, AttemptID: input.AttemptID, Status: bulk.Failed, Error: message, Reason: reason}
		err = errors.Join(err, workflow.ExecuteActivity(detached, bulk.FinishActivity, final).Get(detached, nil))
	}()

	if input.AttemptID == "" {
		input.AttemptID = workflow.GetInfo(ctx).WorkflowExecution.RunID
	}

	total, err := dag.inventoryTotal(ctx, database, input)
	if err != nil {
		return err
	}

	for processed := 0; processed < itemsPerRun; {
		var page bulk.Page
		if err = workflow.ExecuteActivity(database, bulk.PageActivity, input).Get(database, &page); err != nil {
			return err
		}

		if !dag.accepts(page.Progress, input) || page.Progress.Total != total {
			return bulk.ErrProgress
		}

		if len(page.Items) == 0 {
			if page.Progress.Processed != page.Progress.Total || page.Progress.ExceedsFailureLimit() {
				return bulk.ErrProgress
			}

			final := bulk.Final{Key: input.Key, AttemptID: input.AttemptID, Status: bulk.Completed}

			return workflow.ExecuteActivity(database, bulk.FinishActivity, final).Get(database, nil)
		}

		if err = dag.processPage(ctx, database, input, page); err != nil {
			return err
		}

		processed += len(page.Items)
	}

	input.Resume = true

	return workflow.NewContinueAsNewError(ctx, dag.name, input)
}

func (dag providerDAG) inventoryTotal(ctx, database workflow.Context, input bulk.Run) (int, error) {
	var progress bulk.Progress

	if err := workflow.ExecuteActivity(database, bulk.BeginActivity, input).Get(database, &progress); err != nil {
		return 0, err
	}

	if !dag.accepts(progress, input) {
		return 0, bulk.ErrProgress
	}

	if !progress.Job.Inventoried {
		if err := workflow.ExecuteActivity(ctx, dag.inventory, input).Get(ctx, &progress); err != nil {
			return 0, err
		}
	}

	if !dag.accepts(progress, input) || !progress.Job.Inventoried || progress.Total <= 0 {
		return 0, bulk.ErrProgress
	}

	return progress.Total, nil
}

func (dag providerDAG) processPage(ctx, database workflow.Context, input bulk.Run, page bulk.Page) error {
	var progress bulk.Progress

	for _, item := range page.Items {
		if item.JobID != input.ID || item.OwnerID != input.OwnerID || item.AttemptID != input.AttemptID {
			return bulk.ErrProgress
		}

		outcome, processErr := importItem(ctx, item, dag.retain)
		if processErr != nil {
			return processErr
		}

		if err := workflow.ExecuteActivity(database, bulk.SaveActivity, outcome).Get(database, &progress); err != nil {
			return err
		}

		if !dag.accepts(progress, input) || progress.Total != page.Progress.Total {
			return bulk.ErrProgress
		}

		if progress.ExceedsFailureLimit() {
			return temporal.NewNonRetryableApplicationError(
				"More than 2% of activities are unprocessable", bulk.FailureLimit, nil,
			)
		}
	}

	return nil
}

func importItem(ctx workflow.Context, item bulk.Item, retain string) (bulk.Outcome, error) {
	outcome := bulk.Outcome{Item: item}

	var command activityimport.Command

	err := workflow.ExecuteActivity(ctx, retain, item).Get(ctx, &command)
	if err == nil {
		expected := activityimport.NewInput(item.OwnerID, item.ID, false)
		if command != expected {
			return outcome, bulk.ErrProgress
		}

		child := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
			WorkflowID: command.WorkflowID() + "/bulk", TaskQueue: activityimport.DefaultTaskQueue,
			WorkflowIDReusePolicy: enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
		})

		var result activityimport.Result

		err = workflow.ExecuteChildWorkflow(child, activityimport.WorkflowName, command).Get(child, &result)
		if err == nil {
			if !result.Matches(command) {
				return outcome, bulk.ErrProgress
			}

			outcome.Result = &result

			return outcome, nil
		}
	}

	if failure, ok := errors.AsType[*temporal.ApplicationError](err); ok &&
		(failure.Type() == bulk.InvalidActivity || failure.Type() == activityimport.InvalidSourceErrorType) {
		outcome.Error = "Activity file is missing, unsupported or invalid."

		return outcome, nil
	}

	return outcome, err
}

func failureMessage(err error) (string, string) {
	if failure, ok := errors.AsType[*temporal.ApplicationError](err); ok {
		switch failure.Type() {
		case bulk.InvalidArchive:
			return bulk.InvalidArchive, "The archive is unsupported, mixed, oversized or does not match the selected provider."
		case bulk.FailureLimit:
			return bulk.FailureLimit, "More than 2% of activities are unprocessable; successful imports were retained."
		}
	}

	return "processing_failed", "Processing stopped; retry the retained archive to resume remaining activities."
}

func (dag providerDAG) accepts(progress bulk.Progress, input bulk.Run) bool {
	return progress.Job.Key == input.Key && progress.Job.Provider == dag.provider &&
		progress.Job.AttemptID == input.AttemptID
}
