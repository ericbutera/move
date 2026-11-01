package activities

import (
	"context"

	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
)

type Acceptor interface {
	Accept(context.Context, Delivery) (*stravav1.ActivityDeliveryReceipt, error)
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
	incoming, err := NewDelivery(request.GetActivity(), handler.appID)
	if err != nil {
		return nil, err
	}

	receipt, err := handler.service.Accept(ctx, incoming)
	if err != nil {
		return nil, err
	}

	return &stravav1.UpsertActivityResponse{Receipt: receipt}, nil
}

func (handler *Handler) DeleteActivity(
	ctx context.Context, request *stravav1.DeleteActivityRequest,
) (*stravav1.DeleteActivityResponse, error) {
	activity := request.GetActivity()
	if activity.GetActivityId() <= 0 {
		return nil, ErrInvalid
	}

	incoming, err := parseDelivery(activity, Delivery{
		Context: activity.GetContext(), ActivityID: activity.GetActivityId(),
		Operation: stravav1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY,
	}, handler.appID)
	if err != nil {
		return nil, err
	}

	receipt, err := handler.service.Accept(ctx, incoming)
	if err != nil {
		return nil, err
	}

	return &stravav1.DeleteActivityResponse{Receipt: receipt}, nil
}

func (handler *Handler) Disconnect(
	ctx context.Context, request *stravav1.DisconnectRequest,
) (*stravav1.DisconnectResponse, error) {
	connection := request.GetConnection()
	if connection.GetAthleteId() != connection.GetContext().GetBinding().GetAthleteId() {
		return nil, ErrConnection
	}

	incoming, err := parseDelivery(connection, Delivery{
		Context: connection.GetContext(), Operation: stravav1.EventOperation_EVENT_OPERATION_DEAUTHORIZE,
	}, handler.appID)
	if err != nil {
		return nil, err
	}

	receipt, err := handler.service.Accept(ctx, incoming)
	if err != nil {
		return nil, err
	}

	return &stravav1.DisconnectResponse{Receipt: receipt}, nil
}

var _ stravav1.ActivityDeliveryServiceServer = (*Handler)(nil)
