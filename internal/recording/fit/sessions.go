package fit

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/mesgdef"
)

func (result *builder) sessions(sources []*mesgdef.Session) error {
	for _, source := range sources {
		result.Sessions = append(result.Sessions, nativeSession(source))
	}

	if len(sources) == 1 {
		result.Sessions[0].SampleCount = len(result.Samples)
		result.Sessions[0].LapCount = len(result.Laps)

		result.Sessions[0].EventCount = len(result.Events)
		for i := range result.Laps {
			result.boundLapSamples(&result.Laps[i], result.Sessions[0])
		}

		return nil
	}

	if err := validateSessionStarts(result.Sessions); err != nil {
		return err
	}

	if err := result.ownSessionSamples(); err != nil {
		return err
	}

	if err := result.ownSessionEvents(); err != nil {
		return err
	}

	if err := result.ownSessionLaps(); err != nil {
		return err
	}

	return recording.ValidateSessions(result.Recording)
}

func nativeSession(source *mesgdef.Session) activity.Session {
	profile := activity.Recording{}
	profile.SetType(activity.TypeFields{
		Vocabulary: activity.FormatFIT, Sport: source.Sport.String(), Subsport: source.SubSport.String(),
	})

	return activity.Session{
		NativeIndex:    optionalIndex(uint16(source.MessageIndex)),
		NativeFirstLap: optionalIndex(source.FirstLapIndex), NativeLapCount: optionalIndex(source.NumLaps),
		Sport: source.Sport.String(), Subsport: source.SubSport.String(),
		NormalizedSport: profile.Summary.Sport, Context: profile.Summary.Context, Assisted: profile.Summary.Assisted,
		StartedAt: recording.TimePointer(source.StartTime), EndedAt: summaryEnd(source.StartTime, source.TotalElapsedTime),
		NativeTimestamp: recording.TimePointer(source.Timestamp), Metrics: sessionMetrics(source),
	}
}

func (result *builder) ownSessionSamples() error {
	ranges, err := sessionRanges(result.Sessions, len(result.Samples),
		func(i int) *time.Time { return result.Samples[i].Time })
	if err != nil {
		return err
	}

	for i, owned := range ranges {
		session := &result.Sessions[i]
		session.FirstSample, session.SampleCount = owned.first, owned.count

		session.BoundsConflict = owned.conflict
		if owned.count > 0 {
			result.Samples[owned.first].Break = true
		}
	}

	return nil
}

func (result *builder) ownSessionEvents() error {
	ranges, err := sessionRanges(result.Sessions, len(result.Events),
		func(i int) *time.Time { return result.Events[i].Time })
	if err != nil {
		return err
	}

	for i, owned := range ranges {
		result.Sessions[i].FirstEvent, result.Sessions[i].EventCount = owned.first, owned.count
	}

	return nil
}

func (result *builder) ownSessionLaps() error {
	ranges, err := sessionRanges(result.Sessions, len(result.Laps),
		func(i int) *time.Time { return result.Laps[i].StartedAt })
	if err != nil {
		return err
	}

	for i, owned := range ranges {
		session := &result.Sessions[i]

		session.FirstLap, session.LapCount = owned.first, owned.count
		if session.NativeFirstLap != nil && session.NativeLapCount != nil {
			session.FirstLap, session.LapCount = *session.NativeFirstLap, *session.NativeLapCount
		}
	}

	if err := recording.ValidateSessions(result.Recording); err != nil {
		return err
	}

	for _, session := range result.Sessions {
		for i := session.FirstLap; i < session.FirstLap+session.LapCount; i++ {
			result.boundLapSamples(&result.Laps[i], session)
		}
	}

	return nil
}

func (result *builder) boundLapSamples(lap *activity.Lap, session activity.Session) {
	lap.FirstSample, lap.SampleCount = session.FirstSample, 0
	if lap.StartedAt == nil || lap.EndedAt == nil {
		return
	}

	for i := session.FirstSample; i < session.FirstSample+session.SampleCount; i++ {
		instant := result.Samples[i].Time
		if instant == nil || instant.Before(*lap.StartedAt) || instant.After(*lap.EndedAt) {
			continue
		}

		if lap.SampleCount == 0 {
			lap.FirstSample = i
		}

		lap.SampleCount = i - lap.FirstSample + 1
	}
}

func optionalIndex(value uint16) *int {
	if value == basetype.Uint16Invalid {
		return nil
	}

	return new(int(value))
}
