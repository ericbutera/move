package activities

import (
	"encoding/hex"
	"strings"

	stravafiles "github.com/ericbutera/move/internal/integrations/strava/files"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
)

// ActivityJSONFile selects the readable vendor ActivityFile for the shared importer.
func ActivityJSONFile(incoming Delivery) (*stravav1.RetainedSource, error) {
	state := incoming.Files.GetState()
	if incoming.Operation != stravav1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY ||
		(state != stravav1.CaptureState_CAPTURE_STATE_READY && state != stravav1.CaptureState_CAPTURE_STATE_NO_STREAMS) {
		return nil, ErrUnsupported
	}

	file := incoming.Files.GetActivity()
	if file == nil {
		return nil, ErrUnsupported
	}

	if !validFile(file) || !stravafiles.ValidActivityFile(file) {
		return nil, ErrInvalid
	}

	return file, nil
}

func validFiles(files *stravav1.ActivitySources) bool {
	if files == nil {
		return false
	}

	switch files.GetState() {
	case stravav1.CaptureState_CAPTURE_STATE_READY, stravav1.CaptureState_CAPTURE_STATE_NO_STREAMS,
		stravav1.CaptureState_CAPTURE_STATE_NOT_REQUIRED, stravav1.CaptureState_CAPTURE_STATE_DEFERRED,
		stravav1.CaptureState_CAPTURE_STATE_FAILED:
	default:
		return false
	}

	if files.GetCaptureId() != "" {
		if id, err := uuid.Parse(files.GetCaptureId()); err != nil || id == uuid.Nil {
			return false
		}
	}

	for _, item := range []struct {
		file *stravav1.RetainedSource
		kind stravav1.SourceKind
	}{
		{files.GetActivity(), stravav1.SourceKind_SOURCE_KIND_ACTIVITY_JSON},
		{files.GetStreams(), stravav1.SourceKind_SOURCE_KIND_STREAMS_JSON},
		{files.GetRecording(), stravav1.SourceKind_SOURCE_KIND_ACTIVITY_FILE},
	} {
		if item.file != nil && (item.file.GetKind() != item.kind || !validFile(item.file)) {
			return false
		}
	}

	return true
}

func validFile(file *stravav1.RetainedSource) bool {
	id, err := uuid.Parse(file.GetSourceId())
	if err != nil || id == uuid.Nil || file.GetMediaType() == "" || !validTime(file.GetCapturedAt()) {
		return false
	}

	switch file.GetKind() {
	case stravav1.SourceKind_SOURCE_KIND_ACTIVITY_JSON, stravav1.SourceKind_SOURCE_KIND_STREAMS_JSON,
		stravav1.SourceKind_SOURCE_KIND_ACTIVITY_FILE:
		hash, decodeErr := hex.DecodeString(file.GetSha256())

		return decodeErr == nil && len(hash) == 32 && file.GetSha256() == strings.ToLower(file.GetSha256())
	default:
		return false
	}
}
