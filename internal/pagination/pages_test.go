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

func TestNumberedPageCountsAndFetchesTheSameFilteredRows(t *testing.T) {
	rows := fixtures.PaginationRows()
	filtered := rows[:3]
	params := pagination.New(2, 2)
	page, err := pagination.FetchPage(t.Context(), params, pagination.PageQuery[int]{
		Count: func(ctx context.Context) (int, error) {
			assert.Equal(t, t.Context(), ctx)

			return len(filtered), nil
		},
		Fetch: func(ctx context.Context, actual pagination.Params) ([]int, error) {
			assert.Equal(t, t.Context(), ctx)
			assert.Equal(t, params, actual)

			return filtered[actual.Offset():], nil
		},
	})
	require.NoError(t, err)
	assert.Equal(t, filtered[2:], page.Data)
	assert.Equal(t, pagination.Metadata{Page: 2, PerPage: 2, Total: 3, TotalPages: 2}, page.Metadata)

	mapped := pagination.Map(page, strconv.Itoa)
	assert.Equal(t, []string{"3"}, mapped.Data)
	assert.Equal(t, page.Metadata, mapped.Metadata)
}

func TestNumberedPaginationNormalizesDefaultsAndBounds(t *testing.T) {
	assert.Equal(t, pagination.Params{Page: 1, PerPage: 20}, pagination.New(0, 0))
	assert.Equal(t, pagination.Params{Page: 1, PerPage: 100}, pagination.New(-1, 1000))
}

func TestEmptyNumberedPageHasNoPagesAndMapsToAnEmptyArray(t *testing.T) {
	page, err := pagination.FetchPage(t.Context(), pagination.New(1, 20), pagination.PageQuery[int]{
		Count: func(context.Context) (int, error) { return 0, nil },
		Fetch: func(context.Context, pagination.Params) ([]int, error) { return nil, nil },
	})
	require.NoError(t, err)
	assert.Zero(t, page.Metadata.TotalPages)
	assert.Empty(t, page.Data)
	assert.Equal(t, []string{}, pagination.Map(page, strconv.Itoa).Data)
}
