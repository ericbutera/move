package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk"
	bulkhelpers "github.com/ericbutera/move/internal/test/helpers/bulk"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func TestProviderDAGsAwaitNativePublicationBeforeCompletion(t *testing.T) {
	for _, provider := range []bulk.Provider{bulk.Garmin, bulk.Strava} {
		t.Run(string(provider), func(t *testing.T) {
			setup := bulkhelpers.NewWorkflow(t, provider)
			setup.Progress.Job.Inventoried = false
			setup.ExpectImport()
			setup.Execute()
			assert.Equal(t, []string{activityimport.DefaultTaskQueue, bulk.Completed}, []string{setup.Queue, setup.Finished})
		})
	}
}

func TestRetryUsesTheSavedInventoryAndNextItemOffset(t *testing.T) {
	setup := bulkhelpers.NewWorkflow(t, bulk.Garmin)
	setup.ResumeAt(7)
	setup.ExpectImport()
	setup.Execute()
	assert.Equal(t, setup.Command, setup.Saved[0].Result.Command)
}

func TestInfrastructureFailureDoesNotAdvanceTheItem(t *testing.T) {
	setup := bulkhelpers.NewWorkflow(t, bulk.Strava)
	setup.ExpectPage()
	setup.ExpectRetained()
	setup.ExpectChild(activityimport.Result{}, temporal.NewNonRetryableApplicationError("storage unavailable", "storage", nil))
	setup.ExpectFinish(bulk.Failed)
	setup.Execute()
	assert.Empty(t, setup.Saved)
}

func TestMismatchedPublicationCannotCompleteTheItem(t *testing.T) {
	setup := bulkhelpers.NewWorkflow(t, bulk.Strava)
	setup.ExpectPage()
	setup.ExpectRetained()
	result := setup.Result
	result.OwnerID = uuid.Nil
	setup.ExpectChild(result, nil)
	setup.ExpectFinish(bulk.Failed)
	setup.Execute()
	assert.ErrorContains(t, setup.Environment.GetWorkflowError(), bulk.ErrProgress.Error())
}

func TestFailureLimitStopsBeforeSchedulingTheNextActivity(t *testing.T) {
	setup := bulkhelpers.NewWorkflow(t, bulk.Garmin)
	setup.Progress.Total = 49
	setup.ExpectPage()
	setup.Environment.OnActivity(setup.RetainName(), mock.Anything, setup.Item).
		Return(activityimport.Command{}, temporal.NewNonRetryableApplicationError("invalid activity", bulk.InvalidActivity, nil)).Once()
	stopped := setup.Progress
	stopped.Processed, stopped.Failed = 1, 1
	setup.ExpectSaved(stopped)
	setup.ExpectFinish(bulk.Failed)
	setup.Execute()
	assert.ErrorContains(t, setup.Environment.GetWorkflowError(), "2%")
}

func TestLargeInventoryContinuesWithoutFinishingTheJob(t *testing.T) {
	setup := bulkhelpers.NewWorkflow(t, bulk.Strava)
	setup.ExpectContinuation()
	setup.Execute()
	assert.True(t, workflow.IsContinueAsNewError(setup.Environment.GetWorkflowError()))
}
