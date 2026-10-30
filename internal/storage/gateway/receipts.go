// Package gateway persists consumer receipts and validates established connection bindings.
package gateway

import (
	"context"

	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/gatewayreceipt"
	"github.com/google/uuid"
	"github.com/samber/mo"
)

type Repository struct{ client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }

func (repository *Repository) Find(ctx context.Context, id uuid.UUID) (mo.Option[consumer.Receipt], error) {
	row, err := repository.client.GatewayReceipt.Query().Where(gatewayreceipt.DeliveryIDEQ(id)).Only(ctx)
	if ent.IsNotFound(err) {
		return mo.None[consumer.Receipt](), nil
	}

	if err != nil {
		return mo.None[consumer.Receipt](), err
	}

	return mo.Some(receipt(row)), nil
}

func (repository *Repository) Create(ctx context.Context, delivery consumer.Delivery) (consumer.Receipt, error) {
	if err := repository.binding(ctx, delivery); err != nil {
		return consumer.Receipt{}, err
	}

	pending := consumer.NewReceipt(delivery)

	row, err := repository.client.GatewayReceipt.Create().
		SetID(pending.ID).SetDeliveryID(delivery.ID).SetEventID(delivery.EventID).
		SetAppID(delivery.Message.GetBinding().GetAppId()).SetOwnerPid(delivery.OwnerID).
		SetPayload(pending.Payload).SetPayloadSha256(pending.Hash).SetWorkflowID(pending.WorkflowID).Save(ctx)
	if ent.IsConstraintError(err) {
		existing, lookupErr := repository.Find(ctx, delivery.ID)
		if lookupErr != nil {
			return consumer.Receipt{}, lookupErr
		}

		if value, found := existing.Get(); found {
			return value, nil
		}
	}

	if err != nil {
		return consumer.Receipt{}, err
	}

	return receipt(row), nil
}

func (repository *Repository) Complete(ctx context.Context, id uuid.UUID, response []byte) (consumer.Receipt, error) {
	_, err := repository.client.GatewayReceipt.Update().
		Where(gatewayreceipt.IDEQ(id), gatewayreceipt.ResponseIsNil()).SetResponse(response).Save(ctx)
	if err != nil {
		return consumer.Receipt{}, err
	}

	row, err := repository.client.GatewayReceipt.Get(ctx, id)
	if err != nil {
		return consumer.Receipt{}, err
	}

	return receipt(row), nil
}

func receipt(row *ent.GatewayReceipt) consumer.Receipt {
	return consumer.Receipt{
		ID: row.ID, DeliveryID: row.DeliveryID, Payload: row.Payload,
		Hash: row.PayloadSha256, WorkflowID: row.WorkflowID, Response: row.Response,
	}
}
