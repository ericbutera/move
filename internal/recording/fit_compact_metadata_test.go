package recording_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/muktihari/fit/profile"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
	"github.com/stretchr/testify/require"
)

func compactMetadataFIT(t *testing.T, base basetype.BaseType) []byte {
	t.Helper()

	id := mesgdef.NewFileId(nil)
	id.Type = typedef.FileActivity
	id.Manufacturer = typedef.ManufacturerGarmin
	device := mesgdef.NewDeviceInfo(nil)
	device.Manufacturer = typedef.ManufacturerGarmin
	session := timingSession()
	session.MessageIndex = 0
	session.FirstLapIndex, session.NumLaps = 0, 1
	lap := mesgdef.NewLap(nil)
	lap.MessageIndex = 0
	lap.StartTime, lap.Timestamp = session.StartTime, session.Timestamp
	lap.TotalElapsedTime, lap.TotalTimerTime = session.TotalElapsedTime, session.TotalTimerTime
	record := mesgdef.NewRecord(nil)
	record.Timestamp, record.HeartRate, record.Power = session.StartTime, 140, 230

	messages := []proto.Message{id.ToMesg(nil), device.ToMesg(nil), record.ToMesg(nil), session.ToMesg(nil)}
	for index := range messages {
		setCompactMetadataBase(&messages[index], base)
	}

	return encodeFIT(t, messages)
}

func setCompactMetadataBase(message *proto.Message, base basetype.BaseType) {
	if base == basetype.Uint16 {
		return
	}

	for index := range message.Fields {
		field := &message.Fields[index]
		if field.Name != "manufacturer" && field.Name != "message_index" {
			continue
		}

		baseCopy := *field.FieldBase
		baseCopy.BaseType, baseCopy.Type = base, profile.ProfileType(base&basetype.BaseTypeNumMask)
		field.FieldBase, field.Value = &baseCopy, proto.Uint8(uint8(field.Value.Uint16()))
	}
}

func TestFITCompactMetadataKeepsTheSameNativeActivity(t *testing.T) {
	t.Parallel()
	expected, err := fit.DecodeSamples(t.Context(), bytes.NewReader(compactMetadataFIT(t, basetype.Uint16)), source())
	require.NoError(t, err)

	for _, base := range []basetype.BaseType{basetype.Enum, basetype.Uint8} {
		actual, err := fit.DecodeSamples(t.Context(), bytes.NewReader(compactMetadataFIT(t, base)), source())
		require.NoError(t, err)
		require.Equal(t, expected, actual)
	}
}

func TestFITCompactMetadataStillRequiresChecksum(t *testing.T) {
	t.Parallel()
	data := compactMetadataFIT(t, basetype.Enum)
	data[len(data)-1] ^= 1
	_, err := fit.DecodeSamples(t.Context(), bytes.NewReader(data), source())
	require.Error(t, err)
}
