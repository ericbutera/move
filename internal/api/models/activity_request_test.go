package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/stretchr/testify/require"
)

func TestActivityListUsesSharedNumberedParameters(t *testing.T) {
	t.Parallel()

	request, err := (models.ActivityListRequest{Q: " Ride ", Sport: "ride"}).Prepare()

	require.NoError(t, err)

	require.Equal(t, 1, request.Page)

	require.Equal(t, 20, request.PerPage)

	require.Equal(t, "Ride", request.Q)

	require.Zero(t, request.Offset())

	request.Page = 3

	require.Equal(t, 40, request.Offset())
}

func TestSharedPaginationRejectsInvalidBounds(t *testing.T) {
	t.Parallel()

	for _, request := range []models.PageRequest{{Page: -1}, {Page: 100001}, {PerPage: -1}, {PerPage: 101}} {
		_, err := request.Prepare()

		require.ErrorIs(t, err, pagination.ErrInvalidPage)
	}

	_, err := (models.ActivityListRequest{Sport: "flying"}).Prepare()

	require.ErrorIs(t, err, activity.ErrInvalidSport)
}

func TestNumberedResponsesPreserveRequestedEmptyPagesAndCounts(t *testing.T) {
	t.Parallel()

	request, err := (models.ActivityListRequest{Page: 2, PerPage: 10}).Prepare()

	require.NoError(t, err)

	page := models.NewActivityPage(request, nil, 21)

	require.NotNil(t, page.Activities)

	require.Equal(t, 2, page.Page)

	require.Equal(t, 10, page.PerPage)

	require.Equal(t, 21, page.Total)

	require.Equal(t, 3, page.TotalPages)

	empty := models.NewPagination(request.PageRequest, 0)

	require.Zero(t, empty.TotalPages)
}
