package scheduler_test

import (
	"testing"

	"github.com/ericbutera/move/internal/scheduler"
	"github.com/ericbutera/move/workers/fitness/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
	"go.temporal.io/sdk/temporal"
)

func TestDailyScheduleHasOneGlobalParentAndSkipsOverlap(t *testing.T) {
	t.Parallel()

	schedules := &mocks.ScheduleClient{}
	schedules.On("Create", mock.Anything, mock.MatchedBy(func(options client.ScheduleOptions) bool {
		action, ok := options.Action.(*client.ScheduleWorkflowAction)

		return ok && options.ID == scheduler.FitnessScheduleID && options.Spec.TimeZoneName == "UTC" &&
			len(options.Spec.CronExpressions) == 1 && options.Spec.CronExpressions[0] == "5 0 * * *" &&
			options.Overlap == enums.SCHEDULE_OVERLAP_POLICY_SKIP && action.Workflow == workflows.DailyWorkflow &&
			action.TaskQueue == workflows.TaskQueue && len(action.Args) == 2 && action.Args[0] == uuid.Nil && action.Args[1] == 0
	})).Return(nil, nil).Once()
	schedules.On("Create", mock.Anything, mock.Anything).Return(nil, temporal.ErrScheduleAlreadyRunning).Once()
	require.NoError(t, scheduler.EnsureFitness(t.Context(), schedules))
	require.NoError(t, scheduler.EnsureFitness(t.Context(), schedules))
	schedules.AssertExpectations(t)
}
