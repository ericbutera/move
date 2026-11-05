// Command segmentfixturegen inspects owner-approved FIT sources through the native SDK.
// It adds reviewed native facts without running Move's activity or segment normalizers.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	"github.com/muktihari/fit/decoder"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/proto"
	"github.com/samber/lo"
)

type native struct{ file *filedef.Activity }

func (listener *native) OnMesg(message proto.Message) { listener.file.Add(message) }

var errInvalidFixture = errors.New("invalid owner-approved FIT fixture")

func main() {
	root := lo.Must(os.OpenRoot("data"))
	defer func() { lo.Must0(root.Close()) }()

	data := lo.Must(root.ReadFile("recordings.json"))

	var facts []json.RawMessage
	lo.Must0(json.Unmarshal(data, &facts))

	known := map[string]bool{}

	for _, raw := range facts {
		var fact fixtures.Fixture
		lo.Must0(json.Unmarshal(raw, &fact))
		known[fact.File] = true
	}

	for _, filename := range os.Args[1:] {
		relative := lo.Must(filepath.Rel("data", filename))
		if filepath.Dir(relative) != "rides" || strings.ToLower(filepath.Ext(relative)) != ".fit" {
			panic(errInvalidFixture)
		}

		relative = filepath.ToSlash(relative)
		if known[relative] {
			continue
		}

		facts = append(facts, lo.Must(json.Marshal(lo.Must(inspect(context.Background(), root, relative)))))
	}

	output := lo.Must(json.MarshalIndent(facts, "", "  "))
	lo.Must0(root.WriteFile("recordings.json", append(output, '\n'), 0o600))
}

func inspect(ctx context.Context, root *os.Root, filename string) (fixtures.Fixture, error) {
	data, err := root.ReadFile(filename)
	if err != nil {
		return fixtures.Fixture{}, err
	}

	listener := &native{file: filedef.NewActivity()}

	var diagnostics bytes.Buffer

	stream := decoder.New(bytes.NewReader(data), decoder.WithBroadcastOnly(), decoder.WithNoComponentExpansion(),
		decoder.WithMesgListener(listener),
		decoder.WithLogWriter(&diagnostics))
	if _, err := stream.DecodeWithContext(ctx); err != nil {
		return fixtures.Fixture{}, err
	}

	if diagnostics.Len() != 0 {
		return fixtures.Fixture{}, fmt.Errorf("%w: %s", errInvalidFixture, diagnostics.String())
	}

	file := listener.file
	if len(file.Sessions) != 1 || len(file.Records) == 0 {
		return fixtures.Fixture{}, fmt.Errorf("%w: expected one session in %s", errInvalidFixture, filename)
	}

	session := file.Sessions[0]
	typed := activity.Recording{}
	typed.SetType(activity.TypeFields{
		Vocabulary: activity.FormatFIT, Sport: session.Sport.String(),
		Subsport: session.SubSport.String(),
	})

	digest := sha256.Sum256(data)
	name := filepath.Base(filename)

	result := fixtures.Fixture{
		File: filepath.ToSlash(filename), Bytes: len(data), SHA256: hex.EncodeToString(digest[:]),
		Title: strings.TrimSuffix(name, filepath.Ext(name)), Samples: len(file.Records), Sessions: len(file.Sessions),
		Laps: len(file.Laps), Events: len(file.Events), Sport: typed.Summary.Sport,
		StartedAt: new(session.StartTime), EndedAt: nativeEnd(session), NativeTimestamp: new(session.Timestamp),
		Distance: uint32Metric(session.TotalDistance, 100), Elapsed: uint32Metric(session.TotalElapsedTime, 1000),
		Timer: uint32Metric(session.TotalTimerTime, 1000), Ascent: uint16Metric(session.TotalAscent, 1),
		Descent: uint16Metric(session.TotalDescent, 1),
	}
	if file.Activity != nil {
		result.Offset = new(int(file.Activity.LocalTimestamp.Sub(file.Activity.Timestamp).Seconds()))
	}

	hash := sha256.New()
	encoder := json.NewEncoder(hash)

	for index, record := range file.Records {
		point := sample(record)
		if index == 0 {
			result.First = point
		}

		result.Last = point
		if point.Time != nil {
			result.Timed++
		}

		if point.Latitude != nil {
			result.GPS++
		}

		if point.HeartRate != nil {
			result.HeartRate++
		}

		if point.Cadence != nil {
			result.Cadence++
		}

		if point.Power != nil {
			result.Power++
		}

		if err := encoder.Encode(point); err != nil {
			return fixtures.Fixture{}, err
		}
	}

	result.SamplesSHA256 = hex.EncodeToString(hash.Sum(nil))

	return result, nil
}

func sample(record *mesgdef.Record) activity.Sample {
	result := activity.Sample{
		Time: new(record.Timestamp), Distance: uint32Metric(record.Distance, 100),
		HeartRate: uint8Metric(record.HeartRate), Cadence: uint8Metric(record.Cadence), Power: uint16Metric(record.Power, 1),
		Speed: uint32Metric(record.EnhancedSpeed, 1000), Elevation: uint32Metric(record.EnhancedAltitude, 5),
	}
	if record.Timestamp.IsZero() {
		result.Time = nil
	}

	if record.PositionLat != basetype.Sint32Invalid && record.PositionLong != basetype.Sint32Invalid {
		result.Latitude = new(float64(record.PositionLat) * 180 / 2147483648)
		result.Longitude = new(float64(record.PositionLong) * 180 / 2147483648)
	}

	if result.Speed == nil {
		result.Speed = uint16Metric(record.Speed, 1000)
	}

	if result.Elevation == nil {
		result.Elevation = uint16Metric(record.Altitude, 5)
	}

	if result.Elevation != nil {
		result.Elevation = new(*result.Elevation - 500)
	}

	if record.Temperature != basetype.Sint8Invalid {
		result.Temperature = new(float64(record.Temperature))
	}

	return result
}

func uint32Metric(value uint32, scale float64) *float64 {
	if value == basetype.Uint32Invalid {
		return nil
	}

	return new(float64(value) / scale)
}

func uint16Metric(value uint16, scale float64) *float64 {
	if value == basetype.Uint16Invalid {
		return nil
	}

	return new(float64(value) / scale)
}

func uint8Metric(value uint8) *float64 {
	if value == basetype.Uint8Invalid {
		return nil
	}

	return new(float64(value))
}

func nativeEnd(session *mesgdef.Session) *time.Time {
	if session.StartTime.IsZero() || session.TotalElapsedTime == basetype.Uint32Invalid {
		return nil
	}

	return new(session.StartTime.UTC().Add(time.Duration(session.TotalElapsedTime) * time.Millisecond))
}
