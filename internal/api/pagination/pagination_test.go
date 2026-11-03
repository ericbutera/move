package pagination_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/stretchr/testify/require"
)

func TestCursorRoundTripAndInvalidInputs(t *testing.T) {
	t.Parallel()

	position := struct {
		ID string `json:"id"`
	}{ID: "indexed-row"}
	encoded, err := pagination.EncodeCursor(position)
	require.NoError(t, err)

	var decoded struct {
		ID string `json:"id"`
	}
	require.NoError(t, pagination.DecodeCursor(encoded, &decoded))
	require.Equal(t, position, decoded)

	for _, value := range []string{"bad", strings.Repeat("a", 513)} {
		require.ErrorIs(t, pagination.DecodeCursor(value, &decoded), pagination.ErrInvalidCursor)
	}
}

func TestSharedLimitsAndLookaheadWindow(t *testing.T) {
	t.Parallel()

	require.Equal(t, 10, pagination.Limit(0, 10))
	require.Equal(t, 25, pagination.Limit(101, 25))
	require.Equal(t, 100, pagination.Limit(100, 25))

	visible, last := pagination.Window([]int{1, 2, 3}, 2)
	require.Equal(t, []int{1, 2}, visible)
	require.Equal(t, 2, *last)
	visible, last = pagination.Window([]int{1, 2}, 2)
	require.Len(t, visible, 2)
	require.Nil(t, last)
	visible, last = pagination.Window[int](nil, 2)
	require.NotNil(t, visible)
	require.Empty(t, visible)
	require.Nil(t, last)
}
