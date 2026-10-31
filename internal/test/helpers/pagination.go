package helpers

import (
	"context"

	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/test/fixtures"
)

func NumberedQuery(rows []int) pagination.PageQuery[int] {
	return pagination.PageQuery[int]{
		Count: func(context.Context) (int, error) { return len(rows), nil },
		Fetch: func(_ context.Context, params pagination.Params) ([]int, error) {
			start := min(params.Offset(), len(rows))

			return rows[start:min(start+params.PerPage, len(rows))], nil
		},
	}
}

func CursorQuery(rows []int) pagination.CursorQuery[int, fixtures.PageCursor] {
	return pagination.CursorQuery[int, fixtures.PageCursor]{
		Fetch: func(_ context.Context, params pagination.CursorParams[fixtures.PageCursor]) ([]int, error) {
			return rows[:min(params.Limit(), len(rows))], nil
		},
		Key: func(row int) fixtures.PageCursor { return fixtures.PageCursor{ID: row} },
	}
}
