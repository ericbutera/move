package workflows

import (
	"errors"

	fitnessflows "github.com/ericbutera/move/workers/fitness/workflows"
	"github.com/google/uuid"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/workflow"
)

const FinalizeImportWorkflow = "import.finalize"

// FinalizeImport publishes owner aggregates once after an import's activity facts settle.
// The existing paged workflows keep history bounded without carrying activity or segment arrays.
func FinalizeImport(ctx workflow.Context, owner uuid.UUID) error {
	fitness := workflow.ExecuteChildWorkflow(ctx, fitnessflows.UpdateWorkflow, owner, uuid.Nil)
	segments := workflow.ExecuteChildWorkflow(ctx, RefreshSegmentsWorkflow, owner, uuid.Nil)

	return errors.Join(fitness.Get(ctx, nil), segments.Get(ctx, nil))
}

// StartImportFinalization durably hands off publication after an individual source is saved.
func StartImportFinalization(ctx workflow.Context, owner uuid.UUID) error {
	child := workflow.WithChildOptions(ctx,
		workflow.ChildWorkflowOptions{ParentClosePolicy: enums.PARENT_CLOSE_POLICY_ABANDON})

	return workflow.ExecuteChildWorkflow(child, FinalizeImportWorkflow, owner).GetChildWorkflowExecution().Get(ctx, nil)
}
