package activity_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestListRequestDefaultsAndValidatesSportAndCursor(t *testing.T) {
	t.Parallel()

	for _, limit := range []int{-1, 0, 101} {
		request, err := (activity.PageRequest{Limit: limit}).Prepare()
		require.NoError(t, err)
		require.Equal(t, 11, request.FetchLimit())
		require.Nil(t, request.After())
	}

	_, err := (activity.PageRequest{Sport: "not-a-sport"}).Prepare()
	require.ErrorIs(t, err, activity.ErrInvalidSport)

	for _, cursor := range []string{"bad", strings.Repeat("a", 513)} {
		_, err := (activity.PageRequest{Cursor: cursor}).Prepare()
		require.ErrorIs(t, err, activity.ErrInvalidCursor)
	}
}

func TestListCursorUsesIndexedPrecisionWithoutChangingReturnedTime(t *testing.T) {
	t.Parallel()

	instant := time.Date(2026, time.November, 3, 12, 0, 0, 123456789, time.UTC)
	rows := pageRows()
	rows[0].StartedAt = &instant
	request, err := (activity.PageRequest{Limit: 1, Sport: activity.SportWalk}).Prepare()
	require.NoError(t, err)
	page, err := request.Page(rows)
	require.NoError(t, err)
	require.Equal(t, instant, *page.Activities[0].StartedAt)
	require.NotNil(t, page.NextCursor)

	next, err := (activity.PageRequest{Limit: 1, Sport: activity.SportWalk, Cursor: *page.NextCursor}).Prepare()
	require.NoError(t, err)
	require.Equal(t, rows[0].ID, next.After().ID)
	require.Equal(t, instant.Truncate(time.Microsecond), *next.After().StartedAt)
}

func TestListCursorKeepsUntimedActivitiesAndEmptyPages(t *testing.T) {
	t.Parallel()

	request, err := (activity.PageRequest{Limit: 1}).Prepare()
	require.NoError(t, err)
	page, err := request.Page(pageRows())
	require.NoError(t, err)
	require.NotNil(t, page.NextCursor)
	next, err := (activity.PageRequest{Cursor: *page.NextCursor}).Prepare()
	require.NoError(t, err)
	require.Nil(t, next.After().StartedAt)

	empty, err := request.Page(nil)
	require.NoError(t, err)
	require.NotNil(t, empty.Activities)
	require.Empty(t, empty.Activities)
	require.Nil(t, empty.NextCursor)
}
