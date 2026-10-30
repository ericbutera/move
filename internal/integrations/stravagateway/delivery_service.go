package stravagateway

import (
	"bytes"
	"context"
	"time"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// DeliveryService accepts validated events and durably hands them to deferred workflows.
type DeliveryService struct {
	repository ReceiptRepository
	submitter  WorkflowSubmitter
	now        func() time.Time
}

func NewDeliveryService(
	repository ReceiptRepository, submitter WorkflowSubmitter, now func() time.Time,
) *DeliveryService {
	return &DeliveryService{repository: repository, submitter: submitter, now: now}
}

func (service *DeliveryService) AcceptDelivery(
	ctx context.Context, delivery Delivery,
) (*gatewayv1.DeliveryReceipt, error) {
	saved, err := service.repository.Find(ctx, delivery.ID)
	if err != nil {
		return nil, err
	}

	receipt, exists := saved.Get()
	if !exists {
		receipt, err = service.repository.Create(ctx, delivery)
		if err != nil {
			return nil, err
		}
	}

	if receipt.Hash != delivery.Hash || !bytes.Equal(receipt.Payload, delivery.Payload) {
		return nil, ErrCollision
	}

	if len(receipt.Response) > 0 {
		return savedAcknowledgment(receipt)
	}

	if err := service.submitter.Submit(ctx, receipt.WorkflowID, delivery.Input); err != nil {
		return nil, err
	}

	acknowledgment := &gatewayv1.DeliveryReceipt{
		ReceiptId: receipt.ID.String(), DeliveryId: delivery.ID.String(), EventId: delivery.EventID.String(),
		PayloadSha256: receipt.Hash, WorkflowId: receipt.WorkflowID,
		Disposition: gatewayv1.DeliveryDisposition_DELIVERY_DISPOSITION_DEFERRED,
		AcceptedAt:  timestamppb.New(service.now()),
	}

	encoded, err := proto.Marshal(acknowledgment)
	if err != nil {
		return nil, err
	}

	completed, err := service.repository.Complete(ctx, receipt.ID, encoded)
	if err != nil {
		return nil, err
	}

	return savedAcknowledgment(completed)
}

func NewReceipt(delivery Delivery) Receipt {
	return Receipt{
		ID: uuid.New(), DeliveryID: delivery.ID, Payload: delivery.Payload, Hash: delivery.Hash,
		WorkflowID: integration.WebhookWorkflowID(delivery.Input),
	}
}

func savedAcknowledgment(receipt Receipt) (*gatewayv1.DeliveryReceipt, error) {
	value := new(gatewayv1.DeliveryReceipt)
	if err := proto.Unmarshal(receipt.Response, value); err != nil {
		return nil, err
	}

	return value, nil
}
