package activity_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestPlaybackCompletionRequiresAllMatchesAndViews(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		summary  activity.MatchingSummary
		complete bool
	}{
		{"unmatched", activity.MatchingSummary{}, false},
		{"empty", activity.MatchingSummary{MatchingComplete: true}, true},
		{"missing-view", activity.MatchingSummary{MatchingComplete: true, EffortCount: 2, ViewCount: 1}, false},
		{"complete", activity.MatchingSummary{MatchingComplete: true, EffortCount: 2, ViewCount: 2}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, test.complete, test.summary.PlaybackComplete())
		})
	}
}
