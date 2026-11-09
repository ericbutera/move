package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrAdminNotFound         = errors.New("admin record not found")
	ErrAdminSegmentSelection = errors.New("choose between 1 and 1000 distinct saved segments")

	ErrAdminSelfAccess         = errors.New("you cannot disable your own account or remove your own administrator access")
	ErrAdminReceiptState       = errors.New("the import is no longer failed or has already been rerun; refresh its status")
	ErrAdminReceiptUnavailable = errors.New("integration processing is temporarily unavailable")
)

type AdminRecordRequest struct {
	ID uuid.UUID `path:"id"`
}

type AdminUser struct {
	ID        uuid.UUID `json:"id"`
	UserID    int       `json:"user_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	IsAdmin   bool      `json:"is_admin"`
	Disabled  bool      `json:"disabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type AdminUsersRequest struct {
	ListParams

	Disabled string `query:"disabled" enum:",true,false"`
}

type AdminUsersPage struct {
	Pagination

	Users []AdminUser `json:"users"`
}
type AdminUsersResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         AdminUsersPage
}
type AdminUserResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         AdminUser
}
type AdminUserPatch struct {
	IsAdmin  bool `json:"is_admin"`
	Disabled bool `json:"disabled"`
}
type AdminUpdateUserRequest struct {
	AdminRecordRequest

	Body AdminUserPatch
}
type AdminNoContentResponse struct {
	CacheControl string `header:"Cache-Control"`
}
