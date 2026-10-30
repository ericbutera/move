package stravagateway

import (
	"context"

	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"google.golang.org/protobuf/proto"
)

type DeliveryAcceptor interface {
	AcceptDelivery(context.Context, Delivery) (*gatewayv1.DeliveryReceipt, error)
}

type DeliveryHandler struct {
	// Require every generated RPC so additions fail compilation until implemented.
	gatewayv1.UnsafeActivityDeliveryServiceServer

	service DeliveryAcceptor
	appID   string
}

func NewDeliveryHandler(service DeliveryAcceptor, appID string) *DeliveryHandler {
	return &DeliveryHandler{service: service, appID: appID}
}

func (handler *DeliveryHandler) UpsertActivity(
	ctx context.Context, request *gatewayv1.UpsertActivityRequest,
) (*gatewayv1.UpsertActivityResponse, error) {
	message, fields, err := normalizeActivity(request.GetActivity())
	if err != nil {
		return nil, err
	}

	receipt, err := handler.accept(ctx, request.GetActivity(), message, fields)
	if err != nil {
		return nil, err
	}

	return &gatewayv1.UpsertActivityResponse{Receipt: receipt}, nil
}

func (handler *DeliveryHandler) DeleteActivity(
	ctx context.Context, request *gatewayv1.DeleteActivityRequest,
) (*gatewayv1.DeleteActivityResponse, error) {
	activity := request.GetActivity()
	message := normalizedDelivery(activity.GetContext())
	message.Operation = gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY
	message.Event.ObjectType = gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY
	message.Event.ObjectId = activity.GetActivityId()
	message.Event.AspectType = gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_DELETE

	receipt, err := handler.accept(ctx, activity, message, nil)
	if err != nil {
		return nil, err
	}

	return &gatewayv1.DeleteActivityResponse{Receipt: receipt}, nil
}

func (handler *DeliveryHandler) Disconnect(
	ctx context.Context, request *gatewayv1.DisconnectRequest,
) (*gatewayv1.DisconnectResponse, error) {
	connection := request.GetConnection()

	message := normalizedDelivery(connection.GetContext())
	if connection.GetAthleteId() != message.GetBinding().GetAthleteId() {
		return nil, ErrBinding
	}

	message.Operation = gatewayv1.EventOperation_EVENT_OPERATION_DEAUTHORIZE
	message.Event.ObjectType = gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ATHLETE
	message.Event.ObjectId = connection.GetAthleteId()
	message.Event.AspectType = gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE
	message.Event.AuthorizationRevoked = true

	receipt, err := handler.accept(ctx, connection, message, []string{"authorized"})
	if err != nil {
		return nil, err
	}

	return &gatewayv1.DisconnectResponse{Receipt: receipt}, nil
}

func (handler *DeliveryHandler) accept(
	ctx context.Context, content proto.Message, message *gatewayv1.DeliveryPayload, fields []string,
) (*gatewayv1.ActivityDeliveryReceipt, error) {
	delivery, err := parseActivityDelivery(content, message, handler.appID)
	if err != nil {
		return nil, err
	}

	delivery.Input, err = newWebhookInput(delivery, fields)
	if err != nil {
		return nil, err
	}

	receipt, err := handler.service.AcceptDelivery(ctx, delivery)
	if err != nil {
		return nil, err
	}

	return &gatewayv1.ActivityDeliveryReceipt{
		ReceiptId: receipt.GetReceiptId(), DeliveryId: receipt.GetDeliveryId(), EventId: receipt.GetEventId(),
		WorkflowId: receipt.GetWorkflowId(), Disposition: receipt.GetDisposition(), AcceptedAt: receipt.GetAcceptedAt(),
	}, nil
}

var _ gatewayv1.ActivityDeliveryServiceServer = (*DeliveryHandler)(nil)
