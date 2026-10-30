package pagination_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCursorPageUsesTheLastVisibleRowAndReservesTheLookahead(t *testing.T) {
	rows := fixtures.PaginationRows()
	after := &fixtures.PageCursor{ID: 6}
	params := pagination.CursorParams[fixtures.PageCursor]{After: after, PerPage: 3}
	page, err := pagination.FetchCursorPage(t.Context(), params, pagination.CursorQuery[int, fixtures.PageCursor]{
		Fetch: func(ctx context.Context, actual pagination.CursorParams[fixtures.PageCursor]) ([]int, error) {
			assert.Equal(t, t.Context(), ctx)
			assert.Equal(t, params, actual)
			assert.Equal(t, 4, actual.Limit())

			return rows[:actual.Limit()], nil
		},
		Key: func(row int) fixtures.PageCursor { return fixtures.PageCursor{ID: row} },
	})
	require.NoError(t, err)
	assert.Equal(t, rows[:3], page.Items)
	cursor, err := pagination.DecodeCursor[fixtures.PageCursor](page.NextCursor)
	require.NoError(t, err)
	assert.Equal(t, &fixtures.PageCursor{ID: rows[2]}, cursor)

	mapped := pagination.MapCursor(page, strconv.Itoa)
	assert.Equal(t, []string{"5", "4", "3"}, mapped.Items)
	assert.Equal(t, page.NextCursor, mapped.NextCursor)
}

func TestCursorFinalPagesDoNotAdvertiseContinuation(t *testing.T) {
	for _, count := range []int{0, 2, 3} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			rows := fixtures.PaginationRows()[:count]
			page, err := pagination.FetchCursorPage(t.Context(),
				pagination.CursorParams[fixtures.PageCursor]{PerPage: 3},
				pagination.CursorQuery[int, fixtures.PageCursor]{
					Fetch: func(context.Context, pagination.CursorParams[fixtures.PageCursor]) ([]int, error) {
						return rows, nil
					},
					Key: func(row int) fixtures.PageCursor { return fixtures.PageCursor{ID: row} },
				})
			require.NoError(t, err)
			assert.Equal(t, rows, page.Items)
			assert.Empty(t, page.NextCursor)
		})
	}
}

func TestCursorLimitsDefaultAndRemainBounded(t *testing.T) {
	assert.Equal(t, 51, (pagination.CursorParams[fixtures.PageCursor]{}).Limit())
	assert.Equal(t, 101, (pagination.CursorParams[fixtures.PageCursor]{PerPage: 1000}).Limit())
}

func TestCursorRoundTripsAnOpaqueKey(t *testing.T) {
	key := fixtures.PageCursor{ID: 3}
	token, err := pagination.EncodeCursor(key)
	require.NoError(t, err)
	cursor, err := pagination.DecodeCursor[fixtures.PageCursor](token)
	require.NoError(t, err)
	assert.Equal(t, &key, cursor)
}

// Invalid keys must never become an unbounded or incorrect database continuation.
func TestCursorRejectsMalformedAndIncompleteKeys(t *testing.T) {
	for _, token := range []string{"", "%%%", "bm90LWpzb24", "e30", "bnVsbA"} {
		t.Run(token, func(t *testing.T) {
			_, err := pagination.DecodeCursor[fixtures.PageCursor](token)
			assert.ErrorIs(t, err, pagination.ErrInvalidCursor)
		})
	}
}
