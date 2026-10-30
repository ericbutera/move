package models

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/pagination"
)

// PageRequest is embedded by numbered data-grid endpoints alongside their typed filters.
type PageRequest struct {
	Page    int `query:"page"     default:"1"  minimum:"1" maximum:"2147483647" example:"2"`
	PerPage int `query:"per_page" default:"20" minimum:"1" maximum:"100"        example:"20"`
}

func (input PageRequest) Params() pagination.Params { return pagination.New(input.Page, input.PerPage) }

// CursorRequest is embedded by infinite-scroll endpoints alongside their typed filters.
type CursorRequest[K pagination.CursorKey] struct {
	Cursor  string `query:"cursor"   example:""   maxLength:"256" doc:"Omit on the first page."`
	PerPage int    `query:"per_page" example:"50" minimum:"1"     maximum:"100"                 default:"50"`
	after   *K
}

func (input *CursorRequest[K]) Resolve(_ huma.Context) []error {
	if input.Cursor == "" {
		input.after = nil

		return nil
	}

	after, err := pagination.DecodeCursor[K](input.Cursor)
	if err != nil {
		return []error{huma.Error400BadRequest("invalid cursor")}
	}

	input.after = after

	return nil
}

func (input *CursorRequest[K]) Params() pagination.CursorParams[K] {
	return pagination.CursorParams[K]{After: input.after, PerPage: input.PerPage}
}
