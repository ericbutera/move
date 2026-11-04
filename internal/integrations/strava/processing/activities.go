// Package processing reads Strava sources and enqueues the shared activity import DAG.
package processing

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	consumer "github.com/ericbutera/move/internal/integrations/strava/sync"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/samber/mo"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Receipts interface {
	Find(context.Context, uuid.UUID) (mo.Option[consumer.Receipt], error)
}
type Objects interface {
	WriteRawActivity(context.Context, uuid.UUID, string, string, []byte) (activity.Import, error)
}
type ActivityRecords interface {
	DeleteSource(context.Context, uuid.UUID, string, string) error
}
type AccountRecords interface {
	RemoveLink(context.Context, uuid.UUID) error
}
type Activities struct {
	Receipts    Receipts
	Connections gatewayv1.ConnectionServiceClient
	Sources     gatewayv1.RetainedSourceServiceClient
	Objects     Objects
	Records     ActivityRecords
	Accounts    AccountRecords
	AppID       string
}

// Prepare uses the accepted receipt even if its connection has since been removed.
func (steps *Activities) Prepare(ctx context.Context, input workflows.ImportInput) (workflows.Delivery, error) {
	saved, err := steps.Receipts.Find(ctx, input.MessageID)
	if err != nil {
		return workflows.Delivery{}, err
	}

	receipt, found := saved.Get()
	if !found || receipt.UserID != input.UserID {
		return workflows.Delivery{}, consumer.ErrForbidden
	}

	message, err := consumer.SavedMessage(receipt, steps.AppID)
	if err != nil {
		return workflows.Delivery{}, err
	}

	metadata := message.Metadata
	binding := workflows.Connection{UserID: input.UserID, LinkID: message.LinkID}
	capture := workflows.Capture{
		Connection: binding, ActivityID: metadata.GetEvent().GetObjectId(),
		CaptureID: metadata.GetSources().GetCaptureId(),
	}

	return workflows.Delivery{Capture: capture, Operation: metadata.GetOperation()}, nil
}

func (steps *Activities) List(ctx context.Context, input workflows.Connection, page int) (workflows.RecentPage, error) {
	response, err := steps.Connections.ListRecentActivities(ctx, &gatewayv1.ListRecentActivitiesRequest{
		OwnerId: input.UserID.String(), LinkId: input.LinkID.String(),
		Before: timestamppb.New(input.Before), Page: uint32(page),
	})
	if err != nil {
		return workflows.RecentPage{}, err
	}

	if len(response.GetActivityIds()) > 100 {
		return workflows.RecentPage{}, consumer.ErrInvalid
	}

	return workflows.RecentPage{ActivityIDs: response.GetActivityIds(), More: response.GetHasMore()}, nil
}

func (steps *Activities) Request(ctx context.Context, input workflows.Capture) (string, error) {
	response, err := steps.Connections.CaptureActivity(ctx, &gatewayv1.CaptureActivityRequest{
		OwnerId: input.UserID.String(), LinkId: input.LinkID.String(),
		ActivityId: input.ActivityID, RequestId: input.RequestID.String(),
	})

	return response.GetCaptureId(), err
}
