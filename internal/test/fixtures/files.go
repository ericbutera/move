package fixtures

import (
	"bytes"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/muktihari/fit/encoder"
	"github.com/muktihari/fit/kit/semicircles"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
)

const (
	UnparsedActivity = "contents are parsed by the worker"
	GPXActivity      = `<?xml version="1.0"?>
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
	TCXActivity = `<?xml version="1.0"?>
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

func FITActivity() ([]byte, error) {
	start := ActivityTime()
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

type ActivityExample struct {
	Name     string
	Data     []byte
	Expected activities.ParsedActivity
}

func ActivityExamples() ([]ActivityExample, error) {
	fit, err := FITActivity()
	if err != nil {
		return nil, err
	}

	factory := New(DefaultSeed)
	fitActivity := factory.ParsedActivity(WithParsedActivityTitle("bike — 2026-10-28T20:00:00Z"))
	tcxActivity := fitActivity
	tcxActivity.RawType, tcxActivity.Timezone = "Biking", "+00:00"
	gpxActivity := factory.gpxActivity()
	indoor := tcxActivity
	indoor.Location = ""

	return []ActivityExample{
		{Name: "FIT", Data: fit, Expected: fitActivity},
		{Name: "TCX", Data: []byte(TCXActivity), Expected: tcxActivity},
		{Name: "GPX free-text type", Data: []byte(GPXActivity), Expected: gpxActivity},
		{Name: "indoor summary", Data: []byte(IndoorTCX), Expected: indoor},
	}, nil
}

type InvalidActivity struct {
	Name string
	Data []byte
}

func AmbiguousActivities() ([]InvalidActivity, error) {
	fit, err := FITActivity()
	if err != nil {
		return nil, err
	}

	return []InvalidActivity{
		{Name: "missing timezone", Data: []byte(strings.ReplaceAll(GPXActivity, "-07:00", ""))},
		{Name: "multiple tracks", Data: []byte(strings.Replace(
			GPXActivity, "</gpx>", "<trk><name>Another activity</name></trk></gpx>", 1,
		))},
		{Name: "chained activities", Data: append(bytes.Clone(fit), fit...)},
	}, nil
}

func PrivateActivityFields() []string {
	return []string{"45.523", "122.676", "heart_rate", "power", "coordinates"}
}

const UploadFilename = "ride.gpx"

// HistoricalActivity keeps the recorded year distinct from the upload year.
func (factory *Factory) HistoricalActivity() ActivityExample {
	start := time.Date(2021, time.February, 14, 20, 0, 0, 0, time.UTC)
	data := []byte(strings.ReplaceAll(GPXActivity, "2026-10-28", "2021-02-14"))
	parsedActivity := factory.gpxActivity()
	parsedActivity.Start, parsedActivity.End = start, start.Add(time.Hour)

	return ActivityExample{Name: "historical GPX", Data: data, Expected: parsedActivity}
}

func (factory *Factory) gpxActivity() activities.ParsedActivity {
	parsedActivity := factory.ParsedActivity(
		WithParsedActivityTitle("Synthetic afternoon ride"), WithParsedActivityType(activitytypes.Unknown),
	)
	parsedActivity.RawType, parsedActivity.Timezone = "cycling", "-07:00"

	return parsedActivity
}
