package activities

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
	"github.com/samber/mo"
)

type Repository struct{ client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }

func (repository *Repository) Find(ctx context.Context, id uuid.UUID) (mo.Option[Receipt], error) {
	row, err := repository.client.StravaReceipt.FindByDeliveryID(ctx, id)
	if ent.IsNotFound(err) {
		return mo.None[Receipt](), nil
	}

	if err != nil {
		return mo.None[Receipt](), err
	}

	return mo.Some(receipt(row)), nil
}

func (repository *Repository) Create(ctx context.Context, incoming Delivery) (Receipt, error) {
	if err := repository.CheckConnection(ctx, incoming); err != nil {
		return Receipt{}, err
	}

	pending := NewReceipt(incoming)

	row, err := repository.client.StravaReceipt.CreatePending(ctx, ent.StravaReceipt{
		ID: pending.ID, DeliveryID: incoming.ID, EventID: incoming.EventID,
		AppID: incoming.Context.GetBinding().GetAppId(), UserPid: incoming.UserID,
		Payload: pending.Bytes, PayloadSha256: pending.Hash, WorkflowID: pending.WorkflowID,
	})
	if ent.IsConstraintError(err) {
		existing, lookupErr := repository.Find(ctx, incoming.ID)
		if lookupErr != nil {
			return Receipt{}, lookupErr
		}

		if value, found := existing.Get(); found {
			return value, nil
		}
	}

	if err != nil {
		return Receipt{}, err
	}

	return receipt(row), nil
}

func (repository *Repository) Acknowledge(ctx context.Context, id uuid.UUID, response []byte) (Receipt, error) {
	row, err := repository.client.StravaReceipt.SaveAcknowledgment(ctx, id, response)
	if err != nil {
		return Receipt{}, err
	}

	return receipt(row), nil
}

func receipt(row *ent.StravaReceipt) Receipt {
	return Receipt{
		ID: row.ID, UserID: row.UserPid, DeliveryID: row.DeliveryID, Bytes: row.Payload,
		Hash: row.PayloadSha256, WorkflowID: row.WorkflowID, Response: row.Response,
	}
}

// CheckConnection rejects deliveries for disabled users, disconnected accounts and replaced connections.
func (repository *Repository) CheckConnection(ctx context.Context, incoming Delivery) error {
	binding := incoming.Context.GetBinding()

	row, err := repository.client.StravaConnection.FindForEnabledUser(ctx, binding.GetAppId(), incoming.UserID)
	if ent.IsNotFound(err) {
		return ErrForbidden
	}

	if err != nil {
		return err
	}

	if !row.Enabled || row.LinkID != incoming.LinkID || row.ConnectionID != incoming.ConnectionID ||
		row.AthleteID != binding.GetAthleteId() || row.Generation != binding.GetConnectionGeneration() {
		return ErrConnection
	}

	return nil
}

func (repository *Repository) Ready(ctx context.Context) error {
	if err := repository.client.StravaReceipt.CheckSchema(ctx); err != nil {
		return err
	}

	return repository.client.StravaConnection.CheckSchema(ctx)
}
