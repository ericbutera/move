package pagination_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/stretchr/testify/require"
)

func TestContinuationBindsProviderTokenToPageAndScope(t *testing.T) {
	t.Parallel()

	token := []byte(strings.Repeat("native-token", 300))
	encoded, err := pagination.EncodeContinuation(token, "move:20:filters", 2)
	require.NoError(t, err)

	decoded, err := pagination.DecodeContinuation(encoded, "move:20:filters", 2)
	require.NoError(t, err)
	require.Equal(t, token, decoded)

	for _, scope := range []string{"other:20:filters", "move:50:filters", "move:20:changed"} {
		_, err := pagination.DecodeContinuation(encoded, scope, 2)
		require.ErrorIs(t, err, pagination.ErrInvalidCursor)
	}

	_, err = pagination.DecodeContinuation(encoded, "move:20:filters", 3)
	require.ErrorIs(t, err, pagination.ErrInvalidCursor)
}

func TestContinuationRejectsInvalidOrOversizedTokens(t *testing.T) {
	t.Parallel()

	for _, encoded := range []string{"", "!", strings.Repeat("a", 32769)} {
		_, err := pagination.DecodeContinuation(encoded, "scope", 2)
		require.ErrorIs(t, err, pagination.ErrInvalidCursor)
	}

	_, err := pagination.EncodeContinuation(make([]byte, 16385), "scope", 2)
	require.ErrorIs(t, err, pagination.ErrInvalidCursor)

	empty, err := pagination.DecodeContinuation("", "scope", 1)
	require.NoError(t, err)
	require.Empty(t, empty)
}
