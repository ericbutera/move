package strava

import (
	"crypto/sha256"
	"encoding/hex"

	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (factory *Factory) FilesForState(state stravav1.CaptureState) *stravav1.ActivitySources {
	files := &stravav1.ActivitySources{CaptureId: factory.faker.UUID(), State: state}

	switch state {
	case stravav1.CaptureState_CAPTURE_STATE_READY:
		files.Activity = factory.activityFile(ActivityBytes(false), stravav1.SourceKind_SOURCE_KIND_ACTIVITY_JSON)
		files.Streams = factory.activityFile([]byte("{}"), stravav1.SourceKind_SOURCE_KIND_STREAMS_JSON)
	case stravav1.CaptureState_CAPTURE_STATE_NO_STREAMS:
		files.Activity = factory.activityFile(ActivityBytes(false), stravav1.SourceKind_SOURCE_KIND_ACTIVITY_JSON)
	default:
	}

	return files
}

func (factory *Factory) activityFile(data []byte, kind stravav1.SourceKind) *stravav1.RetainedSource {
	digest := sha256.Sum256(data)

	return &stravav1.RetainedSource{
		SourceId: factory.faker.UUID(), Kind: kind, MediaType: "application/json",
		ByteLength: uint64(len(data)), Sha256: hex.EncodeToString(digest[:]), CapturedAt: timestamppb.New(Time()),
	}
}

func ActivityFileStates() []stravav1.CaptureState {
	return []stravav1.CaptureState{
		stravav1.CaptureState_CAPTURE_STATE_READY, stravav1.CaptureState_CAPTURE_STATE_NO_STREAMS,
		stravav1.CaptureState_CAPTURE_STATE_NOT_REQUIRED, stravav1.CaptureState_CAPTURE_STATE_DEFERRED,
		stravav1.CaptureState_CAPTURE_STATE_FAILED,
	}
}

func (factory *Factory) ActivityFile(data []byte) *stravav1.RetainedSource {
	return factory.activityFile(data, stravav1.SourceKind_SOURCE_KIND_ACTIVITY_JSON)
}
