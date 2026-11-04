package stravasync

import (
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
)

// ActivityJSON accepts only readable activity data; streams and destructive operations are separate features.
func ActivityJSON(incoming Message) (*stravav1.RetainedSource, error) {
	message := incoming.Metadata

	state := message.GetSources().GetState()
	if message.GetOperation() != stravav1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY ||
		(state != stravav1.CaptureState_CAPTURE_STATE_READY && state != stravav1.CaptureState_CAPTURE_STATE_NO_STREAMS) {
		return nil, ErrUnsupported
	}

	var found *stravav1.RetainedSource

	for _, reference := range message.GetSources().GetSources() {
		if reference.GetKind() != stravav1.SourceKind_SOURCE_KIND_ACTIVITY_JSON {
			continue
		}

		if found != nil || !validSource(reference) || reference.GetMediaType() != "application/json" {
			return nil, ErrInvalid
		}

		found = reference
	}

	if found == nil {
		return nil, ErrUnsupported
	}

	return found, nil
}
