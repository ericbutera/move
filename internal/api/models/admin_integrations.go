package models

import (
	"time"

	"github.com/google/uuid"
)

type AdminConnectionsRequest struct {
	AdminPageRequest

	Q string `query:"q" maxLength:"255"`
}
type AdminConnection struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	AthleteID       int64     `json:"athlete_id"`
	BackfillPending bool      `json:"backfill_pending"`
	ConnectedAt     time.Time `json:"connected_at"`
}
type AdminConnectionsPage struct {
	Connections []AdminConnection `json:"connections"`
	Total       int               `json:"total"`
}
type AdminConnectionsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         AdminConnectionsPage
}
type AdminReceiptsRequest struct {
	AdminPageRequest

	UserID   uuid.UUID `query:"user_id"`
	Accepted string    `query:"accepted" enum:",true,false"`
}
type AdminReceipt struct {
	ID            uuid.UUID `json:"id"`
	UserID        uuid.UUID `json:"user_id"`
	DeliveryID    uuid.UUID `json:"delivery_id"`
	EventID       uuid.UUID `json:"event_id"`
	AppID         string    `json:"app_id"`
	WorkflowID    string    `json:"workflow_id"`
	PayloadSHA256 string    `json:"payload_sha256"`
	Accepted      bool      `json:"accepted"       doc:"Accepted for processing; this does not indicate a completed import."`
	CreatedAt     time.Time `json:"created_at"`
}
type AdminReceiptsPage struct {
	Receipts []AdminReceipt `json:"receipts"`
	Total    int            `json:"total"`
}
type AdminReceiptsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         AdminReceiptsPage
}
