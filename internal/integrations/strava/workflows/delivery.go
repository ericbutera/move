package workflows

import (
	"strconv"
	"time"

	"github.com/ericbutera/move/internal/activity"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	ingestion "github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	Name            = "strava.delivery"
	PrepareDelivery = "strava.prepare-delivery"
	ApplyMarker     = "strava.apply-marker"
	BackfillName    = "strava.backfill"
	CaptureWorkflow = "strava.capture.import"
	ListRecent      = "strava.list-recent"
	RequestCapture  = "strava.request-capture"
	RetainCapture   = "strava.retain-capture"
)

type ImportInput struct {
	UserID    uuid.UUID
	MessageID uuid.UUID
}

func (input ImportInput) WorkflowID() string { return "strava/delivery/" + input.MessageID.String() }

type Connection struct {
	UserID uuid.UUID
	LinkID uuid.UUID
	Before time.Time
	Failed int
}
type Capture struct {
	Connection

	ActivityID int64
	CaptureID  string
	RequestID  uuid.UUID
}
type Delivery struct {
	Capture

	Operation gatewayv1.EventOperation
}
type RecentPage struct {
	ActivityIDs []int64
	More        bool
}

// DeliveryImport always acknowledges intake separately from publication.
func DeliveryImport(ctx workflow.Context, input ImportInput) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	var delivery Delivery
	if err := workflow.ExecuteActivity(ctx, PrepareDelivery, input).Get(ctx, &delivery); err != nil {
		return err
	}

	if delivery.Operation != gatewayv1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY {
		if err := workflow.ExecuteActivity(ctx, ApplyMarker, delivery).Get(ctx, nil); err != nil {
			return err
		}

		if delivery.Operation == gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY {
			return workflow.ExecuteChildWorkflow(ctx, ingestion.RefreshSegmentsWorkflow, delivery.UserID, uuid.Nil).Get(ctx, nil)
		}

		return nil
	}

	return importCapture(ctx, delivery.Capture)
}

func importCapture(ctx workflow.Context, input Capture) error {
	var source activity.Import
	if err := workflow.ExecuteActivity(ctx, RetainCapture, input).Get(ctx, &source); err != nil {
		return err
	}

	return workflow.ExecuteChildWorkflow(ctx, ingestion.ImportWorkflow, source).Get(ctx, nil)
}

// Backfill uses a fixed window and bounded pages. A continuation bounds workflow history.
func Backfill(ctx workflow.Context, input Connection, page int) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	var result RecentPage
	if err := workflow.ExecuteActivity(ctx, ListRecent, input, page).Get(ctx, &result); err != nil {
		return err
	}

	for _, id := range result.ActivityIDs {
		capture := Capture{Connection: input, ActivityID: id}

		capture.RequestID = uuid.NewSHA1(input.LinkID,
			[]byte(input.Before.UTC().Format(time.RFC3339Nano)+"/"+strconv.FormatInt(id,
				10)))
		if err := workflow.ExecuteChildWorkflow(ctx, CaptureWorkflow, capture).Get(ctx, nil); err != nil {
			input.Failed++

			workflow.GetLogger(ctx).Info("Strava backfill item failed", "error", err)
		}
	}

	if result.More {
		return workflow.NewContinueAsNewError(ctx, BackfillName, input, page+1)
	}

	if input.Failed > 0 {
		return temporal.NewNonRetryableApplicationError("Some Strava activities could not be imported",
			"strava_backfill_items",
			nil,
			input.Failed)
	}

	return nil
}

func CaptureImport(ctx workflow.Context, input Capture) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})
	if err := workflow.ExecuteActivity(ctx, RequestCapture, input).Get(ctx, &input.CaptureID); err != nil {
		return err
	}

	return importCapture(ctx, input)
}
