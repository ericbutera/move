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
	CreatePreviewImage        = "activity.create-preview-image"
	CreateHeatmapContribution = "activity.create-heatmap-contribution"
	EnrichWorkflow            = "activity.enrich"
	PostImportWorkflow        = "activity.post-import"
	RebuildAnalysisWorkflow   = "activity.rebuild-analysis"
	RecordViewFailure         = "activity.record-view-failure"
	RecordMatchingFailure     = "activity.record-matching-failure"
	RecordFitnessFailure      = "activity.record-fitness-failure"
)

// startAnalysis waits for durable child creation, not optional analysis completion.
func startAnalysis(ctx workflow.Context, name string, source activity.Import, reference activity.Reference) error {
	child := workflow.WithChildOptions(ctx,
		workflow.ChildWorkflowOptions{ParentClosePolicy: enums.PARENT_CLOSE_POLICY_ABANDON})

	return workflow.ExecuteChildWorkflow(child, name, source, reference).GetChildWorkflowExecution().Get(ctx, nil)
}

// PostImport publishes fitness once for a new ride, before starting segment work.
func PostImport(ctx workflow.Context, source activity.Import, reference activity.Reference) error {
	ctx = analysisOptions(ctx)

	loadErr := workflow.ExecuteActivity(ctx, fitnessflows.CreateActivityLoad, reference).Get(ctx, nil)
	if loadErr == nil {
		loadErr = workflow.ExecuteChildWorkflow(ctx, fitnessflows.UpdateWorkflow, reference.UserID, uuid.Nil).Get(ctx, nil)
	}

	if err := recordFailure(ctx, RecordFitnessFailure, reference, loadErr); err != nil {
		return err
	}

	analysisErr := workflow.ExecuteChildWorkflow(ctx, EnrichWorkflow, source, reference).Get(ctx, nil)

	return errors.Join(loadErr, analysisErr)
}

// RebuildAnalysis refreshes this activity's facts without publishing owner-wide fitness history.
func RebuildAnalysis(ctx workflow.Context, source activity.Import, reference activity.Reference) error {
	ctx = analysisOptions(ctx)

	loadErr := workflow.ExecuteActivity(ctx, fitnessflows.CreateActivityLoad, reference).Get(ctx, nil)
	if err := recordFailure(ctx, RecordFitnessFailure, reference, loadErr); err != nil {
		return err
	}

	analysisErr := workflow.ExecuteChildWorkflow(ctx, EnrichWorkflow, source, reference).Get(ctx, nil)

	return errors.Join(loadErr, analysisErr)
}

// EnrichActivity keeps independent outputs visible and retryable after source publication.
func EnrichActivity(ctx workflow.Context, source activity.Import, reference activity.Reference) error {
	ctx = analysisOptions(ctx)

	preview := workflow.ExecuteActivity(ctx, CreatePreviewImage, reference)
	heatmap := workflow.ExecuteActivity(ctx, CreateHeatmapContribution, reference)

	views := workflow.ExecuteActivity(ctx, CreateActivityViews, source, reference.RecordingID.String())
	matching := workflow.ExecuteChildWorkflow(ctx, SegmentMatchesWorkflow, reference, uuid.Nil)

	viewErr := views.Get(ctx, nil)
	if err := recordFailure(ctx, RecordViewFailure, reference, viewErr); err != nil {
		return err
	}

	matchErr := matching.Get(ctx, nil)
	if err := recordFailure(ctx, RecordMatchingFailure, reference, matchErr); err != nil {
		return err
	}

	location := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
	})
	if err := workflow.ExecuteActivity(location, ResolveLocation, source, reference).Get(location, nil); err != nil {
		workflow.GetLogger(ctx).Info("Activity saved; place resolution unavailable",
			"activity_id", reference.ID.String(), "error", err)
	}

	return errors.Join(viewErr, matchErr, preview.Get(ctx, nil), heatmap.Get(ctx, nil))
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
