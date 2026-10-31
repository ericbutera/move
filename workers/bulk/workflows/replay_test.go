package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/workers/bulk/workflows"
	"github.com/stretchr/testify/assert"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func TestProviderHistoriesReplayThroughTheNativeImportHandoff(t *testing.T) {
	for _, provider := range []bulk.Provider{bulk.Garmin, bulk.Strava} {
		t.Run(string(provider), func(t *testing.T) {
			replayer := worker.NewWorkflowReplayer()
			replayer.RegisterWorkflowWithOptions(workflows.ImportGarmin, workflow.RegisterOptions{Name: bulk.GarminWorkflow})
			replayer.RegisterWorkflowWithOptions(workflows.ImportStrava, workflow.RegisterOptions{Name: bulk.StravaWorkflow})

			fixture := fixtures.New(fixtures.DefaultSeed).Bulk(provider)
			err := replayer.ReplayWorkflowHistoryWithOptions(nil, fixtures.BulkHistory(provider), worker.ReplayWorkflowHistoryOptions{
				OriginalExecution: workflow.Execution{ID: fixture.Job.WorkflowID(), RunID: fixtures.ReplayRunID},
			})
			// Replay compatibility itself is the outcome, rather than an incidental happy-path error check.
			assert.NoError(t, err)
		})
	}
}
