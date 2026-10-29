package strava_test

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

func TestCaptureSubmissionKeepsDistinctActivityIdentity(t *testing.T) {
	factory := fixtures.New(fixtures.DefaultSeed)
	input := factory.StravaCapture()
	other := input
	other.ActivityID++
	upstream := new(mocks.Client)
	starter := integration.NewWorkflowClient(upstream, integration.DefaultTaskQueue)

	var ids []string

	for _, request := range []integration.CaptureInput{input, other} {
		upstream.On("ExecuteWorkflow", mock.Anything, mock.Anything, integration.CaptureWorkflowName, request).
			Run(func(args mock.Arguments) {
				options, ok := args.Get(1).(client.StartWorkflowOptions)
				require.True(t, ok)

				ids = append(ids, options.ID)
			}).Return(new(mocks.WorkflowRun), nil).Once()
	}

	_, err := starter.StartCapture(t.Context(), input)
	require.NoError(t, err)
	_, err = starter.StartCapture(t.Context(), other)
	require.NoError(t, err)
	require.Len(t, ids, 2)
	assert.NotEqual(t, ids[0], ids[1])
	upstream.AssertExpectations(t)
}

func TestSyncSubmissionUsesConfiguredQueue(t *testing.T) {
	const queue = "test-strava"

	factory := fixtures.New(fixtures.DefaultSeed)
	input := factory.StravaSync()
	upstream := new(mocks.Client)
	starter := integration.NewWorkflowClient(upstream, queue)
	upstream.On("ExecuteWorkflow", mock.Anything, mock.MatchedBy(func(options client.StartWorkflowOptions) bool {
		return options.TaskQueue == queue
	}), integration.SyncWorkflowName, input).Return(new(mocks.WorkflowRun), nil).Once()

	_, err := starter.StartSync(t.Context(), input)
	require.NoError(t, err)
	upstream.AssertExpectations(t)
}
