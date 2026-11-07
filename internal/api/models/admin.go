package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrAdminNotFound = errors.New("admin record not found")

	ErrAdminSelfAccess = errors.New("you cannot disable your own account or remove your own administrator access")
)

type AdminPageRequest struct {
	Page    int `query:"page"     default:"1"  minimum:"1" maximum:"100000"`
	PerPage int `query:"per_page" default:"20" minimum:"1" maximum:"100"`
}

func (request AdminPageRequest) Offset() int { return (request.Page - 1) * request.PerPage }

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
	AdminPageRequest

	Q        string `query:"q"        maxLength:"255"`
	Disabled string `query:"disabled" enum:",true,false"`
}

type AdminUsersPage struct {
	Users []AdminUser `json:"users"`
	Total int         `json:"total"`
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
