package strava

import (
	"fmt"

	sdk "github.com/ericbutera/move/sdk/strava"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/workflow"
)

func WebhookWorkflow(ctx workflow.Context, input WebhookInput) (ChangeResult, error) {
	if err := input.Validate(); err != nil {
		return ChangeResult{}, err
	}

	if input.ObjectType != sdk.Activity {
		return ChangeResult{Scope: input.Scope, Status: Ignored}, nil
	}

	operation := UpsertOperation
	if input.Aspect == sdk.Delete {
		operation = DeleteOperation
	}

	request := ChangeInput{Scope: input.Scope, ActivityID: input.ObjectID, Operation: operation}
	childID := fmt.Sprintf("%s/%s/%d", workflow.GetInfo(ctx).WorkflowExecution.ID, operation, input.ObjectID)
	options := workflow.ChildWorkflowOptions{
		WorkflowID:               childID,
		WorkflowExecutionTimeout: runTimeout,
		ParentClosePolicy:        enums.PARENT_CLOSE_POLICY_REQUEST_CANCEL, WaitForCancellation: true,
	}

	var result ChangeResult
	if err := workflow.ExecuteChildWorkflow(workflow.WithChildOptions(ctx, options),
		ChangeWorkflowName, request).Get(ctx, &result); err != nil {
		return ChangeResult{}, err
	}

	if result.ChangeInput != request || result.Status != Deferred {
		return ChangeResult{}, terminal("Activity operation returned a mismatched deferred result", invalidSource)
	}

	return result, nil
}
