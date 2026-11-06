package ingestion_test

import (
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
)

func TestQueuedReplacementRejectsBeforeReadingOriginals(t *testing.T) {
	t.Parallel()

	steps := ingestion.Activities{}
	err := steps.ApplySegmentReplacement(t.Context(), segment.Reference{})

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	require.True(t, failure.NonRetryable())
	require.Equal(t, "ImmutableSegment", failure.Type())
}
