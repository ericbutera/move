package strava

import (
	"fmt"

	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/workflow"
)

func WebhookWorkflow(ctx workflow.Context, input WebhookInput) (ChangeResult, error) {
	if err := input.Validate(); err != nil {
		return ChangeResult{}, err
	}

	switch input.Gateway.Operation {
	case UpsertOperation, DeleteOperation:
		return deferActivityChange(ctx, ChangeInput{
			Scope: input.Scope, ActivityID: input.ObjectID, Operation: input.Gateway.Operation,
		})
	case DisconnectOperation:
		return deferDisconnect(ctx, input)
	default:
		return ChangeResult{}, terminal("Unsupported gateway operation", invalidInput)
	}
}

func deferActivityChange(ctx workflow.Context, request ChangeInput) (ChangeResult, error) {
	childID := fmt.Sprintf("%s/%s/%d", workflow.GetInfo(ctx).WorkflowExecution.ID, request.Operation, request.ActivityID)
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
