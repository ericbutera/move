package fixtures

import (
	"bytes"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/importer"
	"github.com/muktihari/fit/encoder"
	"github.com/muktihari/fit/kit/semicircles"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
)

const (
	GPXRecording = `<?xml version="1.0"?>
<gpx version="1.1" xmlns="http://www.topografix.com/GPX/1/1">
<trk>
<name>Synthetic afternoon ride</name>
<type>cycling</type>
<trkseg>
<trkpt lat="45.523" lon="-122.676">
<time>2026-10-28T13:00:00-07:00</time>
<extensions>
<power>999</power>
</extensions>
</trkpt>
<trkpt lat="45.524" lon="-122.675">
<time>2026-10-28T14:00:00-07:00</time>
</trkpt>
</trkseg>
</trk>
</gpx>`
	TCXRecording = `<?xml version="1.0"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
<Activities>
<Activity Sport="Biking">
<Id>2026-10-28T20:00:00Z</Id>
<Lap StartTime="2026-10-28T20:00:00Z">
<TotalTimeSeconds>3600</TotalTimeSeconds>
<Track>
<Trackpoint>
<Time>2026-10-28T20:00:00Z</Time>
<Position>
<LatitudeDegrees>45.523</LatitudeDegrees>
<LongitudeDegrees>-122.676</LongitudeDegrees>
</Position>
<HeartRateBpm>
<Value>170</Value>
</HeartRateBpm>
</Trackpoint>
<Trackpoint>
<Time>2026-10-28T21:00:00Z</Time>
</Trackpoint>
</Track>
</Lap>
</Activity>
</Activities>
</TrainingCenterDatabase>`
	IndoorTCX = `<?xml version="1.0"?>
<TrainingCenterDatabase>
<Activities>
<Activity Sport="Biking">
<Id>2026-10-28T20:00:00Z</Id>
<Lap StartTime="2026-10-28T20:00:00Z">
<TotalTimeSeconds>3600</TotalTimeSeconds>
</Lap>
</Activity>
</Activities>
</TrainingCenterDatabase>`
)

func FITRecording() ([]byte, error) {
	start := RecordingTime()
	session := mesgdef.NewSession(nil)
	session.StartTime, session.Timestamp = start, start.Add(time.Hour)
	session.Sport, session.SubSport = typedef.SportCycling, typedef.SubSportGeneric
	record := mesgdef.NewRecord(nil)
	record.Timestamp = start
	record.PositionLat, record.PositionLong = semicircles.ToSemicircles(45.523), semicircles.ToSemicircles(-122.676)
	record.HeartRate, record.Power = 170, 999
	fileID := mesgdef.NewFileId(nil)
	fileID.Type = typedef.FileActivity

	var output bytes.Buffer

	messages := []proto.Message{fileID.ToMesg(nil), record.ToMesg(nil), session.ToMesg(nil)}
	err := encoder.New(&output).Encode(&proto.FIT{Messages: messages})

	return output.Bytes(), err
}

type RecordingExample struct {
	Name     string
	Data     []byte
	Expected importer.Metadata
}

func RecordingExamples() ([]RecordingExample, error) {
	fit, err := FITRecording()
	if err != nil {
		return nil, err
	}

	factory := New(DefaultSeed)
	fitMetadata := factory.ImportMetadata(WithImportTitle("bike — 2026-10-28T20:00:00Z"))
	tcxMetadata := fitMetadata
	tcxMetadata.RawType, tcxMetadata.Timezone = "Biking", "+00:00"
	gpxMetadata := factory.ImportMetadata(
		WithImportTitle("Synthetic afternoon ride"), WithImportType(activitytypes.Unknown),
	)
	gpxMetadata.RawType, gpxMetadata.Timezone = "cycling", "-07:00"
	indoor := tcxMetadata
	indoor.Location = ""

	return []RecordingExample{
		{Name: "FIT", Data: fit, Expected: fitMetadata},
		{Name: "TCX", Data: []byte(TCXRecording), Expected: tcxMetadata},
		{Name: "GPX free-text type", Data: []byte(GPXRecording), Expected: gpxMetadata},
		{Name: "indoor summary", Data: []byte(IndoorTCX), Expected: indoor},
	}, nil
}

type InvalidRecording struct {
	Name string
	Data []byte
}

func AmbiguousRecordings() ([]InvalidRecording, error) {
	fit, err := FITRecording()
	if err != nil {
		return nil, err
	}

	return []InvalidRecording{
		{Name: "missing timezone", Data: []byte(strings.ReplaceAll(GPXRecording, "-07:00", ""))},
		{Name: "multiple tracks", Data: []byte(strings.Replace(
			GPXRecording, "</gpx>", "<trk><name>Another activity</name></trk></gpx>", 1,
		))},
		{Name: "chained activities", Data: append(bytes.Clone(fit), fit...)},
	}, nil
}

func PrivateRecordingFields() []string {
	return []string{"45.523", "122.676", "heart_rate", "power", "coordinates"}
}

const UploadFilename = "ride.gpx"
