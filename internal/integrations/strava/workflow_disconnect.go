package strava

import (
	"fmt"

	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/workflow"
)

func deferDisconnect(ctx workflow.Context, input WebhookInput) (ChangeResult, error) {
	request := DisconnectInput{Scope: input.Scope, AthleteID: input.AthleteID}
	childID := fmt.Sprintf("%s/disconnect/%d", workflow.GetInfo(ctx).WorkflowExecution.ID, input.AthleteID)
	options := workflow.ChildWorkflowOptions{
		WorkflowID:               childID,
		WorkflowExecutionTimeout: runTimeout,
		ParentClosePolicy:        enums.PARENT_CLOSE_POLICY_REQUEST_CANCEL, WaitForCancellation: true,
	}

	var result DisconnectResult
	if err := workflow.ExecuteChildWorkflow(workflow.WithChildOptions(ctx, options),
		DisconnectWorkflowName, request).Get(ctx, &result); err != nil {
		return ChangeResult{}, err
	}

	if result.DisconnectInput != request || result.Status != Deferred {
		return ChangeResult{}, terminal("Disconnect returned a mismatched deferred result", invalidSource)
	}

	return ChangeResult{Scope: input.Scope, Operation: DisconnectOperation, Status: Deferred}, nil
}
