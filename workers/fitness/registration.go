package fitness

import (
	"github.com/ericbutera/move/workers/fitness/workflows"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func Register(runner worker.Worker, steps *Activities) {
	for name, implementation := range map[string]any{
		workflows.DailyWorkflow:   workflows.DailyFitness,
		workflows.UpdateWorkflow:  workflows.FitnessUpdate,
		workflows.RebuildWorkflow: workflows.FitnessRebuild,
	} {
		runner.RegisterWorkflowWithOptions(implementation, workflow.RegisterOptions{Name: name})
	}

	for name, implementation := range map[string]any{
		workflows.CreateActivityLoad:          steps.CreateActivityLoad,
		workflows.PublishFitnessDays:          steps.PublishFitnessDays,
		workflows.RecordFitnessRebuildFailure: steps.RecordFitnessRebuildFailure,
		workflows.ListFitnessOwners:           steps.ListFitnessOwners,
		workflows.ListPendingActivityLoads:    steps.ListPendingActivityLoads,
		workflows.ListFitnessActivities:       steps.ListFitnessActivities,
	} {
		runner.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}
}
