package segment

import (
	"math"
	"time"

	"github.com/google/uuid"
)

const (
	ShortSplitCount      = 5
	DefaultSplitCount    = 10
	DetailedSplitCount   = 20
	TopSectionEfforts    = 3
	SplitTimingTolerance = 0.000001
)

func SupportedSplitCounts() [3]int {
	return [3]int{ShortSplitCount, DefaultSplitCount, DetailedSplitCount}
}

func ValidSplitCount(count int) bool {
	for _, supported := range SupportedSplitCounts() {
		if count == supported {
			return true
		}
	}

	return false
}

type EffortSplit struct {
	Count            int
	Section          int
	Seconds          float64
	DistanceMeters   float64
	AverageSpeed     float64
	AvailableSeconds *float64
}

type SplitEffort struct {
	ID               uuid.UUID  `json:"id"`
	ActivityID       uuid.UUID  `json:"activity_id"`
	RecordingID      uuid.UUID  `json:"-"`
	Title            string     `json:"title"`
	StartedAt        *time.Time `json:"started_at"`
	DurationSeconds  float64    `json:"duration_seconds"`
	AvailableSeconds *float64   `json:"available_seconds"`
}

type SplitAttempt struct {
	SplitEffort

	Count  int
	Splits []EffortSplit
}

type SplitBest struct {
	Effort   SplitEffort
	Split    EffortSplit
	Position int
}

type SplitPublication struct {
	Count              int
	Attempts           []SplitAttempt
	Bests              []SplitBest
	TheoreticalSeconds *float64
	ReferenceID        *uuid.UUID
}

// EffortSplits samples complete, continuous distance progress, before display reduction.
func EffortSplits(points []EffortPoint, distance float64) []EffortSplit {
	if !validSplitTrace(points) || !validSplitDistance(distance) {
		return []EffortSplit{}
	}

	times := splitBoundaryTimes(points)

	splits := make([]EffortSplit, 0, ShortSplitCount+DefaultSplitCount+DetailedSplitCount)
	for _, count := range SupportedSplitCounts() {
		stride := DetailedSplitCount / count
		for section := range count {
			seconds := times[(section+1)*stride] - times[section*stride]
			if !validDuration(seconds) {
				return []EffortSplit{}
			}

			length := distance / float64(count)
			splits = append(splits, EffortSplit{
				Count: count, Section: section + 1, Seconds: seconds,
				DistanceMeters: length, AverageSpeed: length / seconds,
			})
		}
	}

	return splits
}

func validSplitTrace(points []EffortPoint) bool {
	if len(points) < 2 || points[0].Progress != 0 || points[0].ElapsedSeconds != 0 || points[len(points)-1].Progress != 1 {
		return false
	}

	for index, point := range points {
		if math.IsNaN(point.Progress) || math.IsNaN(point.ElapsedSeconds) || math.IsInf(point.ElapsedSeconds, 0) || point.Progress < 0 || point.Progress > 1 {
			return false
		}

		if index > 0 && (point.Break || point.Progress < points[index-1].Progress || point.ElapsedSeconds <= points[index-1].ElapsedSeconds) {
			return false
		}
	}

	return true
}

func splitBoundaryTimes(points []EffortPoint) [DetailedSplitCount + 1]float64 {
	var times [DetailedSplitCount + 1]float64

	cursor := 1

	for boundary := 1; boundary < DetailedSplitCount; boundary++ {
		progress := float64(boundary) / DetailedSplitCount
		for points[cursor].Progress < progress {
			cursor++
		}

		before, after := points[cursor-1], points[cursor]
		fraction := (progress - before.Progress) / (after.Progress - before.Progress)
		times[boundary] = before.ElapsedSeconds + fraction*(after.ElapsedSeconds-before.ElapsedSeconds)
	}
	// The final boundary includes any stationary tail so splits conserve elapsed time.
	times[DetailedSplitCount] = points[len(points)-1].ElapsedSeconds

	return times
}

func validSplitDistance(meters float64) bool {
	return meters > 0 && !math.IsNaN(meters) && !math.IsInf(meters, 0)
}
