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
	file   *filedef.Activity
	cancel context.CancelFunc
}

func (listener *listener) OnMesg(message proto.Message) {
	listener.file.Add(message)

	if len(listener.file.Records) > recording.MaxSamples {
		listener.cancel()
	}
}

// Decode validates CRCs while decoding, rejects courses/multisession/chained files and keeps null sensors.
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
		decoder.WithBroadcastOnly(),
		decoder.WithMesgListener(stream),
		decoder.WithLogWriter(&diagnostics))
	if _, err := streamDecoder.DecodeWithContext(ctx); err != nil {
		return activity.Recording{}, recording.Invalid("cannot decode FIT: " + err.Error())
	}

	if diagnostics.Len() != 0 {
		return activity.Recording{}, recording.Invalid("malformed FIT fields: " + diagnostics.String())
	}

	if streamDecoder.Next() {
		return activity.Recording{}, recording.Invalid("chained FIT files are unsupported")
	}

	file := stream.file
	if file.FileId.Type != typedef.FileActivity || len(file.Sessions) != 1 ||
		(file.Activity != nil && file.Activity.NumSessions != basetype.Uint16Invalid && file.Activity.NumSessions != 1) {
		return activity.Recording{}, recording.Invalid("expected one recorded FIT session")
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

	for _, lap := range file.Laps {
		result.Laps = append(result.Laps, activity.Lap{
			StartedAt: recording.TimePointer(lap.StartTime), EndedAt: recording.TimePointer(lap.Timestamp),
			Metrics: activity.Metrics{
				AverageSpeed: lapAverageSpeed(lap), AverageHeartRate: uint8Value(lap.AvgHeartRate),
				MaxHeartRate: uint8Value(lap.MaxHeartRate),
				Distance:     uint32Value(lap.TotalDistance, 100), Elapsed: uint32Value(lap.TotalElapsedTime, 1000),
				Timer: uint32Value(lap.TotalTimerTime,
					1000),
				Ascent: uint16Value(lap.TotalAscent,
					1),
				Descent: uint16Value(lap.TotalDescent,
					1),
			},
		})
	}

	result.events(file.Events)
	resolveTiming(&result.Recording)

	if err := recording.Prepare(&result.Recording); err != nil {
		return activity.Recording{}, err
	}

	return result.Recording, nil
}

func lapAverageSpeed(lap *mesgdef.Lap) *float64 {
	if speed := uint32Value(lap.EnhancedAvgSpeed, 1000); speed != nil {
		return speed
	}

	return uint16Value(lap.AvgSpeed, 1000)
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

func (result *builder) summarize(file *filedef.Activity) {
	summary := &result.Summary
	session := file.Sessions[0]
	summary.StartedAt, summary.EndedAt = recording.TimePointer(session.StartTime), recording.TimePointer(session.Timestamp)

	summary.Metrics = activity.Metrics{
		AverageSpeed:     uint32Value(session.EnhancedAvgSpeed, 1000),
		MaxSpeed:         uint32Value(session.EnhancedMaxSpeed, 1000),
		AverageHeartRate: uint8Value(session.AvgHeartRate),
		MaxHeartRate:     uint8Value(session.MaxHeartRate),
		AverageCadence:   uint8Value(session.AvgCadence),
		MaxCadence:       uint8Value(session.MaxCadence),
		AveragePower:     uint16Value(session.AvgPower, 1),
		MaxPower:         uint16Value(session.MaxPower, 1),
		Distance:         uint32Value(session.TotalDistance, 100), Elapsed: uint32Value(session.TotalElapsedTime, 1000),
		Timer: uint32Value(session.TotalTimerTime, 1000), Moving: uint32Value(session.TotalMovingTime, 1000),
		Ascent: uint16Value(session.TotalAscent, 1), Descent: uint16Value(session.TotalDescent, 1),
		Provenance: map[string]string{},
	}
	if summary.Metrics.AverageSpeed == nil {
		summary.Metrics.AverageSpeed = uint16Value(session.AvgSpeed, 1000)
	}

	if summary.Metrics.MaxSpeed == nil {
		summary.Metrics.MaxSpeed = uint16Value(session.MaxSpeed, 1000)
	}

	for name, value := range map[string]*float64{
		"average_speed":      summary.Metrics.AverageSpeed,
		"max_speed":          summary.Metrics.MaxSpeed,
		"average_heart_rate": summary.Metrics.AverageHeartRate,
		"max_heart_rate":     summary.Metrics.MaxHeartRate,
		"average_cadence":    summary.Metrics.AverageCadence,
		"max_cadence":        summary.Metrics.MaxCadence,
		"average_power":      summary.Metrics.AveragePower,
		"max_power":          summary.Metrics.MaxPower,
		"distance":           summary.Metrics.Distance, "elapsed": summary.Metrics.Elapsed, "timer": summary.Metrics.Timer,
		"moving": summary.Metrics.Moving, "ascent": summary.Metrics.Ascent, "descent": summary.Metrics.Descent,
	} {
		if value != nil {
			summary.Metrics.Provenance[name] = "recorded-session"
		}
	}

	if file.Activity != nil && !file.Activity.LocalTimestamp.IsZero() && !file.Activity.Timestamp.IsZero() {
		offset := int(file.Activity.LocalTimestamp.Sub(file.Activity.Timestamp).Seconds())
		if offset >= -14*3600 && offset <= 14*3600 {
			summary.UTCOffsetSeconds = &offset
		}
	}
}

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

	for index := range result.Laps {
		lap := &result.Laps[index]
		for sampleIndex, sample := range result.Samples {
			if sample.Time == nil || lap.StartedAt == nil || lap.EndedAt == nil {
				continue
			}

			if sample.Time.Before(*lap.StartedAt) || sample.Time.After(*lap.EndedAt) {
				continue
			}

			if lap.SampleCount == 0 {
				lap.FirstSample = sampleIndex
			}

			lap.SampleCount++
		}
	}
}
