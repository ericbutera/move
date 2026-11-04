package stravasync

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

// Service saves validated activity-change messages before starting their import workflow.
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
	ctx context.Context, incoming Message,
) (*stravav1.DeliveryReceipt, error) {
	if incoming.Metadata.GetOperation() == stravav1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY {
		if _, err := ActivityJSON(incoming); err != nil {
			return nil, err
		}
	}

	saved, err := service.repository.Find(ctx, incoming.ID)
	if err != nil {
		return nil, err
	}

	receipt, exists := saved.Get()
	if !exists {
		receipt, err = service.repository.Create(ctx, incoming)
		if err != nil {
			return nil, err
		}
	}

	if receipt.Hash != incoming.Hash || !bytes.Equal(receipt.Payload, incoming.Payload) {
		return nil, ErrCollision
	}

	if len(receipt.Response) > 0 {
		return savedAcknowledgment(receipt)
	}

	input := workflows.ImportInput{UserID: incoming.UserID, MessageID: incoming.ID}
	if err := service.submitter.Submit(ctx, receipt.WorkflowID, input); err != nil {
		return nil, err
	}

	acknowledgment := &stravav1.DeliveryReceipt{
		ReceiptId: receipt.ID.String(), DeliveryId: incoming.ID.String(), EventId: incoming.EventID.String(),
		PayloadSha256: receipt.Hash, WorkflowId: receipt.WorkflowID,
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

func NewReceipt(incoming Message) Receipt {
	return Receipt{
		ID: uuid.New(), UserID: incoming.UserID, MessageID: incoming.ID, Payload: incoming.Payload, Hash: incoming.Hash,
		WorkflowID: (workflows.ImportInput{UserID: incoming.UserID, MessageID: incoming.ID}).WorkflowID(),
	}
}

func savedAcknowledgment(receipt Receipt) (*stravav1.DeliveryReceipt, error) {
	value := new(stravav1.DeliveryReceipt)
	if err := proto.Unmarshal(receipt.Response, value); err != nil {
		return nil, err
	}

	return value, nil
}
