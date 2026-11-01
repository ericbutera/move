package activities

import (
	"github.com/ericbutera/move/contracts/activityimport"
	strava "github.com/ericbutera/move/internal/integrations/strava/workflows"
	"github.com/ericbutera/move/workers/activities/workflows"
	bulk "github.com/ericbutera/move/workers/bulk/workflows"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func register(runner worker.Worker, processor *Processor) {
	workflowsByName := map[string]any{
		activityimport.Workflow:       workflows.Import,
		activityimport.ManualWorkflow: workflows.ManualUpload,
		bulk.Workflow:                 bulk.BulkUpload,
		bulk.GarminWorkflow:           bulk.Garmin,
		bulk.StravaWorkflow:           bulk.Strava,
		strava.ActivityWorkflow:       strava.Activity,
		strava.ConnectWorkflow:        strava.Connect,
		strava.DisconnectWorkflow:     strava.Disconnect,
		strava.UpsertWorkflow:         strava.Upsert,
	}
	for name, implementation := range workflowsByName {
		runner.RegisterWorkflowWithOptions(implementation, workflow.RegisterOptions{Name: name})
	}

	activitiesByName := map[string]any{
		activityimport.StoreSourceActivity:  processor.StoreSource,
		activityimport.CreateRecordActivity: processor.CreateRecord,
		bulk.GarminExtractActivity:          extractArchive,
		bulk.StravaExtractActivity:          extractArchive,
		strava.FetchActivity:                fetchStrava,
		strava.ConnectActivity:              stravaAccount,
		strava.DisconnectActivity:           stravaAccount,
		strava.UpsertActivity:               stravaAccount,
	}
	for name, implementation := range activitiesByName {
		runner.RegisterActivityWithOptions(implementation, activity.RegisterOptions{Name: name})
	}
}
