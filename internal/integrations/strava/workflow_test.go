package strava_test

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	sdk "github.com/ericbutera/move/sdk/strava"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

func workflowEnvironment(tb testing.TB) *testsuite.TestWorkflowEnvironment {
	tb.Helper()

	suite := &testsuite.WorkflowTestSuite{}
	env := suite.NewTestWorkflowEnvironment()
	env.SetStartTime(fixtures.StravaTime())
	integration.Register(env)
	tb.Cleanup(func() { env.AssertExpectations(tb) })

	return env
}

func workflowChangeResult(tb testing.TB, env *testsuite.TestWorkflowEnvironment) integration.ChangeResult {
	tb.Helper()
	require.NoError(tb, env.GetWorkflowError())

	var result integration.ChangeResult
	require.NoError(tb, env.GetWorkflowResult(&result))

	return result
}

func TestCaptureDefersBeforeSourceIO(t *testing.T) {
	env := workflowEnvironment(t)
	input := fixtures.New(fixtures.DefaultSeed).StravaCapture()
	env.ExecuteWorkflow(integration.CaptureWorkflowName, input)
	result := workflowChangeResult(t, env)
	assert.Equal(t, integration.ChangeResult{
		Scope: input.Scope, ActivityID: input.ActivityID, Operation: integration.UpsertOperation,
		Status: integration.Deferred,
	}, result)
}

func TestSyncDefersBeforeListing(t *testing.T) {
	env := workflowEnvironment(t)
	input := fixtures.New(fixtures.DefaultSeed).StravaSync()
	env.ExecuteWorkflow(integration.SyncWorkflowName, input)
	require.NoError(t, env.GetWorkflowError())

	var result integration.SyncResult
	require.NoError(t, env.GetWorkflowResult(&result))
	assert.Equal(t, integration.SyncResult{Status: integration.Deferred}, result)
}

func TestChangeDefersAllOperations(t *testing.T) {
	for _, operation := range fixtures.StravaOperations() {
		t.Run(string(operation), func(t *testing.T) {
			env := workflowEnvironment(t)
			input := fixtures.New(fixtures.DefaultSeed).StravaChange(operation)
			env.ExecuteWorkflow(integration.ChangeWorkflowName, input)
			assert.Equal(t, integration.ChangeResult{ChangeInput: input, Status: integration.Deferred}, workflowChangeResult(t, env))
		})
	}
}

func TestWebhookRoutesActivityEvents(t *testing.T) {
	for _, example := range fixtures.StravaWebhookRoutes() {
		t.Run(string(example.Aspect), func(t *testing.T) {
			env := workflowEnvironment(t)
			input := fixtures.New(fixtures.DefaultSeed).StravaWebhook(example.Aspect)
			expected := integration.ChangeInput{Scope: input.Scope, ActivityID: input.ObjectID, Operation: example.Operation}
			env.OnWorkflow(integration.ChangeWorkflowName, mock.Anything, expected).
				Return(integration.ChangeResult{ChangeInput: expected, Status: integration.Deferred}, nil).Once()
			env.ExecuteWorkflow(integration.WebhookWorkflowName, input)
			assert.Equal(t, integration.ChangeResult{ChangeInput: expected, Status: integration.Deferred}, workflowChangeResult(t, env))
		})
	}
}

func TestWebhookIgnoresAthleteEvents(t *testing.T) {
	env := workflowEnvironment(t)
	input := fixtures.New(fixtures.DefaultSeed).StravaWebhook(sdk.Update)
	input.ObjectType = sdk.Athlete
	env.ExecuteWorkflow(integration.WebhookWorkflowName, input)
	assert.Equal(t, integration.ChangeResult{
		Scope: input.Scope, Status: integration.Ignored,
	}, workflowChangeResult(t, env))
}

func TestWebhookRejectsMismatchedChildScope(t *testing.T) {
	env := workflowEnvironment(t)
	factory := fixtures.New(fixtures.DefaultSeed)
	input := factory.StravaWebhook(sdk.Create)
	request := integration.ChangeInput{Scope: input.Scope, ActivityID: input.ObjectID, Operation: integration.UpsertOperation}
	wrong := integration.ChangeResult{ChangeInput: request, Status: integration.Deferred}
	wrong.OwnerID = factory.StravaScope().OwnerID
	env.OnWorkflow(integration.ChangeWorkflowName, mock.Anything, request).Return(wrong, nil).Once()
	env.ExecuteWorkflow(integration.WebhookWorkflowName, input)
	require.ErrorContains(t, env.GetWorkflowError(), "mismatched deferred result")
}

func TestWebhookPropagatesChildFailure(t *testing.T) {
	env := workflowEnvironment(t)
	input := fixtures.New(fixtures.DefaultSeed).StravaWebhook(sdk.Delete)
	failure := temporal.NewNonRetryableApplicationError("synthetic operation failed", "SyntheticOperationFailure", nil)
	env.OnWorkflow(integration.ChangeWorkflowName, mock.Anything, mock.Anything).
		Return(integration.ChangeResult{}, failure).Once()
	env.ExecuteWorkflow(integration.WebhookWorkflowName, input)
	require.ErrorContains(t, env.GetWorkflowError(), "synthetic operation failed")
}
