package pagination_test

import (
	"strconv"
	"testing"

	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestCursorPageContinuesFromTheLastVisibleRow(t *testing.T) {
	rows := fixtures.PaginationRows()
	page, _ := pagination.FetchCursorPage(t.Context(), pagination.CursorParams[fixtures.PageCursor]{PerPage: 3}, helpers.CursorQuery(rows))
	cursor, _ := pagination.EncodeCursor(fixtures.PageCursor{ID: rows[2]})
	assert.Equal(t, pagination.CursorPage[int]{Items: rows[:3], NextCursor: cursor}, page)
}

func TestCursorFinalPageHasNoContinuation(t *testing.T) {
	for _, count := range []int{0, 2, 3} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			rows := fixtures.PaginationRows()[:count]
			page, _ := pagination.FetchCursorPage(t.Context(), pagination.CursorParams[fixtures.PageCursor]{PerPage: 3}, helpers.CursorQuery(rows))
			assert.Equal(t, pagination.CursorPage[int]{Items: rows}, page)
		})
	}
}

func TestCursorLimitsIncludeOneLookaheadRow(t *testing.T) {
	assert.Equal(t, 51, (pagination.CursorParams[fixtures.PageCursor]{}).Limit())
}

func TestCursorLimitsCapTheRequestedPageSize(t *testing.T) {
	assert.Equal(t, 101, (pagination.CursorParams[fixtures.PageCursor]{PerPage: 1000}).Limit())
}

func TestCursorRoundTripsAnOpaqueKey(t *testing.T) {
	key := fixtures.PageCursor{ID: 3}
	token, _ := pagination.EncodeCursor(key)
	cursor, _ := pagination.DecodeCursor[fixtures.PageCursor](token)
	assert.Equal(t, &key, cursor)
}

func TestCursorMappingPreservesContinuation(t *testing.T) {
	page := pagination.CursorPage[int]{Items: []int{5, 4, 3}, NextCursor: "saved-continuation"}
	assert.Equal(t, pagination.CursorPage[string]{Items: []string{"5", "4", "3"}, NextCursor: page.NextCursor}, pagination.MapCursor(page, strconv.Itoa))
}
