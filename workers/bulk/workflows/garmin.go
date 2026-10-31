package workflows

import (
	"github.com/ericbutera/move/internal/bulk"
	"go.temporal.io/sdk/workflow"
)

// ImportGarmin inventories Garmin uploaded-files ZIPs before importing their native activity sources.
func ImportGarmin(ctx workflow.Context, input bulk.Run) error {
	dag := providerDAG{
		provider: bulk.Garmin, inventory: bulk.ScanGarminActivity,
		retain: bulk.RetainGarminActivity, name: bulk.GarminWorkflow,
	}

	return dag.run(ctx, input)
}
