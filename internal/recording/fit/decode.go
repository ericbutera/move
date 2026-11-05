package fit

import (
	"bytes"
	"context"
	"io"
	"math"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/muktihari/fit/decoder"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
)

type listener struct {
	err    error
	file   *filedef.Activity
	cancel context.CancelFunc
}

func (listener *listener) OnMesg(message proto.Message) {
	if listener.err != nil {
		return
	}

	if err := normalizeUint16Metadata(&message); err != nil {
		listener.err = err
		listener.cancel()

		return
	}

	listener.file.Add(message)

	if len(listener.file.Records) > recording.MaxSamples {
		listener.cancel()
	}
}

// Decode validates CRCs while decoding, rejects courses/chained files and keeps null sensors.
func Decode(ctx context.Context, reader io.Reader, source activity.Import) (activity.Recording, error) {
	return recording.Complete(DecodeSamples(ctx, reader, source))
}

// DecodeSamples decodes and validates native observations; aggregate derivation is a separate DAG stage.
func DecodeSamples(ctx context.Context, reader io.Reader, source activity.Import) (activity.Recording, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stream := &listener{file: filedef.NewActivity(), cancel: cancel}

	var diagnostics bytes.Buffer

	streamDecoder := decoder.New(reader,
		decoder.WithBroadcastOnly(), decoder.WithFactory(nativeFieldFactory{}),
		decoder.WithMesgListener(stream),
		decoder.WithLogWriter(&diagnostics))

	_, err := streamDecoder.DecodeWithContext(ctx)
	if stream.err != nil {
		return activity.Recording{}, stream.err
	}

	if err != nil {
		return activity.Recording{}, recording.Invalid("cannot decode FIT: " + err.Error())
	}

	if diagnostics.Len() != 0 {
		return activity.Recording{}, recording.Invalid("malformed FIT fields: " + diagnostics.String())
	}

	if streamDecoder.Next() {
		return activity.Recording{}, recording.Invalid("chained FIT files are unsupported")
	}

	file := stream.file
	if err := validateSessions(file); err != nil {
		return activity.Recording{}, err
	}

	result := builder{Recording: recording.New(source)}
	result.SetType(activity.TypeFields{
		Vocabulary: activity.FormatFIT, Sport: file.Sessions[0].Sport.String(),
		Subsport: file.Sessions[0].SubSport.String(),
	})
	result.summarize(file)

	for index, record := range file.Records {
		result.Samples = append(result.Samples, sample(record, index == 0))
	}

	for _, source := range file.Laps {
		result.Laps = append(result.Laps, lap(source))
	}

	result.events(file.Events)

	if err := result.sessions(file.Sessions); err != nil {
		return activity.Recording{}, err
	}

	result.creatorContext(file)

	if len(file.Sessions) == 1 {
		resolveTiming(&result.Recording, file.Sessions[0])
		result.Sessions[0].BoundsConflict = result.Timing.BoundsConflict
	} else {
		result.multisessionSummary()
	}

	if err := recording.Prepare(&result.Recording); err != nil {
		return activity.Recording{}, err
	}

	return result.Recording, nil
}

func uint32Value(value uint32, scale float64) *float64 {
	if value == basetype.Uint32Invalid {
		return nil
	}

	return new(float64(value) / scale)
}

func uint16Value(value uint16, scale float64) *float64 {
	if value == basetype.Uint16Invalid {
		return nil
	}

	return new(float64(value) / scale)
}

func uint8Value(value uint8) *float64 {
	if value == basetype.Uint8Invalid {
		return nil
	}

	return new(float64(value))
}

type builder struct{ activity.Recording }

func sample(record *mesgdef.Record, discontinuity bool) activity.Sample {
	result := activity.Sample{
		Time: recording.TimePointer(record.Timestamp), Distance: uint32Value(record.Distance, 100),
		HeartRate: uint8Value(record.HeartRate),
		Cadence:   uint8Value(record.Cadence),
		Power: uint16Value(record.Power,
			1),
		Break: discontinuity,
	}
	if record.PositionLat != basetype.Sint32Invalid && record.PositionLong != basetype.Sint32Invalid {
		lat, lon := float64(record.PositionLat)*180/math.Pow(2, 31), float64(record.PositionLong)*180/math.Pow(2, 31)
		result.Latitude, result.Longitude = recording.Coordinate(&lat, &lon)
	}

	result.Elevation = uint32Value(record.EnhancedAltitude, 5)
	if result.Elevation == nil {
		result.Elevation = uint16Value(record.Altitude, 5)
	}

	if result.Elevation != nil {
		result.Elevation = new(*result.Elevation - 500)
	}

	result.Speed = uint32Value(record.EnhancedSpeed, 1000)
	if result.Speed == nil {
		result.Speed = uint16Value(record.Speed, 1000)
	}

	if record.Temperature != basetype.Sint8Invalid {
		result.Temperature = new(float64(record.Temperature))
	}

	return result
}

func (result *builder) events(events []*mesgdef.Event) {
	for _, event := range events {
		result.Events = append(result.Events,
			activity.Event{
				Time: recording.TimePointer(event.Timestamp),
				Kind: event.Event.String(),
				Type: event.EventType.String(),
			})
		if event.Event != typedef.EventTimer || event.Timestamp.IsZero() {
			continue
		}

		for index := range result.Samples {
			sample := &result.Samples[index]
			if sample.Time != nil && !sample.Time.Before(event.Timestamp) {
				sample.Break = true

				break
			}
		}
	}
}

func validateSessions(file *filedef.Activity) error {
	if file.FileId.Type != typedef.FileActivity || len(file.Sessions) == 0 || len(file.Sessions) > activity.MaxSessions {
		return recording.Invalid("expected recorded FIT sessions")
	}

	if file.Activity != nil && file.Activity.NumSessions != basetype.Uint16Invalid &&
		int(file.Activity.NumSessions) != len(file.Sessions) {
		return recording.Invalid("FIT session count disagrees with declarations")
	}

	return nil
}
