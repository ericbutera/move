package workflows

import (
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activity"
	fitnessflows "github.com/ericbutera/move/workers/fitness/workflows"
	"github.com/google/uuid"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	CreateHeartRateZones       = "activity.create-heart-rate-zones"
	RecordHeartRateZoneFailure = "activity.record-heart-rate-zone-failure"
	CreateClimbs               = "activity.create-climbs"
	RecordClimbFailure         = "activity.record-climb-failure"
	CreatePreviewImage         = "activity.create-preview-image"
	CreateHeatmapContribution  = "activity.create-heatmap-contribution"
	EnrichWorkflow             = "activity.enrich"
	RebuildAnalysisWorkflow    = "activity.rebuild-analysis"
	RecordViewFailure          = "activity.record-view-failure"
	RecordMatchingFailure      = "activity.record-matching-failure"
	RecordFitnessFailure       = "activity.record-fitness-failure"
)

// startAnalysis waits for durable child creation, not optional analysis completion.
func startAnalysis(ctx workflow.Context, name string, source activity.Import, reference activity.Reference) error {
	child := workflow.WithChildOptions(ctx,
		workflow.ChildWorkflowOptions{ParentClosePolicy: enums.PARENT_CLOSE_POLICY_ABANDON})

	return workflow.ExecuteChildWorkflow(child, name, source, reference).GetChildWorkflowExecution().Get(ctx, nil)
}

// RebuildAnalysis is an explicit single-activity operation, so it owns final publication.
func RebuildAnalysis(ctx workflow.Context, source activity.Import, reference activity.Reference) error {
	analysisErr := analyzeActivity(ctx, source, reference)
	if ctx.Err() != nil {
		return ctx.Err()
	}

	publishErr := workflow.ExecuteChildWorkflow(ctx, FinalizeImportWorkflow, reference.UserID).Get(ctx, nil)

	return errors.Join(analysisErr, publishErr)
}

// analyzeActivity waits for load and matching facts; optional presentation work runs independently.
func analyzeActivity(ctx workflow.Context, source activity.Import, reference activity.Reference) error {
	ctx = analysisOptions(ctx)
	presentationErr := startAnalysis(ctx, EnrichWorkflow, source, reference)

	var presentationStatusErr error
	if presentationErr != nil {
		presentationStatusErr = errors.Join(
			recordFailure(ctx, RecordViewFailure, reference, presentationErr),
			recordFailure(ctx, RecordClimbFailure, reference, presentationErr),
			recordFailure(ctx, RecordHeartRateZoneFailure, reference, presentationErr),
		)
	}

	load := workflow.ExecuteActivity(ctx, fitnessflows.CreateActivityLoad, reference)
	matching := workflow.ExecuteChildWorkflow(ctx, SegmentMatchesWorkflow, reference, uuid.Nil)

	loadErr := load.Get(ctx, nil)
	loadStatusErr := recordFailure(ctx, RecordFitnessFailure, reference, loadErr)
	matchErr := matching.Get(ctx, nil)
	matchStatusErr := recordFailure(ctx, RecordMatchingFailure, reference, matchErr)

	return errors.Join(presentationErr, presentationStatusErr, loadErr, loadStatusErr, matchErr, matchStatusErr)
}

// EnrichActivity keeps independent presentation outputs retryable after source publication.
func EnrichActivity(ctx workflow.Context, source activity.Import, reference activity.Reference) error {
	ctx = analysisOptions(ctx)

	preview := workflow.ExecuteActivity(ctx, CreatePreviewImage, reference)
	heatmap := workflow.ExecuteActivity(ctx, CreateHeatmapContribution, reference)
	climbs := workflow.ExecuteActivity(ctx, CreateClimbs, reference)
	zones := workflow.ExecuteActivity(ctx, CreateHeartRateZones, reference)
	views := workflow.ExecuteActivity(ctx, CreateActivityViews, source, reference.RecordingID.String())

	viewErr := views.Get(ctx, nil)
	statusErr := recordFailure(ctx, RecordViewFailure, reference, viewErr)
	climbErr := climbs.Get(ctx, nil)
	climbStatusErr := recordFailure(ctx, RecordClimbFailure, reference, climbErr)
	zoneErr := zones.Get(ctx, nil)
	zoneStatusErr := recordFailure(ctx, RecordHeartRateZoneFailure, reference, zoneErr)

	location := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
	})
	if err := workflow.ExecuteActivity(location, ResolveLocation, source, reference).Get(location, nil); err != nil {
		workflow.GetLogger(ctx).Info("Activity saved; place resolution unavailable",
			"activity_id", reference.ID.String(), "error", err)
	}

	return errors.Join(viewErr, statusErr, climbErr, climbStatusErr, zoneErr, zoneStatusErr,
		preview.Get(ctx, nil), heatmap.Get(ctx, nil))
}

func analysisOptions(ctx workflow.Context) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Minute,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
	})
}

func recordFailure(ctx workflow.Context, name string, reference activity.Reference, failure error) error {
	message := ""
	if failure != nil {
		message = "This analysis could not be completed. Rebuild it to try again."
	}

	return workflow.ExecuteActivity(ctx, name, reference, message).Get(ctx, nil)
}
