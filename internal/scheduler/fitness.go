// Package scheduler owns recurring Temporal schedules independently of API services.
package scheduler

import (
	"context"
	"errors"

	"github.com/ericbutera/move/workers/fitness/workflows"
	"github.com/google/uuid"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
)

const FitnessScheduleID = "fitness-daily"

// EnsureFitness creates the single daily parent schedule at worker startup.
func EnsureFitness(ctx context.Context, schedules client.ScheduleClient) error {
	_, err := schedules.Create(ctx, client.ScheduleOptions{
		ID:   FitnessScheduleID,
		Spec: client.ScheduleSpec{CronExpressions: []string{"5 0 * * *"}, TimeZoneName: "UTC"},
		Action: &client.ScheduleWorkflowAction{
			ID: "fitness-daily-update", Workflow: workflows.DailyWorkflow,
			Args: []any{uuid.Nil, 0}, TaskQueue: workflows.TaskQueue,
		}, Overlap: enums.SCHEDULE_OVERLAP_POLICY_SKIP,
	})
	if errors.Is(err, temporal.ErrScheduleAlreadyRunning) {
		return nil
	}

	return err
}
