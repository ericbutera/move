package stravasync

import (
	"encoding/hex"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
)

func validSources(bundle *stravav1.SourceBundle) bool {
	if bundle == nil {
		return false
	}

	switch bundle.GetState() {
	case stravav1.CaptureState_CAPTURE_STATE_READY, stravav1.CaptureState_CAPTURE_STATE_NO_STREAMS,
		stravav1.CaptureState_CAPTURE_STATE_NOT_REQUIRED, stravav1.CaptureState_CAPTURE_STATE_DEFERRED,
		stravav1.CaptureState_CAPTURE_STATE_FAILED:
	default:
		return false
	}

	if bundle.GetCaptureId() != "" {
		if id, err := uuid.Parse(bundle.GetCaptureId()); err != nil || id == uuid.Nil {
			return false
		}
	}

	for _, source := range bundle.GetSources() {
		if !validSource(source) {
			return false
		}
	}

	return true
}

func validSource(source *stravav1.RetainedSource) bool {
	id, err := uuid.Parse(source.GetSourceId())
	if err != nil ||
		id == uuid.Nil ||
		source.GetMediaType() == "" ||
		source.GetByteLength() == 0 ||
		source.GetByteLength() > activity.MaxFileBytes ||
		!validTime(source.GetCapturedAt()) {
		return false
	}

	switch source.GetKind() {
	case stravav1.SourceKind_SOURCE_KIND_ACTIVITY_JSON, stravav1.SourceKind_SOURCE_KIND_STREAMS_JSON,
		stravav1.SourceKind_SOURCE_KIND_ACTIVITY_FILE:
		hash, decodeErr := hex.DecodeString(source.GetSha256())

		return decodeErr == nil && len(hash) == 32 && source.GetSha256() == strings.ToLower(source.GetSha256())
	default:
		return false
	}
}
