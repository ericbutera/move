package fit

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/mesgdef"
)

// Single-session FIT owns every native row, including untimed observations.
// Actual multisession input stays rejected until its partition and parent outputs are implemented.
func (result *builder) session(source *mesgdef.Session) {
	result.Sessions = []activity.Session{{
		NativeIndex:    optionalIndex(uint16(source.MessageIndex)),
		NativeFirstLap: optionalIndex(source.FirstLapIndex), NativeLapCount: optionalIndex(source.NumLaps),
		Sport: source.Sport.String(), Subsport: source.SubSport.String(),
		StartedAt: recording.TimePointer(source.StartTime), EndedAt: summaryEnd(source.StartTime, source.TotalElapsedTime),
		NativeTimestamp: recording.TimePointer(source.Timestamp),
		SampleCount:     len(result.Samples), LapCount: len(result.Laps), EventCount: len(result.Events),
		Metrics: sessionMetrics(source),
	}}
}

func optionalIndex(value uint16) *int {
	if value == basetype.Uint16Invalid {
		return nil
	}

	return new(int(value))
}
