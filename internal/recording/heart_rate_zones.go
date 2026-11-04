package recording

import (
	"strconv"
	"time"

	"github.com/ericbutera/move/internal/activity"
)

type ZoneDistribution struct {
	Zones                                  []activity.HeartRateZone
	ClassifiedSeconds, UnclassifiedSeconds float64
}

type zoneTimeline struct {
	first, latest *time.Time
	previous      *activity.Sample
	seconds       [5]float64
}

// HeartRateZones uses full same-instant frames, never chart points or summary averages.
// A forward interval under 120 seconds needs measured HR at both ends and no source break.
// Left-end HR assigns the interval; shares use classified time only.
func HeartRateZones(samples []activity.Sample, ceilings []int) (ZoneDistribution, error) {
	result := ZoneDistribution{Zones: []activity.HeartRateZone{}}
	if err := activity.ValidateZoneCeilings(ceilings); err != nil {
		return result, err
	}

	timeline := zoneTimeline{}
	for frame := range ObservationFrames(samples) {
		timeline.include(frame.Sample, ceilings)
	}

	for _, seconds := range timeline.seconds {
		result.ClassifiedSeconds += seconds
	}

	if timeline.first != nil {
		result.UnclassifiedSeconds = max(0, timeline.latest.Sub(*timeline.first).Seconds()-result.ClassifiedSeconds)
	}

	if result.ClassifiedSeconds == 0 {
		return result, nil
	}

	for index, seconds := range timeline.seconds {
		zone := activity.HeartRateZone{
			Zone: index + 1, Label: "Z" + strconv.Itoa(index+1),
			DurationSeconds: seconds, SharePercent: 100 * (seconds / result.ClassifiedSeconds),
		}
		if index > 0 {
			zone.LowerExclusiveBPM = new(float64(ceilings[index-1]))
		}

		if index < 4 {
			zone.UpperInclusiveBPM = new(float64(ceilings[index]))
		}

		result.Zones = append(result.Zones, zone)
	}

	return result, nil
}

func (timeline *zoneTimeline) include(point activity.Sample, ceilings []int) {
	previous := timeline.previous

	timeline.previous = &point
	if point.Time == nil {
		return
	}

	if timeline.latest == nil {
		timeline.first, timeline.latest = point.Time, point.Time

		return
	}

	if !point.Time.After(*timeline.latest) {
		return
	}

	seconds := point.Time.Sub(*timeline.latest).Seconds()
	connected := previous != nil && previous.Time != nil && previous.Time.Equal(*timeline.latest)

	timeline.latest = point.Time
	if !connected || seconds >= 120 || point.Break || len(ceilings) == 0 ||
		!positiveHeartRate(previous.HeartRate) || !positiveHeartRate(point.HeartRate) {
		return
	}

	zone := 0
	for zone < len(ceilings) && *previous.HeartRate > float64(ceilings[zone]) {
		zone++
	}

	timeline.seconds[zone] += seconds
}

func positiveHeartRate(value *float64) bool {
	return Nonnegative(value) != nil && *value > 0
}
