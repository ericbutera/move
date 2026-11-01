package ent

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent/stravareceipt"
	"github.com/google/uuid"
)

func (client *StravaReceiptClient) FindByDeliveryID(ctx context.Context, id uuid.UUID) (*StravaReceipt, error) {
	return client.Query().Where(stravareceipt.DeliveryIDEQ(id)).Only(ctx)
}

func (client *StravaReceiptClient) CreatePending(ctx context.Context, value StravaReceipt) (*StravaReceipt, error) {
	return client.Create().SetID(value.ID).SetDeliveryID(value.DeliveryID).SetEventID(value.EventID).
		SetAppID(value.AppID).SetUserPid(value.UserPid).SetPayload(value.Payload).
		SetPayloadSha256(value.PayloadSha256).SetWorkflowID(value.WorkflowID).Save(ctx)
}

func (client *StravaReceiptClient) SaveAcknowledgment(
	ctx context.Context, id uuid.UUID, response []byte,
) (*StravaReceipt, error) {
	_, err := client.Update().Where(stravareceipt.IDEQ(id), stravareceipt.ResponseIsNil()).SetResponse(response).Save(ctx)
	if err != nil {
		return nil, err
	}

	return client.Get(ctx, id)
}

func (client *StravaReceiptClient) CheckSchema(ctx context.Context) error {
	_, err := client.Query().Limit(1).IDs(ctx)

	return err
}
