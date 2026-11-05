package recordings

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// identify keeps activity identity separate from parsed-output identity.
// Native files use the owner and original source SHA. External sources with a
// stable source ID keep the same activity across updates; each changed original
// gets its own recording. Renamed imports reuse the completed recording.
// The normalized checksum is separate from the SHA of the uploaded file bytes.
func identify(value activity.Recording) (activity.Reference, error) {
	// This transient serialization defines the checksum; it is never persisted as a JSON recording.
	samples, laps, events, sessions := value.Samples, value.Laps, value.Events, value.Sessions
	value.Sessions = nil
	value.Samples, value.Laps, value.Events = nil, nil, nil
	value.Summary.Metrics.Provenance = canonicalProvenance(value.Summary.Metrics.Provenance)
	hashState := sha256.New()
	encoder := json.NewEncoder(hashState)

	// The checksum describes the exact retained output, including its source metadata.
	// It is deliberately separate from the source-based activity identity.
	if err := encoder.Encode(struct {
		Header   activity.Recording `json:"header"`
		Samples  int                `json:"samples"`
		Laps     int                `json:"laps"`
		Events   int                `json:"events"`
		Sessions int                `json:"sessions,omitempty"`
	}{value, len(samples), len(laps), len(events), len(sessions)}); err != nil {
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

	for _, session := range sessions {
		session.Metrics.Provenance = canonicalProvenance(session.Metrics.Provenance)
		if err := encoder.Encode(session); err != nil {
			return activity.Reference{}, err
		}
	}

	hash := hex.EncodeToString(hashState.Sum(nil))
	id := value.Source.ActivityID()

	recordingID := value.SnapshotID
	if recordingID == uuid.Nil {
		recordingID = initialRecordingID(value.Source.UserID, value.Source.SHA256)
	}

	return activity.Reference{
		ID: id, UserID: value.Source.UserID,
		RecordingID: recordingID, SHA256: hash,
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

func initialRecordingID(owner uuid.UUID, hash string) uuid.UUID {
	return uuid.NewSHA1(activity.ID(owner, hash), []byte("recording"))
}
