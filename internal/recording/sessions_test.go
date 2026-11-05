package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func sessionRows() activity.Recording {
	return activity.Recording{
		Samples: make([]activity.Sample, 3), Laps: make([]activity.Lap, 2), Events: make([]activity.Event, 2),
		Sessions: []activity.Session{
			{SampleCount: 1, LapCount: 1, EventCount: 1},
			{FirstSample: 1, SampleCount: 2, FirstLap: 1, LapCount: 1, FirstEvent: 1, EventCount: 1},
		},
	}
}

func TestSessionsOwnDisjointCompleteSourceRanges(t *testing.T) {
	t.Parallel()

	value := sessionRows()
	require.NoError(t, recording.ValidateSessions(value))
	value.Sessions = nil
	require.NoError(t, recording.ValidateSessions(value))
	require.NoError(t, recording.ValidateSessions(activity.Recording{Sessions: []activity.Session{{}}}))
}

func TestSessionsRejectMissingOverlappingOrInvalidRanges(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(*activity.Session){
		"overlap":          func(s *activity.Session) { s.FirstSample = 0 },
		"gap":              func(s *activity.Session) { s.FirstSample = 2 },
		"missing samples":  func(s *activity.Session) { s.SampleCount = 1 },
		"too many samples": func(s *activity.Session) { s.SampleCount = 3 },
		"negative count":   func(s *activity.Session) { s.SampleCount = -1 },
		"missing laps":     func(s *activity.Session) { s.LapCount = 0 },
		"missing events":   func(s *activity.Session) { s.EventCount = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			value := sessionRows()
			change(&value.Sessions[1])
			require.ErrorIs(t, recording.ValidateSessions(value), activity.ErrInvalidRecording)
		})
	}
}
