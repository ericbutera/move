package segment_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestProgressWindowsSelectCalendarGrainAndNavigation(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ mode, grain, from, through, previous, next string }{
		{"all", "year", "", "", "", ""},
		{"year", "month", "2026-01-01", "2026-12-31", "2025-01-01", "2027-01-01"},
		{"six_months", "week", "2026-05-11", "2026-11-08", "2026-05-04", "2027-05-03"},
		{"month", "effort", "2026-11-01", "2026-11-30", "2026-10-01", "2026-12-01"},
		{"week", "effort", "2026-11-02", "2026-11-08", "2026-10-26", "2026-11-09"},
		{"day", "effort", "2026-11-08", "2026-11-08", "2026-11-07", "2026-11-09"},
	} {
		t.Run(test.mode, func(t *testing.T) {
			t.Parallel()

			window, err := segment.NewProgressWindow(test.mode, "2026-11-08", time.Time{})
			require.NoError(t, err)
			require.Equal(t, test.grain, window.Grain)
			require.Equal(t, test.from, window.FromDate)
			require.Equal(t, test.through, window.ThroughDate)
			require.Equal(t, test.previous, window.PreviousDate)
			require.Equal(t, test.next, window.NextDate)
		})
	}
}

func TestProgressWindowsHandleLeapDaysAndRejectInvalidInput(t *testing.T) {
	t.Parallel()

	window, err := segment.NewProgressWindow("month", "2024-02-29", time.Time{})
	require.NoError(t, err)
	require.Equal(t, "2024-02-29", window.ThroughDate)

	for _, test := range [][2]string{{"unknown", "2026-11-08"}, {"day", "2026-02-29"}, {"week", "invalid"}, {"year", "1800-01-01"}} {
		_, err = segment.NewProgressWindow(test[0], test[1], time.Time{})
		require.ErrorIs(t, err, segment.ErrInvalid)
	}

	window, err = segment.NewProgressWindow("", "", time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.Equal(t, "all", window.Range)
	require.Equal(t, "2026-11-08", window.Date)
}

func TestProgressNavigationStopsAtSupportedCalendarLimits(t *testing.T) {
	t.Parallel()

	first, err := segment.NewProgressWindow("year", "1900-01-01", time.Time{})
	require.NoError(t, err)
	require.Empty(t, first.PreviousDate)

	last, err := segment.NewProgressWindow("year", "9998-12-31", time.Time{})
	require.NoError(t, err)
	require.Empty(t, last.NextDate)
}
