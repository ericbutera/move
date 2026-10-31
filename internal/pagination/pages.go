// Package pagination provides bounded numbered and cursor pages.
package pagination

import "context"

const (
	DefaultPage    = 1
	DefaultPerPage = 20
	MaxPerPage     = 100
)

type Params struct {
	Page    int
	PerPage int
}

func New(page, perPage int) Params {
	return Params{Page: max(DefaultPage, page), PerPage: pageSize(perPage, DefaultPerPage)}
}

func pageSize(size, fallback int) int {
	if size < 1 {
		size = fallback
	}

	return min(size, MaxPerPage)
}

func (params Params) Offset() int { return (params.Page - 1) * params.PerPage }

type Metadata struct {
	Page       int `json:"page"        example:"2"`
	PerPage    int `json:"per_page"    example:"20"`
	Total      int `json:"total"       example:"42"`
	TotalPages int `json:"total_pages" example:"3"`
}

type Page[T any] struct {
	Data     []T      `json:"data"     nullable:"false"`
	Metadata Metadata `json:"metadata"`
}

// PageQuery captures the same user scope and typed filters for count and fetch.
type PageQuery[T any] struct {
	Count func(context.Context) (int, error)
	Fetch func(context.Context, Params) ([]T, error)
}

func FetchPage[T any](ctx context.Context, params Params, query PageQuery[T]) (Page[T], error) {
	params = New(params.Page, params.PerPage)

	total, err := query.Count(ctx)
	if err != nil {
		return Page[T]{}, err
	}

	data, err := query.Fetch(ctx, params)
	if err != nil {
		return Page[T]{}, err
	}

	total = max(0, total)

	totalPages := total / params.PerPage
	if total%params.PerPage != 0 {
		totalPages++
	}

	return Page[T]{
		Data:     data,
		Metadata: Metadata{Page: params.Page, PerPage: params.PerPage, Total: total, TotalPages: totalPages},
	}, nil
}

func Map[T, U any](page Page[T], mapper func(T) U) Page[U] {
	data := make([]U, 0, len(page.Data))
	for _, item := range page.Data {
		data = append(data, mapper(item))
	}

	return Page[U]{Data: data, Metadata: page.Metadata}
}
