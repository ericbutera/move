package fixtures

import (
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/bulk/archive"
	"github.com/google/uuid"
)

type BulkFixture struct {
	Job      bulk.Job
	Item     bulk.Item
	Progress bulk.Progress
	Command  activityimport.Command
	Result   activityimport.Result
}

func (factory *Factory) Bulk(provider bulk.Provider) BulkFixture {
	identity := factory.ImportCommand()
	key := bulk.Key{ID: identity.SourceID, OwnerID: identity.OwnerID}
	job := bulk.Job{
		Key: key, Provider: provider, Filename: "export.data", Status: bulk.Processing,
		AttemptID: ReplayRunID, Inventoried: true, Scan: archive.Checkpoint{Total: 1},
	}
	item := bulk.Item{
		ID: uuid.NewSHA1(key.ID, []byte("0")), OwnerID: key.OwnerID,
		JobID: key.ID, AttemptID: ReplayRunID, Status: bulk.Pending,
		Entry: archive.Entry{Outer: 0, Inner: -1, Name: "activities/ride.gpx"},
	}
	command := activityimport.NewInput(key.OwnerID, item.ID, false)

	return BulkFixture{
		Job: job, Item: item, Command: command, Result: ImportedResult(command), Progress: bulk.Progress{Job: job, Total: 1},
	}
}

func IndexedStravaExport(total int) ([]byte, error) {
	files := make([]ArchiveFile, 0, total)
	for index := range total {
		files = append(files, ArchiveFile{Name: "activities/ride-" + stringID(index) + ".gpx", Data: []byte(GPXRecording)})
	}

	return StravaExport(files)
}

func stringID(id int) string { return uuid.NewSHA1(uuid.Nil, []byte{byte(id), byte(id >> 8)}).String() }

func StravaArchiveMetadata() activityimport.Metadata {
	return activityimport.Metadata{
		Title: "Synthetic ride", Start: stravaArchiveStart(), End: stravaArchiveStart().Add(10 * time.Minute),
		Type: activitytypes.Bike, RawType: "Ride", Timezone: "Z",
	}
}

func stravaArchiveStart() time.Time { return time.Date(2026, time.October, 1, 10, 0, 0, 0, time.UTC) }
