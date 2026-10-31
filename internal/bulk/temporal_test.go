package bulk_test

import (
	"testing"

	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

func TestProviderSelectionUsesSeparateWorkflowEntrypoints(t *testing.T) {
	for _, example := range []struct {
		provider bulk.Provider
		name     string
	}{
		{bulk.Garmin, bulk.GarminWorkflow}, {bulk.Strava, bulk.StravaWorkflow},
	} {
		t.Run(string(example.provider), func(t *testing.T) {
			connection := mocks.NewClient(t)
			run := mocks.NewWorkflowRun(t)
			run.On("GetRunID").Return("accepted-attempt").Once()

			fixture := fixtures.New(fixtures.DefaultSeed).Bulk(example.provider)
			connection.On("ExecuteWorkflow", mock.Anything, mock.MatchedBy(func(options client.StartWorkflowOptions) bool {
				return options.ID == fixture.Job.Key.WorkflowID() && options.TaskQueue == bulk.TaskQueue && options.WorkflowExecutionErrorWhenAlreadyStarted
			}), example.name, bulk.Run{Key: fixture.Job.Key}).Return(run, nil).Once()
			attempt, _ := bulk.NewTemporalSubmitter(connection).Start(t.Context(), fixture.Job)
			assert.Equal(t, "accepted-attempt", attempt)
		})
	}
}

func TestRetryReportsAnExecutionThatIsStillClosing(t *testing.T) {
	connection := mocks.NewClient(t)
	fixture := fixtures.New(fixtures.DefaultSeed).Bulk(bulk.Strava)

	connection.On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, &serviceerror.WorkflowExecutionAlreadyStarted{Message: "closing"}).Once()
	_, err := bulk.NewTemporalSubmitter(connection).Start(t.Context(), fixture.Job)
	assert.ErrorIs(t, err, bulk.ErrRunning)
}
