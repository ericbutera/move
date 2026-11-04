package processing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/integrations/strava/recording"
	consumer "github.com/ericbutera/move/internal/integrations/strava/sync"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	"github.com/ericbutera/move/internal/storage/bucket"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"go.temporal.io/sdk/temporal"
	"google.golang.org/protobuf/proto"
)

func (steps *Activities) Retain(ctx context.Context,
	input workflows.Capture) (_ activity.Import,
	resultErr error,
) {
	defer func() {
		if errors.Is(resultErr, consumer.ErrInvalid) || errors.Is(resultErr, bucket.ErrTooLarge) {
			resultErr = temporal.NewNonRetryableApplicationError("Invalid Strava source", "strava_source", resultErr)
		}
	}()

	capture, err := steps.Sources.GetCapture(ctx,
		&gatewayv1.GetCaptureRequest{
			OwnerId:   input.UserID.String(),
			CaptureId: input.CaptureID,
		})
	if err != nil {
		return activity.Import{}, err
	}

	state := capture.GetCapture().GetState()
	if state == gatewayv1.CaptureState_CAPTURE_STATE_FAILED {
		return activity.Import{},
			temporal.NewNonRetryableApplicationError("Strava capture failed",
				"strava_capture",
				nil)
	}

	if state != gatewayv1.CaptureState_CAPTURE_STATE_READY &&
		state != gatewayv1.CaptureState_CAPTURE_STATE_NO_STREAMS {
		return activity.Import{},
			temporal.NewApplicationErrorWithOptions("Strava capture is pending",
				"strava_pending",
				temporal.ApplicationErrorOptions{NextRetryDelay: 5 * time.Second})
	}

	bundle, err := steps.readBundle(ctx, input, capture.GetCapture())
	if err != nil {
		return activity.Import{}, err
	}

	data, err := json.Marshal(bundle)
	if err != nil {
		return activity.Import{}, err
	}

	source, err := steps.Objects.WriteRawActivity(ctx,
		input.UserID,
		"strava-"+strconv.FormatInt(input.ActivityID,
			10)+".json",
		activity.ExtensionJSON,
		data)
	if err != nil {
		return activity.Import{}, err
	}

	source.Source = activity.FormatStrava
	source.SourceID = strconv.FormatInt(input.ActivityID, 10)

	return source, nil
}

func (steps *Activities) readBundle(ctx context.Context,
	input workflows.Capture,
	capture *gatewayv1.SourceBundle) (recording.Bundle,
	error,
) {
	var bundle recording.Bundle

	for _, reference := range capture.GetSources() {
		if reference.GetKind() != gatewayv1.SourceKind_SOURCE_KIND_ACTIVITY_JSON &&
			reference.GetKind() != gatewayv1.SourceKind_SOURCE_KIND_STREAMS_JSON {
			continue
		}

		data, err := steps.readSource(ctx, input.UserID.String(), reference)
		if err != nil {
			return bundle, err
		}

		if reference.GetKind() == gatewayv1.SourceKind_SOURCE_KIND_ACTIVITY_JSON {
			bundle.Activity = data
		} else {
			bundle.Streams = data
		}
	}

	if len(bundle.Activity) == 0 ||
		(capture.GetState() == gatewayv1.CaptureState_CAPTURE_STATE_READY &&
			len(bundle.Streams) == 0) {
		return bundle, consumer.ErrInvalid
	}

	var identity struct {
		ID int64 `json:"id"`
	}
	if json.Unmarshal(bundle.Activity, &identity) != nil || identity.ID != input.ActivityID {
		return bundle, consumer.ErrInvalid
	}

	return bundle, nil
}

func (steps *Activities) readSource(ctx context.Context,
	owner string,
	reference *gatewayv1.RetainedSource) ([]byte,
	error,
) {
	if reference.GetByteLength() == 0 || reference.GetByteLength() > activity.MaxFileBytes {
		return nil, consumer.ErrInvalid
	}

	data := make([]byte, 0, int(reference.GetByteLength()))
	for offset := uint64(0); offset < reference.GetByteLength(); {
		chunk, err := steps.Sources.ReadSource(ctx,
			&gatewayv1.ReadSourceRequest{
				OwnerId:  owner,
				SourceId: reference.GetSourceId(),
				Offset:   offset,
				Limit:    65536,
			})
		if err != nil {
			return nil, err
		}

		next := offset + uint64(len(chunk.GetData()))
		if !proto.Equal(reference,
			chunk.GetSource()) ||
			next != chunk.GetNextOffset() ||
			next <= offset ||
			next > reference.GetByteLength() ||

			chunk.GetEof() != (next == reference.GetByteLength()) {
			return nil, consumer.ErrInvalid
		}

		data = append(data, chunk.GetData()...)
		offset = next
	}

	digest := sha256.Sum256(data)
	if hex.EncodeToString(digest[:]) != reference.GetSha256() {
		return nil, fmt.Errorf("%w: source checksum mismatch", consumer.ErrInvalid)
	}

	return data, nil
}
