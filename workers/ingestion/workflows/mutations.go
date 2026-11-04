package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const (
	UpdateActivityWorkflow = "activity.update"
	DeleteActivityWorkflow = "activity.delete"
	ApplyActivityEdit      = "activity.apply-edit"
	ApplyActivityDeletion  = "activity.apply-deletion"
	ActivityNotFoundError  = "ActivityNotFound"
)

// UpdateActivity owns the mutation before any output is invalidated.
func UpdateActivity(ctx workflow.Context, owner uuid.UUID, request models.UpdateActivityRequest) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: time.Minute})

	var replacement activity.Replacement
	if err := workflow.ExecuteActivity(ctx, ApplyActivityEdit, owner, request).Get(ctx, &replacement); err != nil {
		return err
	}

	return startAnalysis(ctx, RebuildAnalysisWorkflow, replacement.Source, replacement.Expected)
}

func DeleteActivity(ctx workflow.Context, owner, id uuid.UUID) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: time.Minute})
	if err := workflow.ExecuteActivity(ctx, ApplyActivityDeletion, owner, id).Get(ctx, nil); err != nil {
		return err
	}

	return StartImportFinalization(ctx, owner)
}
