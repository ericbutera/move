package timestamp_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/stretchr/testify/require"
)

func TestTimestampPartsPreserveExactTimeAndMissingValues(t *testing.T) {
	t.Parallel()

	require.Nil(t, timestamp.RestoreTime(timestamp.Microseconds(nil), timestamp.Nanoseconds(nil)))

	for _, instant := range []time.Time{
		time.Date(2026, time.November, 4, 12, 0, 0, 123456789, time.UTC),
		time.Unix(-1, 999999999),
		time.Date(2026, time.November, 4, 7, 0, 0, 123000, time.FixedZone("EST", -5*60*60)),
	} {
		stored, remainder := timestamp.Microseconds(&instant), timestamp.Nanoseconds(&instant)
		require.Zero(t, stored.Nanosecond()%1000)
		require.GreaterOrEqual(t, remainder, 0)
		require.LessOrEqual(t, remainder, 999)
		require.True(t, instant.Equal(*timestamp.RestoreTime(stored, remainder)))
	}
}
