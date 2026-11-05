package recording_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
	"github.com/stretchr/testify/require"
)

func TestFITNativeEnhancedSampleValuesWinOverLegacy(t *testing.T) {
	t.Parallel()

	record := mesgdef.NewRecord(nil)
	record.Speed, record.EnhancedSpeed = 8043, 0
	record.Altitude, record.EnhancedAltitude = 3000, 3500
	sample := decodeFITRecord(t, record)
	require.Equal(t, new(0.0), sample.Speed)
	require.Equal(t, new(200.0), sample.Elevation)

	record.EnhancedSpeed, record.EnhancedAltitude = basetype.Uint32Invalid, basetype.Uint32Invalid
	sample = decodeFITRecord(t, record)
	require.Equal(t, new(8.043), sample.Speed)
	require.Equal(t, new(100.0), sample.Elevation)
}

func TestFITCompressedSampleComponentsStillExpand(t *testing.T) {
	t.Parallel()

	record := mesgdef.NewRecord(nil)
	// Two 12-bit little-endian values: speed 500 / 100 m/s, distance 160 / 16 m.
	record.CompressedSpeedDistance = [3]byte{0xf4, 0x01, 0x0a}
	sample := decodeFITRecord(t, record)
	require.Equal(t, new(5.0), sample.Speed)
	require.Equal(t, new(10.0), sample.Distance)
	require.Nil(t, sample.Elevation)
}

func decodeFITRecord(t *testing.T, record *mesgdef.Record) activity.Sample {
	t.Helper()

	id := mesgdef.NewFileId(nil)
	id.Type = typedef.FileActivity
	session := timingSession()
	messages := []proto.Message{id.ToMesg(nil), record.ToMesg(nil), session.ToMesg(nil)}
	result, err := fit.DecodeSamples(t.Context(), bytes.NewReader(encodeFIT(t, messages)), source())
	require.NoError(t, err)
	require.Len(t, result.Samples, 1)

	return result.Samples[0]
}
