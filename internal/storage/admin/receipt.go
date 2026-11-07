package admin

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/stravareceipt"
	"github.com/google/uuid"
)

func receiptFields() []string {
	return []string{
		stravareceipt.FieldID, stravareceipt.FieldUserPid, stravareceipt.FieldDeliveryID,
		stravareceipt.FieldEventID, stravareceipt.FieldAppID, stravareceipt.FieldWorkflowID,
		stravareceipt.FieldPayloadSha256, stravareceipt.FieldResponse, stravareceipt.FieldCreatedAt,
	}
}

func receiptRecord(row *ent.StravaReceipt) models.AdminReceipt {
	return models.AdminReceipt{
		ID: row.ID, UserID: row.UserPid, DeliveryID: row.DeliveryID, EventID: row.EventID,
		AppID: row.AppID, WorkflowID: row.WorkflowID, PayloadSHA256: row.PayloadSha256,
		Accepted: len(row.Response) > 0, CreatedAt: row.CreatedAt,
	}
}

func (repository *Repository) Receipt(ctx context.Context, id uuid.UUID) (models.AdminReceipt, error) {
	row, err := repository.client.StravaReceipt.Query().Where(stravareceipt.IDEQ(id),
		stravareceipt.AppIDEQ(repository.appID)).Select(receiptFields()...).Only(ctx)
	if ent.IsNotFound(err) {
		return models.AdminReceipt{}, models.ErrAdminNotFound
	}

	if err != nil {
		return models.AdminReceipt{}, err
	}

	return receiptRecord(row), nil
}
