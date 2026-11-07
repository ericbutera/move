// Package workflowclient starts named Temporal domain workflows directly.
package workflowclient

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	fitnessflows "github.com/ericbutera/move/workers/fitness/workflows"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

type Activities struct {
	connection client.Client
	indexed    bool
}

func (starter *Activities) WithWorkflowMetadata(indexed bool) *Activities {
	starter.indexed = indexed

	return starter
}

func New(connection client.Client) *Activities { return &Activities{connection: connection} }

func (starter *Activities) start(ctx context.Context, id, name string, args ...any) error {
	return starter.execute(ctx, startOptions(id), name, args...)
}

func startOptions(id string) client.StartWorkflowOptions {
	return client.StartWorkflowOptions{
		ID: id, TaskQueue: workflows.TaskQueue, WorkflowIDReusePolicy: enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
		WorkflowIDConflictPolicy: enums.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING,
	}
}

func (starter *Activities) execute(ctx context.Context, options client.StartWorkflowOptions, name string, args ...any) error {
	_, err := starter.connection.ExecuteWorkflow(ctx, options, name, args...)

	if _, running := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); running {
		return nil
	}

	return err
}

func (starter *Activities) Reprocess(ctx context.Context, replacement activity.Replacement) error {
	replacement.RecordingID = uuid.New()

	return starter.start(ctx, "reprocess:"+replacement.Expected.ID.String(), workflows.ReprocessWorkflow, replacement)
}

func (starter *Activities) Rebuild(ctx context.Context, replacement activity.Replacement) error {
	return starter.start(ctx, "enrich:"+replacement.Expected.ID.String(), workflows.RebuildAnalysisWorkflow,
		replacement.Source, replacement.Expected)
}

func (starter *Activities) RebuildFitness(ctx context.Context, owner uuid.UUID) error {
	return starter.start(ctx, "fitness-rebuild:"+owner.String(), fitnessflows.RebuildWorkflow, owner, uuid.Nil)
}

func (starter *Activities) RebuildMaps(ctx context.Context, owner uuid.UUID) error {
	return starter.start(ctx, "maps-rebuild:"+owner.String(), workflows.RebuildMapsWorkflow, owner, uuid.Nil, 0)
}

// RebuildAchievements explicitly repairs saved earned history for one owner.
func (starter *Activities) RebuildAchievements(ctx context.Context, owner uuid.UUID) error {
	if owner == uuid.Nil {
		return activity.ErrInvalidReference
	}

	return starter.start(ctx, "achievements-rebuild:"+owner.String(), workflows.RebuildUserAchievementsWorkflow, owner, uuid.Nil)
}
