package fixtures

import (
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activitytypes"
)

func XMLActivityExamples() []ActivityExample {
	gpx := New(DefaultSeed).ParsedActivity(
		WithParsedActivityTitle("Synthetic afternoon ride"), WithParsedActivityType(activitytypes.Unknown),
	)
	gpx.RawType, gpx.Timezone = "cycling", "-07:00"
	tcx := New(DefaultSeed).ParsedActivity(WithParsedActivityTitle("bike — 2026-10-28T20:00:00Z"))
	tcx.RawType, tcx.Timezone = "Biking", "+00:00"

	return []ActivityExample{
		{
			Name: "GPX document title does not replace track title",
			Data: []byte(strings.Replace(GPXActivity, "<trk>",
				"<metadata><name>Export document</name></metadata><trk>", 1)), Expected: gpx,
		},
		{
			Name: "GPX extensions do not replace activity fields or create activities",
			Data: []byte(strings.Replace(GPXActivity, "</trk>",
				"<extensions><type>unrelated</type><Id>1900-01-01T00:00:00Z</Id><trk/></extensions></trk>", 1)),
			Expected: gpx,
		},
		{
			Name: "foreign GPX field namespaces do not replace track type or time",
			Data: []byte(strings.ReplaceAll(strings.Replace(GPXActivity, "</type>",
				"</type><type xmlns=\"urn:synthetic:extension\">unrelated</type>", 1),
				"</time>", "</time><time xmlns=\"urn:synthetic:extension\">1900-01-01T00:00:00Z</time>")),
			Expected: gpx,
		},
		{
			Name:     "namespace-free GPX keeps activity metadata",
			Data:     []byte(strings.Replace(GPXActivity, ` xmlns="http://www.topografix.com/GPX/1/1"`, "", 1)),
			Expected: gpx,
		},
		{
			Name: "TCX activity extensions do not replace sport or timing",
			Data: []byte(strings.Replace(TCXActivity, "</Activity>",
				"<Extensions><type>unrelated</type><Id>1900-01-01T00:00:00Z</Id><Activity/></Extensions></Activity>", 1)),
			Expected: tcx,
		},
		{
			Name: "foreign TCX timestamps do not replace trackpoint time",
			Data: []byte(strings.ReplaceAll(TCXActivity, "</Time>",
				"</Time><Time xmlns=\"urn:synthetic:extension\">1900-01-01T00:00:00Z</Time>")), Expected: tcx,
		},
	}
}

func MultipleLapTCX() ActivityExample {
	parsedActivity := New(DefaultSeed).ParsedActivity(WithParsedActivityTitle("bike — 2026-10-28T20:00:00Z"))
	parsedActivity.End = parsedActivity.Start.Add(2 * time.Hour)
	parsedActivity.RawType, parsedActivity.Timezone, parsedActivity.Location = "Biking", "+00:00", ""

	return ActivityExample{
		Name: "two independent laps", Expected: parsedActivity,
		Data: []byte(strings.Replace(IndoorTCX, "</Activity>",
			`<Lap StartTime="2026-10-28T21:00:00Z"><TotalTimeSeconds>3600</TotalTimeSeconds></Lap></Activity>`, 1)),
	}
}

func TCXLapsWithoutStartTimes() []InvalidActivity {
	return []InvalidActivity{
		{
			Name: "first lap lacks its start",
			Data: []byte(strings.Replace(IndoorTCX, ` StartTime="2026-10-28T20:00:00Z"`, "", 1)),
		},
		{
			Name: "later lap cannot reuse preceding start",
			Data: []byte(strings.Replace(IndoorTCX, "</Activity>",
				"<Lap><TotalTimeSeconds>7200</TotalTimeSeconds></Lap></Activity>", 1)),
		},
		{
			Name: "foreign attribute cannot provide lap start",
			Data: []byte(strings.Replace(IndoorTCX, "StartTime=",
				`xmlns:other="urn:synthetic:extension" other:StartTime=`, 1)),
		},
	}
}
