package stravasync

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/stravareceipt"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
	"github.com/samber/mo"
)

type Repository struct{ client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }

func (repository *Repository) Find(ctx context.Context, id uuid.UUID) (mo.Option[Receipt], error) {
	row, err := repository.client.StravaReceipt.Query().Where(stravareceipt.DeliveryIDEQ(id)).Only(ctx)
	if ent.IsNotFound(err) {
		return mo.None[Receipt](), nil
	}

	if err != nil {
		return mo.None[Receipt](), err
	}

	return mo.Some(receipt(row)), nil
}

func (repository *Repository) Create(ctx context.Context, incoming Message) (Receipt, error) {
	if err := repository.checkOwner(ctx, incoming); err != nil {
		return Receipt{}, err
	}

	pending := NewReceipt(incoming)

	row, err := repository.client.StravaReceipt.Create().
		SetID(pending.ID).SetDeliveryID(incoming.ID).SetEventID(incoming.EventID).
		SetAppID(incoming.Metadata.GetBinding().GetAppId()).SetUserPid(incoming.UserID).
		SetPayload(pending.Payload).SetPayloadSha256(pending.Hash).SetWorkflowID(pending.WorkflowID).Save(ctx)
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
	_, err := repository.client.StravaReceipt.Update().
		Where(stravareceipt.IDEQ(id), stravareceipt.ResponseIsNil()).SetResponse(response).Save(ctx)
	if err != nil {
		return Receipt{}, err
	}

	row, err := repository.client.StravaReceipt.Get(ctx, id)
	if err != nil {
		return Receipt{}, err
	}

	return receipt(row), nil
}

func receipt(row *ent.StravaReceipt) Receipt {
	return Receipt{
		ID: row.ID, UserID: row.UserPid, MessageID: row.DeliveryID, Payload: row.Payload,
		Hash: row.PayloadSha256, WorkflowID: row.WorkflowID, Response: row.Response,
	}
}

// checkOwner validates the recipient user; the authenticated gateway owns the Strava link.
func (repository *Repository) checkOwner(ctx context.Context, incoming Message) error {
	exists, err := repository.client.User.Query().Where(user.PidEQ(incoming.UserID), user.DisabledEQ(false)).Exist(ctx)
	if err != nil {
		return err
	}

	if !exists {
		return ErrForbidden
	}

	return nil
}

func (repository *Repository) Ready(ctx context.Context) error {
	_, receiptErr := repository.client.StravaReceipt.Query().Limit(1).IDs(ctx)
	if receiptErr != nil {
		return receiptErr
	}

	_, connectionErr := repository.client.StravaConnection.Query().Limit(1).IDs(ctx)

	return connectionErr
}
