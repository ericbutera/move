package problem_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/ericbutera/move/internal/api/problem"
	"github.com/stretchr/testify/require"
)

func TestCanceledReadsAreNotReportedAsServerFailures(t *testing.T) {
	t.Parallel()

	result := problem.From(fmt.Errorf("read map: %w", context.Canceled))
	require.Equal(t, 499, result.Status)
	require.Equal(t, "Request canceled", result.Title)
	require.Empty(t, result.Errors)
}
