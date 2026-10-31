package bulk

import (
	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/workers/bulk/workflows"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func Register(registry worker.Registry, processor *Processor) {
	registry.RegisterWorkflowWithOptions(workflows.ImportGarmin, workflow.RegisterOptions{Name: bulk.GarminWorkflow})
	registry.RegisterWorkflowWithOptions(workflows.ImportStrava, workflow.RegisterOptions{Name: bulk.StravaWorkflow})
	registry.RegisterActivityWithOptions(processor.Begin, activity.RegisterOptions{Name: bulk.BeginActivity})
	registry.RegisterActivityWithOptions(processor.ScanGarmin, activity.RegisterOptions{Name: bulk.ScanGarminActivity})
	registry.RegisterActivityWithOptions(processor.ScanStrava, activity.RegisterOptions{Name: bulk.ScanStravaActivity})
	registry.RegisterActivityWithOptions(processor.Page, activity.RegisterOptions{Name: bulk.PageActivity})
	registry.RegisterActivityWithOptions(processor.RetainGarmin, activity.RegisterOptions{Name: bulk.RetainGarminActivity})
	registry.RegisterActivityWithOptions(processor.RetainStrava, activity.RegisterOptions{Name: bulk.RetainStravaActivity})
	registry.RegisterActivityWithOptions(processor.Save, activity.RegisterOptions{Name: bulk.SaveActivity})
	registry.RegisterActivityWithOptions(processor.Finish, activity.RegisterOptions{Name: bulk.FinishActivity})
}
