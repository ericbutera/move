package auth

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTokenAuthorization(t *testing.T) {
	t.Parallel()
	require.True(t, Token("").Authorized(""))

	for _, value := range []string{"Bearer secret", "secret"} {
		require.True(t, Token("secret").Authorized(value))
	}

	for _, value := range []string{"", "Bearer other", "bearer secret", "Bearer secret "} {
		require.False(t, Token("secret").Authorized(value))
	}
}
