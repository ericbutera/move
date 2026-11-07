package models

import "time"

type AdminFlagsRequest struct {
	AdminPageRequest

	Q string `query:"q" maxLength:"255"`
}
type AdminFlag struct {
	Key       string    `json:"key"`
	Enabled   bool      `json:"enabled"`
	UpdatedAt time.Time `json:"updated_at"`
}
type AdminFlagsPage struct {
	Flags []AdminFlag `json:"flags"`
	Total int         `json:"total"`
}
type AdminFlagsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         AdminFlagsPage
}
type AdminFlagRequest struct {
	Key  string `path:"key" minLength:"1" maxLength:"100"`
	Body struct {
		Enabled bool `json:"enabled"`
	}
}
type AdminFlagResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         AdminFlag
}
