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

func manufacturerFIT(t *testing.T, base basetype.BaseType) []byte {
	t.Helper()

	id := mesgdef.NewFileId(nil)
	id.Type = typedef.FileActivity
	id.Manufacturer = typedef.ManufacturerGarmin
	device := mesgdef.NewDeviceInfo(nil)
	device.Manufacturer = typedef.ManufacturerGarmin
	session := timingSession()
	record := mesgdef.NewRecord(nil)
	record.Timestamp, record.HeartRate, record.Power = session.StartTime, 140, 230

	messages := []proto.Message{id.ToMesg(nil), device.ToMesg(nil), record.ToMesg(nil), session.ToMesg(nil)}
	for index := range messages {
		setManufacturerBase(&messages[index], base)
	}

	return encodeFIT(t, messages)
}

func setManufacturerBase(message *proto.Message, base basetype.BaseType) {
	if base == basetype.Uint16 {
		return
	}

	for index := range message.Fields {
		field := &message.Fields[index]
		if field.Name != "manufacturer" {
			continue
		}

		baseCopy := *field.FieldBase
		baseCopy.BaseType, baseCopy.Type = base, profile.ProfileType(base&basetype.BaseTypeNumMask)
		field.FieldBase, field.Value = &baseCopy, proto.Uint8(uint8(typedef.ManufacturerGarmin))
	}
}

func TestFITCompactManufacturerKeepsTheSameNativeActivity(t *testing.T) {
	t.Parallel()
	expected, err := fit.DecodeSamples(t.Context(), bytes.NewReader(manufacturerFIT(t, basetype.Uint16)), source())
	require.NoError(t, err)

	for _, base := range []basetype.BaseType{basetype.Enum, basetype.Uint8} {
		actual, err := fit.DecodeSamples(t.Context(), bytes.NewReader(manufacturerFIT(t, base)), source())
		require.NoError(t, err)
		require.Equal(t, expected, actual)
	}
}

func TestFITCompactManufacturerStillRequiresChecksum(t *testing.T) {
	t.Parallel()
	data := manufacturerFIT(t, basetype.Enum)
	data[len(data)-1] ^= 1
	_, err := fit.DecodeSamples(t.Context(), bytes.NewReader(data), source())
	require.Error(t, err)
}
