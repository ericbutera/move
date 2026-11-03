package models_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestListRequestDefaultsAndValidatesSportAndCursor(t *testing.T) {
	t.Parallel()

	for _, limit := range []int{-1, 0, 101} {
		request, err := (models.ListRequest{Limit: limit}).Prepare()
		require.NoError(t, err)
		require.Equal(t, 11, request.FetchLimit())
		require.Nil(t, request.After())
	}

	_, err := (models.ListRequest{Sport: "not-a-sport"}).Prepare()
	require.ErrorIs(t, err, activity.ErrInvalidSport)

	for _, cursor := range []string{"bad", strings.Repeat("a", 513)} {
		_, err := (models.ListRequest{Cursor: cursor}).Prepare()
		require.ErrorIs(t, err, pagination.ErrInvalidCursor)
	}
}

func TestListCursorUsesIndexedPrecisionWithoutChangingReturnedTime(t *testing.T) {
	t.Parallel()

	instant := time.Date(2026, time.November, 3, 12, 0, 0, 123456789, time.UTC)
	rows := pageRows()
	rows[0].StartedAt = &instant
	request, err := (models.ListRequest{Limit: 1, Sport: models.SportFilter(activity.SportWalk)}).Prepare()
	require.NoError(t, err)
	page, err := models.NewActivityPage(request, rows)
	require.NoError(t, err)
	require.Equal(t, instant, *page.Activities[0].StartedAt)
	require.NotNil(t, page.NextCursor)

	next, err := (models.ListRequest{
		Limit: 1, Sport: models.SportFilter(activity.SportWalk), Cursor: *page.NextCursor,
	}).Prepare()
	require.NoError(t, err)
	require.Equal(t, rows[0].ID, next.After().ID)
	require.Equal(t, instant.Truncate(time.Microsecond), *next.After().StartedAt)

	next.Cursor = ""

	reset, err := next.Prepare()
	require.NoError(t, err)
	require.Nil(t, reset.After())
}

func TestListCursorKeepsUntimedActivitiesAndEmptyPages(t *testing.T) {
	t.Parallel()

	request, err := (models.ListRequest{Limit: 1}).Prepare()
	require.NoError(t, err)
	page, err := models.NewActivityPage(request, pageRows())
	require.NoError(t, err)
	require.NotNil(t, page.NextCursor)
	next, err := (models.ListRequest{Cursor: *page.NextCursor}).Prepare()
	require.NoError(t, err)
	require.Nil(t, next.After().StartedAt)

	empty, err := models.NewActivityPage(request, nil)
	require.NoError(t, err)
	require.NotNil(t, empty.Activities)
	require.Empty(t, empty.Activities)
	require.Nil(t, empty.NextCursor)
}

func pageRows() []activity.Saved {
	return []activity.Saved{{ID: uuid.New()}, {ID: uuid.New()}}
}

func TestListCursorRejectsAnotherSportBeforeSelection(t *testing.T) {
	t.Parallel()

	query, err := (models.ListRequest{Limit: 1, Sport: models.SportFilter(activity.SportWalk)}).Prepare()
	require.NoError(t, err)
	page, err := models.NewActivityPage(query, pageRows())
	require.NoError(t, err)
	require.NotNil(t, page.NextCursor)

	_, err = (models.ListRequest{Sport: models.SportFilter(activity.SportRun), Cursor: *page.NextCursor}).Prepare()
	require.ErrorIs(t, err, pagination.ErrInvalidCursor)
}
