package recordings

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// identify keeps activity identity separate from parsed-output identity.
// The activity ID is stable for an owner's original source SHA; the recording ID
// derives from that activity ID and a checksum of the normalized header and
// ordered sample/lap/event rows. Repeating identical inputs reuses both IDs.
// The normalized checksum is separate from the SHA of the uploaded file bytes.
func identify(value activity.Recording) (activity.Reference, error) {
	// This transient serialization defines the checksum; it is never persisted as a JSON recording.
	samples, laps, events := value.Samples, value.Laps, value.Events
	value.Samples, value.Laps, value.Events = nil, nil, nil
	value.Summary.Metrics.Provenance = canonicalProvenance(value.Summary.Metrics.Provenance)
	hashState := sha256.New()
	encoder := json.NewEncoder(hashState)

	// Source metadata, including OriginalFilename, currently participates in the
	// header checksum. A renamed upload can therefore create another output for
	// the same source bytes; the lineage document tracks this deduplication gap.
	if err := encoder.Encode(struct {
		Header  activity.Recording `json:"header"`
		Samples int                `json:"samples"`
		Laps    int                `json:"laps"`
		Events  int                `json:"events"`
	}{value, len(samples), len(laps), len(events)}); err != nil {
		return activity.Reference{}, err
	}

	for _, sample := range samples {
		if err := encoder.Encode(sample); err != nil {
			return activity.Reference{}, err
		}
	}

	for _, lap := range laps {
		lap.Metrics.Provenance = canonicalProvenance(lap.Metrics.Provenance)

		if err := encoder.Encode(lap); err != nil {
			return activity.Reference{}, err
		}
	}

	for _, event := range events {
		if err := encoder.Encode(event); err != nil {
			return activity.Reference{}, err
		}
	}

	hash := hex.EncodeToString(hashState.Sum(nil))
	id := activity.ID(value.Source.UserID, value.Source.SHA256)

	return activity.Reference{
		ID: id, UserID: value.Source.UserID,
		RecordingID: uuid.NewSHA1(id, []byte(hash)), SHA256: hash,
		SchemaVersion: value.SchemaVersion, ParserVersion: value.ParserVersion,
	}, nil
}

// canonicalProvenance gives absent metric origins one representation in the
// checksum, matching the null origins restored from SQL on a later read.
func canonicalProvenance(input map[string]string) map[string]string {
	result := map[string]string{}

	for key, value := range input {
		if value != "" {
			result[key] = value
		}
	}

	return result
}

func provenance(metrics activity.Metrics, key string) *string {
	if value := metrics.Provenance[key]; value != "" {
		return &value
	}

	return nil
}

// microseconds is the timestamp portion PostgreSQL can store. The companion
// nanoseconds value retains its sub-microsecond remainder for exact round trips.
func microseconds(instant *time.Time) *time.Time {
	if instant == nil {
		return nil
	}

	return new(instant.Truncate(time.Microsecond))
}

// nanoseconds returns only the remaining 0-999 ns, preserving missing time as zero.
func nanoseconds(instant *time.Time) int {
	if instant == nil {
		return 0
	}

	return instant.Nanosecond() % 1000
}

// restoreTime combines the SQL timestamp and remainder, leaving missing time nil.
func restoreTime(instant *time.Time, remainder int) *time.Time {
	if instant == nil {
		return nil
	}

	return new(instant.Add(time.Duration(remainder)).UTC())
}
