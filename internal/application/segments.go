package application

import (
	"context"

	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
)

type segmentScheduler struct{ connection client.Client }

func (scheduler segmentScheduler) RebuildSegments(ctx context.Context, owner, id uuid.UUID) error {
	_, err := scheduler.connection.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: "segments:" + owner.String() + ":" + id.String() + ":" + uuid.NewString(), TaskQueue: workflows.TaskQueue,
		WorkflowIDReusePolicy:    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
		WorkflowIDConflictPolicy: enums.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING,
	}, workflows.SegmentRebuildWorkflow, owner, id, uuid.Nil)

	return err
}

func (scheduler segmentScheduler) RefreshActivityAchievements(ctx context.Context, owner uuid.UUID) error {
	_, err := scheduler.connection.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: "activity-achievements:" + owner.String() + ":" + uuid.NewString(), TaskQueue: workflows.TaskQueue,
	}, workflows.RefreshActivityAchievementsWorkflow, owner, uuid.Nil)

	return err
}
