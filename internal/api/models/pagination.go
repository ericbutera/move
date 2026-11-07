package models

import (
	"strings"

	"github.com/ericbutera/move/internal/api/pagination"
)

// PageRequest is the shared numbered-list request.
type PageRequest struct {
	Page    int `query:"page"     default:"1"  minimum:"1" maximum:"100000"`
	PerPage int `query:"per_page" default:"20" minimum:"1" maximum:"100"`
}

func (request PageRequest) Prepare() (PageRequest, error) {
	if request.Page == 0 {
		request.Page = 1
	}

	if request.PerPage == 0 {
		request.PerPage = pagination.DefaultPageSize
	}

	if request.Page < 1 || request.Page > pagination.MaxPage || request.PerPage < 1 || request.PerPage > pagination.MaxPageSize {
		return request, pagination.ErrInvalidPage
	}

	return request, nil
}

func (request PageRequest) Offset() int { return (request.Page - 1) * request.PerPage }

// ListParams standardizes search and paging for ordinary lists.
type ListParams struct {
	PageRequest

	Q string `query:"q" maxLength:"255" doc:"Search the list."`
}

func (request ListParams) Prepare() (ListParams, error) {
	prepared, err := request.PageRequest.Prepare()

	request.PageRequest = prepared

	request.Q = strings.TrimSpace(request.Q)

	return request, err
}

// Pagination is embedded in numbered-list response bodies.
type Pagination struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func NewPagination(request PageRequest, total int) Pagination {
	return Pagination{
		Page: request.Page, PerPage: request.PerPage, Total: total,
		TotalPages: pagination.PageCount(total, request.PerPage),
	}
}
