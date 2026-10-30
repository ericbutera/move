package fixtures

import (
	"time"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/importer"
)

type DuplicateTiming struct {
	Name               string
	Existing, Incoming importer.Metadata
	Duplicate          bool
}

func DuplicateTimings() []DuplicateTiming {
	factory := New(DefaultSeed)
	start := MidnightRecordingTime()
	existing := factory.ImportMetadata(WithImportInterval(start, start.Add(time.Hour)))

	return []DuplicateTiming{
		{Name: "activity overlap window across midnight", Existing: existing, Incoming: factory.ImportMetadata(
			WithImportInterval(start.Add(time.Minute), start.Add(time.Hour+time.Minute))), Duplicate: true},
		{Name: "contained partial recording", Existing: existing, Incoming: factory.ImportMetadata(
			WithImportInterval(start.Add(20*time.Minute), start.Add(40*time.Minute)),
			WithImportType(activitytypes.MountainBike)), Duplicate: true},
		{Name: "adjacent activity", Existing: existing, Incoming: factory.ImportMetadata(
			WithImportInterval(start.Add(time.Hour+time.Minute), start.Add(2*time.Hour)))},
		{Name: "different sport", Existing: existing, Incoming: factory.ImportMetadata(
			WithImportInterval(start, start.Add(time.Hour)), WithImportType(activitytypes.Run))},
	}
}
