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
	Name              = "strava.delivery"
	PrepareDelivery   = "strava.prepare-delivery"
	ApplyMarker       = "strava.apply-marker"
	BackfillName      = "strava.backfill"
	BackfillPagesName = "strava.backfill-pages"
	CaptureWorkflow   = "strava.capture.import"
	ListRecent        = "strava.list-recent"
	RequestCapture    = "strava.request-capture"
	RetainCapture     = "strava.retain-capture"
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
			return ingestion.StartImportFinalization(ctx, delivery.UserID)
		}

		return nil
	}

	if err := importCapture(ctx, delivery.Capture); err != nil {
		return err
	}

	return ingestion.StartImportFinalization(ctx, input.UserID)
}

func importCapture(ctx workflow.Context, input Capture) error {
	var source activity.Import
	if err := workflow.ExecuteActivity(ctx, RetainCapture, input).Get(ctx, &source); err != nil {
		return err
	}

	return workflow.ExecuteChildWorkflow(ctx, ingestion.ImportWorkflow, source).Get(ctx, nil)
}

// Backfill owns one final publication across every page, including partial import failure.
func Backfill(ctx workflow.Context, input Connection, page int) error {
	child := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{WaitForCancellation: true})
	importErr := workflow.ExecuteChildWorkflow(child, BackfillPagesName, input, page).Get(child, nil)

	if ctx.Err() != nil {
		return ctx.Err()
	}

	if temporal.IsCanceledError(importErr) {
		return importErr
	}

	publishErr := workflow.ExecuteChildWorkflow(ctx, ingestion.FinalizeImportWorkflow, input.UserID).Get(ctx, nil)
	if publishErr != nil {
		workflow.GetLogger(ctx).Error("Backfill saved; aggregate publication failed", "error", publishErr)
	}

	if importErr != nil {
		return importErr
	}

	return publishErr
}

// BackfillPages uses a fixed window and bounded pages, with no aggregate publication.
func BackfillPages(ctx workflow.Context, input Connection, page int) error {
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
			if temporal.IsCanceledError(err) || ctx.Err() != nil {
				return err
			}

			input.Failed++

			workflow.GetLogger(ctx).Info("Strava backfill item failed", "error", err)
		}
	}

	if result.More {
		return workflow.NewContinueAsNewError(ctx, BackfillPagesName, input, page+1)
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
