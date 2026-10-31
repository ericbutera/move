package workflows

import (
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

var (
	ErrMismatchedImport = errors.New("import returned mismatched activity result")
	ErrInvalidCommand   = errors.New("invalid activity import identity")
)

const ProcessActivityWorkflowName = activities.WorkflowName

// ProcessActivity extracts and saves metadata for one retained activity, returning its import or duplicate decision.
func ProcessActivity(ctx workflow.Context, command activities.Command) (activities.Result, error) {
	expected := activities.NewCommand(command.OwnerID, command.SourceID, command.AllowDuplicates)
	if command.OwnerID == uuid.Nil || command.SourceID == uuid.Nil || command != expected {
		return activities.Result{}, temporal.NewNonRetryableApplicationError(
			"Invalid activity import identity", "invalid_import", ErrInvalidCommand,
		)
	}

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute, ScheduleToCloseTimeout: 24 * time.Hour,
	})

	var metadata activities.Metadata
	if err := workflow.ExecuteActivity(
		ctx, activities.ExtractMetadataActivity, command,
	).Get(ctx, &metadata); err != nil {
		return activities.Result{}, err
	}

	var result activities.Result

	input := activities.SaveActivityInput{Command: command, Metadata: metadata}
	if err := workflow.ExecuteActivity(ctx, activities.SaveActivityName, input).Get(ctx, &result); err != nil {
		return activities.Result{}, err
	}

	if result.Command != command ||
		(result.Status != activities.Imported && result.Status != activities.RejectedDuplicate) {
		return activities.Result{}, ErrMismatchedImport
	}

	return result, nil
}
