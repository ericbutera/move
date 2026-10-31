package workflows

import (
	"github.com/ericbutera/move/internal/bulk"
	"go.temporal.io/sdk/workflow"
)

// ImportStrava inventories Strava CSV rows before importing their referenced activity sources.
func ImportStrava(ctx workflow.Context, input bulk.Run) error {
	dag := providerDAG{
		provider: bulk.Strava, inventory: bulk.ScanStravaActivity,
		retain: bulk.RetainStravaActivity, name: bulk.StravaWorkflow,
	}

	return dag.run(ctx, input)
}
