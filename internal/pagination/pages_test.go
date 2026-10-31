package pagination_test

import (
	"strconv"
	"testing"

	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestNumberedPageReturnsFilteredRowsAndTheirTotal(t *testing.T) {
	rows := fixtures.PaginationRows()[:3]
	page, _ := pagination.FetchPage(t.Context(), pagination.New(2, 2), helpers.NumberedQuery(rows))
	assert.Equal(t, pagination.Page[int]{
		Data: rows[2:], Metadata: pagination.Metadata{Page: 2, PerPage: 2, Total: 3, TotalPages: 2},
	}, page)
}

func TestNumberedPageMappingPreservesPagination(t *testing.T) {
	page := pagination.Page[int]{Data: []int{3}, Metadata: pagination.Metadata{Page: 2, PerPage: 2, Total: 3, TotalPages: 2}}
	mapped := pagination.Map(page, strconv.Itoa)
	assert.Equal(t, pagination.Page[string]{Data: []string{"3"}, Metadata: page.Metadata}, mapped)
}

func TestNumberedPaginationSuppliesDefaultBounds(t *testing.T) {
	assert.Equal(t, pagination.Params{Page: 1, PerPage: 20}, pagination.New(0, 0))
}

func TestNumberedPaginationCapsTheRequestedPageSize(t *testing.T) {
	assert.Equal(t, pagination.Params{Page: 1, PerPage: 100}, pagination.New(-1, 1000))
}

func TestEmptyNumberedPageMapsToAnEmptyArray(t *testing.T) {
	page, _ := pagination.FetchPage(t.Context(), pagination.New(1, 20), helpers.NumberedQuery(nil))
	assert.Equal(t, []string{}, pagination.Map(page, strconv.Itoa).Data)
}
