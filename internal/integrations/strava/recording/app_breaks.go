package recording

import (
	"slices"
	"time"

	"github.com/ericbutera/move/internal/activity"
)

func markAppBreaks(samples []activity.Sample, events []activity.Event) {
	markers := make([]time.Time, 0, len(events))
	for _, event := range events {
		markers = append(markers, *event.Time)
	}

	slices.SortFunc(markers, time.Time.Compare)

	for index := range samples {
		sample := &samples[index]

		sample.Break = index == 0
		if index == 0 || !sample.Time.After(*samples[index-1].Time) {
			continue
		}

		previous := *samples[index-1].Time
		next, _ := slices.BinarySearchFunc(markers, previous, time.Time.Compare)

		if next < len(markers) && !markers[next].After(*sample.Time) {
			sample.Break = true
		}
	}
}
