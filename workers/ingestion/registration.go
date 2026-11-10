package ingestion

import (
	"github.com/ericbutera/move/internal/integrations/garmin"
	"github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// register only registers the entry workflows, shared ActivityImport DAG and Temporal Activities.
// It must not enqueue workflows or perform any other work.
func register(runner worker.Worker, steps *Activities) {
	for name, implementation := range map[string]any{
		workflows.SegmentRegenerationWorkflow:           workflows.RegenerateSegments,
		workflows.SegmentRegenerationHistoryWorkflow:    workflows.RegenerateSegmentHistory,
		workflows.SegmentRegenerationHighlightsWorkflow: workflows.RegenerateSegmentHighlights,
		workflows.ReprocessUserWorkflow:                 workflows.ReprocessUserActivities,
		workflows.ReprocessUserActivityWorkflow:         workflows.ReprocessUserActivity,
		workflows.UpdateActivityWorkflow:                workflows.UpdateActivity,
		workflows.DeleteActivityWorkflow:                workflows.DeleteActivity,
		workflows.DeleteSegmentWorkflow:                 workflows.DeleteSegment,
		workflows.RefreshMatchingSummariesWorkflow:      workflows.RefreshMatchingSummaries,
		workflows.RebuildMapsWorkflow:                   workflows.RebuildMaps,
		workflows.RefreshSegmentsWorkflow:               workflows.RefreshSegments,
		workflows.RefreshActivityAchievementsWorkflow:   workflows.RefreshActivityAchievements,
		workflows.RebuildUserAchievementsWorkflow:       workflows.RebuildUserAchievements,
		workflows.FinalizeImportWorkflow:                workflows.FinalizeImport,
		workflows.RebuildAnalysisWorkflow:               workflows.RebuildAnalysis,
		workflows.EnrichWorkflow:                        workflows.EnrichActivity,
		workflows.ReprocessWorkflow:                     workflows.ReprocessActivity,
		workflows.SegmentMatchesWorkflow:                workflows.SegmentMatches,
	} {
		runner.RegisterWorkflowWithOptions(implementation, workflow.RegisterOptions{Name: name})
	}

	runner.RegisterWorkflowWithOptions(workflows.SegmentRebuild,
		workflow.RegisterOptions{Name: workflows.SegmentRebuildWorkflow})
	runner.RegisterWorkflowWithOptions(
		workflows.ActivityImport, workflow.RegisterOptions{Name: workflows.ImportWorkflow},
	)
	runner.RegisterWorkflowWithOptions(
		workflows.ManualUpload, workflow.RegisterOptions{Name: workflows.ManualUploadWorkflow},
	)
	runner.RegisterWorkflowWithOptions(
		workflows.BulkUpload, workflow.RegisterOptions{Name: workflows.BulkUploadWorkflow},
	)
	runner.RegisterActivityWithOptions(
		steps.SaveActivity, sdkactivity.RegisterOptions{Name: workflows.SaveActivity},
	)
	runner.RegisterActivityWithOptions(steps.ResolveLocation, sdkactivity.RegisterOptions{Name: workflows.ResolveLocation})
	runner.RegisterActivityWithOptions(
		steps.RecordArchiveBatch, sdkactivity.RegisterOptions{Name: workflows.ArchiveReportActivity},
	)

	for name, implementation := range map[string]any{
		workflows.ListUserReprocessActivities:    steps.ListUserReprocessActivities,
		workflows.PrepareUserReprocess:           steps.PrepareUserReprocess,
		workflows.CreateClimbs:                   steps.CreateClimbs,
		workflows.CreateHeartRateZones:           steps.CreateHeartRateZones,
		workflows.RecordHeartRateZoneFailure:     steps.RecordHeartRateZoneFailure,
		workflows.RecordClimbFailure:             steps.RecordClimbFailure,
		workflows.ApplyActivityEdit:              steps.ApplyActivityEdit,
		workflows.ApplyActivityDeletion:          steps.ApplyActivityDeletion,
		workflows.ApplySegmentDeletion:           steps.ApplySegmentDeletion,
		workflows.SetSegmentProcessing:           steps.SetSegmentProcessing,
		workflows.ApplySegmentReplacement:        steps.ApplySegmentReplacement,
		workflows.CreateHeatmapContribution:      steps.CreateHeatmapContribution,
		workflows.CreateEffortViews:              steps.CreateEffortViews,
		workflows.CreateActivityEffortViews:      steps.CreateActivityEffortViews,
		workflows.MatchActivitySegments:          steps.MatchActivitySegments,
		workflows.CreateSplitBests:               steps.CreateSplitBests,
		workflows.CreateOverallStandings:         steps.CreateOverallStandings,
		workflows.CreateStandings:                steps.CreateStandings,
		workflows.CreateAchievements:             steps.CreateAchievements,
		workflows.RebuildEarnedAchievements:      steps.RebuildEarnedAchievements,
		workflows.ClearUserAchievementHighlights: steps.ClearUserAchievementHighlights,
		workflows.CreateActivityAchievements:     steps.CreateActivityAchievements,
		workflows.CreateMatchingSummaries:        steps.CreateMatchingSummaries,
		workflows.RecordUploadOutcome:            steps.RecordUploadOutcome,
		workflows.CreateActivitySamples:          steps.CreateActivitySamples,
		workflows.CreateActivityViews:            steps.CreateActivityViews,
		workflows.RematchSegmentPage:             steps.RematchSegmentPage,
		workflows.CreateRegenerationViews:        steps.CreateRegenerationViews,
		workflows.PublishRegenerationMatching:    steps.PublishRegenerationMatching,
		workflows.ListRegenerationRiders:         steps.ListRegenerationRiders,
		workflows.ListSegmentDefinitions:         steps.ListSegmentDefinitions,
		workflows.ListGlobalSegmentDefinitions:   steps.ListGlobalSegmentDefinitions,
		workflows.PrepareMetadata:                steps.PrepareMetadata,
		workflows.CreateReplacementSamples:       steps.CreateReplacementSamples,
		workflows.SaveReplacementActivity:        steps.SaveReplacementActivity,
		workflows.RecordViewFailure:              steps.RecordViewFailure,
		workflows.RecordMatchingFailure:          steps.RecordMatchingFailure,
		workflows.RecordFitnessFailure:           steps.RecordFitnessFailure,
		workflows.ListSegmentActivities:          steps.ListSegmentActivities,
		workflows.ListGlobalSegmentActivities:    steps.ListGlobalSegmentActivities,
		workflows.CreateActivityDetail:           steps.CreateActivityDetail,
		workflows.CreateActivitySummary:          steps.CreateActivitySummary,
		workflows.CreateActivityRoute:            steps.CreateActivityRoute,
	} {
		runner.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	garmin.Register(runner, steps.ReadGarminArchive)
	strava.Register(runner, steps.ReadStravaArchive)
}
