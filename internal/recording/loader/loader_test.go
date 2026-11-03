package loader_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/loader"
	"github.com/stretchr/testify/require"
)

func TestUnsupportedFormatReturnsAnExplicitContentError(t *testing.T) {
	t.Parallel()

	_, err := loader.Samples(t.Context(), ".txt")
	require.ErrorIs(t, err, activity.ErrInvalidRecording)
}
