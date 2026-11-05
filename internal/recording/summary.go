// Package recording decodes retained recordings once into a shared typed representation.
package recording

import (
	"fmt"
	"math"
	"path"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activity"
)

// MaxSamples bounds decoded source rows.
const MaxSamples = 1_000_000

// New initializes the shared recording identity and output.
func New(source activity.Import) activity.Recording {
	return activity.Recording{
		Kind: activity.KindActivity, Source: source.Descriptor(),
	}
}

// Invalid describes content that cannot be imported.
func Invalid(reason string) error { return fmt.Errorf("%w: %s", activity.ErrInvalidRecording, reason) }

// Number retains finite values and missingness.
func Number(value *float64) *float64 {
	if value == nil || math.IsNaN(*value) || math.IsInf(*value, 0) {
		return nil
	}

	return value
}

// Nonnegative validates metrics that cannot be negative.
func Nonnegative(value *float64) *float64 {
	value = Number(value)

	if value != nil && *value < 0 {
		return nil
	}

	return value
}

// Coordinate validates a complete latitude/longitude pair.
func Coordinate(lat, lon *float64) (*float64, *float64) {
	lat, lon = Number(lat), Number(lon)

	if lat == nil || lon == nil || math.Abs(*lat) > 90 || math.Abs(*lon) > 180 {
		return nil, nil
	}

	return lat, lon
}

// ParseTime reads an instant and retains its supplied offset.
func ParseTime(value string, summary *activity.Summary) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, nil
	}

	instant, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, Invalid("invalid recorded timestamp")
	}

	_, offset := instant.Zone()

	if summary.UTCOffsetSeconds == nil {
		summary.UTCOffsetSeconds = &offset
	}

	instant = instant.UTC()

	return instant, nil
}

// Finish applies shared summary fallbacks and shared derivation rules.
func Finish(value *activity.Recording) error {
	if err := Prepare(value); err != nil {
		return err
	}

	Summarize(value)

	return nil
}

// Prepare validates observations and native details without deriving aggregate metrics.
func Prepare(recording *activity.Recording) error {
	if err := ValidateSessions(*recording); err != nil {
		return err
	}

	if len(recording.Samples) > MaxSamples {
		return Invalid("too many samples")
	}

	summary := &recording.Summary

	if summary.Sport == "" {
		summary.Sport = activity.SportUnknown
	}

	fillRecordedTimes(recording)

	if summary.StartedAt != nil && summary.EndedAt != nil && summary.EndedAt.Before(*summary.StartedAt) {
		return Invalid("end precedes start")
	}

	summary.Title = title(recording)

	return nil
}

// SetMetric fills a missing metric while preserving its origin.
func SetMetric(target **float64, value *float64, name, source string, metrics *activity.Metrics) {
	if *target == nil && value != nil {
		*target = value

		metrics.Provenance[name] = source
	}
}

// Summarize fills missing totals for offline fixture/export callers with the current policy.
// Live ingestion consumes the sample producer's persisted decisions through SummarizeProjected.
func Summarize(value *activity.Recording) {
	decisions := ProjectSamples(value.Samples)
	summarize(value, projectedTotals(value.Samples, decisions), decisions)
}

func summarize(recording *activity.Recording, totals sampleTotals, decisions []SampleDecision) {
	defer summarizeProjectedSignals(recording, decisions)

	summary := &recording.Summary

	metrics := &summary.Metrics

	if metrics.Provenance == nil {
		metrics.Provenance = map[string]string{}
	}

	summarizeLaps(recording)
	summarizeSessions(recording)

	if summary.StartedAt != nil && summary.EndedAt != nil {
		SetMetric(&metrics.Elapsed,
			new(summary.EndedAt.Sub(*summary.StartedAt).
				Seconds()),
			"elapsed",
			"sample-span",
			metrics)
	}

	distanceSource := "plausible-intervals"
	ascentSource, descentSource := "frame-positive-deltas", "frame-negative-deltas"

	if totals.hasDistance {
		SetMetric(&metrics.Distance, &totals.distance, "distance", distanceSource, metrics)
	}

	if totals.hasElevation {
		SetMetric(&metrics.Ascent, &totals.ascent, "ascent", ascentSource, metrics)
		SetMetric(&metrics.Descent, &totals.descent, "descent", descentSource, metrics)
	}
}

func haversine(a, b activity.Sample) float64 {
	radians := math.Pi / 180

	lat := (*b.Latitude - *a.Latitude) * radians

	lon := (*b.Longitude - *a.Longitude) * radians

	term := math.Pow(math.Sin(lat/2),
		2) + math.Cos(*a.Latitude*radians)*math.Cos(*b.Latitude*radians)*math.Pow(math.Sin(lon/2),
		2)

	return 6371008.8 * 2 * math.Asin(math.Sqrt(math.Min(1, term)))
}

// TimePointer preserves absent timestamps as null.
func TimePointer(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}

	return new(value.UTC())
}

func fillRecordedTimes(recording *activity.Recording) {
	if recording.Kind == activity.KindRoute {
		return
	}

	summary := &recording.Summary

	earliest, latest := SampleTimeBounds(recording.Samples)
	if summary.StartedAt == nil {
		summary.StartedAt = earliest
	}

	if summary.EndedAt == nil {
		summary.EndedAt = latest
	}
}

func title(recording *activity.Recording) string {
	summary := recording.Summary

	if name := strings.TrimSpace(summary.Title); name != "" {
		return name
	}

	name := path.Base(strings.ReplaceAll(recording.Source.OriginalFilename, "\\", "/"))

	if name != "." {
		if stem := strings.TrimSpace(strings.TrimSuffix(name, path.Ext(name))); stem != "" {
			return stem
		}
	}

	fallback := string(summary.Sport) + " activity"

	if summary.StartedAt != nil {
		fallback += " " + summary.StartedAt.Format("2006-01-02")
	}

	return fallback
}

// Complete summarizes a decoded recording for offline/export callers. Live imports
// call the same Summarize function in their separate Temporal output stage.
func Complete(value activity.Recording, err error) (activity.Recording, error) {
	if err != nil {
		return activity.Recording{}, err
	}

	Summarize(&value)

	return value, nil
}
