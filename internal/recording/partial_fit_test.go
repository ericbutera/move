package recording_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
	"github.com/stretchr/testify/require"
)

func TestFITPartialRecordMessagesPreserveIndependentSensorAndGPSRows(t *testing.T) {
	t.Parallel()

	session := timingSession()
	id := mesgdef.NewFileId(nil)
	id.Type = typedef.FileActivity
	messages := make([]proto.Message, 0, 8)

	messages = append(messages, id.ToMesg(nil))

	for index := range 3 {
		instant := session.StartTime.Add(time.Duration(index) * time.Second)
		sensor, gps := mesgdef.NewRecord(nil), mesgdef.NewRecord(nil)
		sensor.Timestamp, gps.Timestamp = instant, instant
		sensor.Distance, sensor.HeartRate = uint32(index*500), uint8(140+index)
		gps.PositionLat, gps.PositionLong = 0, int32(index*536)
		gps.Speed = 5000
		messages = append(messages, sensor.ToMesg(nil), gps.ToMesg(nil))
	}

	messages = append(messages, session.ToMesg(nil))
	value, err := fit.Decode(t.Context(), bytes.NewReader(encodeFIT(t, messages)), source())
	require.NoError(t, err)
	require.Len(t, value.Samples, 6)
	require.Nil(t, value.Samples[0].Latitude)
	require.NotNil(t, value.Samples[0].HeartRate)
	require.NotNil(t, value.Samples[1].Latitude)
	require.Nil(t, value.Samples[1].Distance)
	decisions := recording.ProjectSamples(value.Samples)
	require.Equal(t, new(1), decisions[3].GPSPrevious)
	require.Equal(t, new(3), decisions[5].GPSPrevious)
	require.Equal(t, new(10.0), decisions[5].Progress)
	require.Equal(t, new(10.0), value.Summary.Metrics.Distance)
}
