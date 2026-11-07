package admin

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/stravaconnection"
	"github.com/ericbutera/move/internal/storage/ent/stravareceipt"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
)

func (repository *Repository) Connections(ctx context.Context, request models.AdminConnectionsRequest) (models.AdminConnectionsPage, error) {
	query := repository.client.StravaConnection.Query().Where(stravaconnection.AppIDEQ(repository.appID))

	if request.Q != "" {
		query.Where(stravaconnection.HasUserWith(user.Or(user.NameContainsFold(request.Q), user.EmailContainsFold(request.Q))))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return models.AdminConnectionsPage{}, err
	}

	rows, err := query.WithUser().Order(ent.Desc(stravaconnection.FieldConnectedAt), ent.Desc(stravaconnection.FieldID)).
		Offset(request.Offset()).Limit(request.PerPage).All(ctx)
	if err != nil {
		return models.AdminConnectionsPage{}, err
	}

	result := models.AdminConnectionsPage{Connections: make([]models.AdminConnection, 0, len(rows)), Pagination: models.NewPagination(request.PageRequest, total)}

	for _, row := range rows {
		result.Connections = append(result.Connections, models.AdminConnection{
			ID: row.ID, UserID: row.Edges.User.Pid, Name: row.Edges.User.Name, Email: row.Edges.User.Email,
			AthleteID: row.AthleteID, BackfillPending: row.BackfillPending, ConnectedAt: row.ConnectedAt,
		})
	}

	return result, nil
}

func (repository *Repository) Receipts(ctx context.Context, request models.AdminReceiptsRequest) (models.AdminReceiptsPage, error) {
	query := repository.client.StravaReceipt.Query().Where(stravareceipt.AppIDEQ(repository.appID))

	if request.UserID != uuid.Nil {
		query.Where(stravareceipt.UserPidEQ(request.UserID))
	}

	if request.Accepted != "" {
		if request.Accepted == "true" {
			query.Where(stravareceipt.ResponseNotNil())
		} else {
			query.Where(stravareceipt.ResponseIsNil())
		}
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return models.AdminReceiptsPage{}, err
	}
	// Never load original provider payloads into a list response.

	rows, err := query.Select(stravareceipt.FieldID, stravareceipt.FieldUserPid, stravareceipt.FieldDeliveryID,
		stravareceipt.FieldEventID, stravareceipt.FieldAppID, stravareceipt.FieldWorkflowID,
		stravareceipt.FieldPayloadSha256, stravareceipt.FieldResponse, stravareceipt.FieldCreatedAt).
		Order(ent.Desc(stravareceipt.FieldCreatedAt), ent.Desc(stravareceipt.FieldID)).
		Offset(request.Offset()).Limit(request.PerPage).All(ctx)
	if err != nil {
		return models.AdminReceiptsPage{}, err
	}

	result := models.AdminReceiptsPage{Receipts: make([]models.AdminReceipt, 0, len(rows)), Pagination: models.NewPagination(request.PageRequest, total)}

	for _, row := range rows {
		result.Receipts = append(result.Receipts, models.AdminReceipt{
			ID: row.ID, UserID: row.UserPid, DeliveryID: row.DeliveryID, EventID: row.EventID,
			AppID: row.AppID, WorkflowID: row.WorkflowID, PayloadSHA256: row.PayloadSha256,
			Accepted: len(row.Response) > 0, CreatedAt: row.CreatedAt,
		})
	}

	return result, nil
}
