package temporal_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/core/temporal"
	"github.com/stretchr/testify/require"
)

func TestWorkerOptions(t *testing.T) {
	t.Parallel()

	options := temporal.WorkerOptions(15 * time.Second)

	require.Equal(t, 15*time.Second, options.WorkerStopTimeout)
	require.NotNil(t, options.SysInfoProvider)
	require.Same(t, options.SysInfoProvider, temporal.WorkerOptions(time.Second).SysInfoProvider)
}
