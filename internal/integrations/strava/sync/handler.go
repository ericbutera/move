package stravasync

import (
	"context"

	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"google.golang.org/protobuf/proto"
)

type Acceptor interface {
	Accept(context.Context, Message) (*stravav1.DeliveryReceipt, error)
}

type Handler struct {
	// Require every generated RPC so additions fail compilation until implemented.
	stravav1.UnsafeActivityDeliveryServiceServer

	service Acceptor
	appID   string
}

func NewHandler(service Acceptor, appID string) *Handler {
	return &Handler{service: service, appID: appID}
}

func (handler *Handler) UpsertActivity(
	ctx context.Context, request *stravav1.UpsertActivityRequest,
) (*stravav1.UpsertActivityResponse, error) {
	message, err := normalizeActivity(request.GetActivity())
	if err != nil {
		return nil, err
	}

	receipt, err := handler.accept(ctx, request.GetActivity(), message)
	if err != nil {
		return nil, err
	}

	return &stravav1.UpsertActivityResponse{Receipt: receipt}, nil
}

func (handler *Handler) DeleteActivity(
	ctx context.Context, request *stravav1.DeleteActivityRequest,
) (*stravav1.DeleteActivityResponse, error) {
	activity := request.GetActivity()
	message := normalizedMessage(activity.GetContext())
	message.Operation = stravav1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY
	message.Event.ObjectType = stravav1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY
	message.Event.ObjectId = activity.GetActivityId()
	message.Event.AspectType = stravav1.ProviderAspectType_PROVIDER_ASPECT_TYPE_DELETE

	receipt, err := handler.accept(ctx, activity, message)
	if err != nil {
		return nil, err
	}

	return &stravav1.DeleteActivityResponse{Receipt: receipt}, nil
}

func (handler *Handler) Disconnect(
	ctx context.Context, request *stravav1.DisconnectRequest,
) (*stravav1.DisconnectResponse, error) {
	connection := request.GetConnection()

	message := normalizedMessage(connection.GetContext())
	if connection.GetAthleteId() != message.GetBinding().GetAthleteId() {
		return nil, ErrConnection
	}

	message.Operation = stravav1.EventOperation_EVENT_OPERATION_DEAUTHORIZE
	message.Event.ObjectType = stravav1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ATHLETE
	message.Event.ObjectId = connection.GetAthleteId()
	message.Event.AspectType = stravav1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE
	message.Event.AuthorizationRevoked = true

	receipt, err := handler.accept(ctx, connection, message)
	if err != nil {
		return nil, err
	}

	return &stravav1.DisconnectResponse{Receipt: receipt}, nil
}

func (handler *Handler) accept(
	ctx context.Context, content proto.Message, message *stravav1.DeliveryPayload,
) (*stravav1.ActivityDeliveryReceipt, error) {
	incoming, err := parseActivityMessage(content, message, handler.appID)
	if err != nil {
		return nil, err
	}

	receipt, err := handler.service.Accept(ctx, incoming)
	if err != nil {
		return nil, err
	}

	return &stravav1.ActivityDeliveryReceipt{
		ReceiptId: receipt.GetReceiptId(), DeliveryId: receipt.GetDeliveryId(), EventId: receipt.GetEventId(),
		WorkflowId: receipt.GetWorkflowId(), Disposition: receipt.GetDisposition(), AcceptedAt: receipt.GetAcceptedAt(),
	}, nil
}

var _ stravav1.ActivityDeliveryServiceServer = (*Handler)(nil)
