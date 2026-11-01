package activities

import (
	"bytes"
	"context"
	"time"

	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Service saves validated activity deliveries before starting their import workflow.
type Service struct {
	repository ReceiptRepository
	submitter  WorkflowSubmitter
	now        func() time.Time
}

func NewService(
	repository ReceiptRepository, submitter WorkflowSubmitter, now func() time.Time,
) *Service {
	return &Service{repository: repository, submitter: submitter, now: now}
}

func (service *Service) Accept(
	ctx context.Context, incoming Delivery,
) (*stravav1.ActivityDeliveryReceipt, error) {
	receipt, err := service.reserveDelivery(ctx, incoming)
	if err != nil {
		return nil, err
	}

	if len(receipt.Response) > 0 {
		return savedAcknowledgment(receipt)
	}

	input := workflows.ImportInput{
		UserID: incoming.UserID, DeliveryID: incoming.ID, ImportID: receipt.ID,
		ActivityID: incoming.ActivityID, ActivityFile: incoming.Files.GetActivity(),
	}
	if err := service.submitter.Submit(ctx, receipt.WorkflowID, input); err != nil {
		return nil, err
	}

	acknowledgment := &stravav1.ActivityDeliveryReceipt{
		ReceiptId: receipt.ID.String(), DeliveryId: incoming.ID.String(), EventId: incoming.EventID.String(),
		WorkflowId:  receipt.WorkflowID,
		Disposition: stravav1.DeliveryDisposition_DELIVERY_DISPOSITION_ACCEPTED,
		AcceptedAt:  timestamppb.New(service.now()),
	}

	encoded, err := proto.Marshal(acknowledgment)
	if err != nil {
		return nil, err
	}

	completed, err := service.repository.Acknowledge(ctx, receipt.ID, encoded)
	if err != nil {
		return nil, err
	}

	return savedAcknowledgment(completed)
}

// reserveDelivery checks eligibility once before new work; completed redelivery only reads its acknowledgment.
func (service *Service) reserveDelivery(ctx context.Context, incoming Delivery) (Receipt, error) {
	saved, err := service.repository.Find(ctx, incoming.ID)
	if err != nil {
		return Receipt{}, err
	}

	receipt, exists := saved.Get()
	if exists {
		if receipt.Hash != incoming.Hash || !bytes.Equal(receipt.Bytes, incoming.Bytes) {
			return Receipt{}, ErrCollision
		}

		if len(receipt.Response) > 0 {
			return receipt, nil
		}
	}

	if _, err := ActivityJSONFile(incoming); err != nil {
		return Receipt{}, err
	}

	if err := service.repository.CheckConnection(ctx, incoming); err != nil {
		return Receipt{}, err
	}

	if exists {
		return receipt, nil
	}

	receipt, err = service.repository.Create(ctx, incoming)
	if err != nil {
		return Receipt{}, err
	}

	if receipt.Hash != incoming.Hash || !bytes.Equal(receipt.Bytes, incoming.Bytes) {
		return Receipt{}, ErrCollision
	}

	return receipt, nil
}

func NewReceipt(incoming Delivery) Receipt {
	return Receipt{
		ID: uuid.New(), UserID: incoming.UserID, DeliveryID: incoming.ID, Bytes: incoming.Bytes, Hash: incoming.Hash,
		WorkflowID: (workflows.ImportInput{UserID: incoming.UserID, DeliveryID: incoming.ID}).WorkflowID(),
	}
}

func savedAcknowledgment(receipt Receipt) (*stravav1.ActivityDeliveryReceipt, error) {
	value := new(stravav1.ActivityDeliveryReceipt)
	if err := proto.Unmarshal(receipt.Response, value); err != nil {
		return nil, err
	}

	return value, nil
}
