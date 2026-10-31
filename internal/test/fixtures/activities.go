package fixtures

import (
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

type ActivityOption func(*ent.Activity)

func (factory *Factory) Activity(options ...ActivityOption) *ent.Activity {
	row := &ent.Activity{
		ID: uuid.MustParse(factory.faker.UUID()), OwnerPid: uuid.MustParse(factory.faker.UUID()),
		Title: "Synthetic activity", StartAt: ActivityTime(), Location: "Portland, Oregon",
		ActivityType: string(activitytypes.Bike), CreatedAt: ActivityTime(),
	}
	for _, option := range options {
		option(row)
	}

	return row
}

func WithActivityOwner(ownerID uuid.UUID) ActivityOption {
	return func(row *ent.Activity) { row.OwnerPid = ownerID }
}

func WithActivityType(kind activitytypes.Type) ActivityOption {
	return func(row *ent.Activity) { row.ActivityType = string(kind) }
}

func WithActivityStart(start time.Time) ActivityOption {
	return func(row *ent.Activity) { row.StartAt = start }
}
func WithActivityID(id uuid.UUID) ActivityOption { return func(row *ent.Activity) { row.ID = id } }

type ImportRecord struct {
	File   activities.ActivityFile
	Activity *ent.Activity
	Metadata activities.Metadata
}

// ImportRecord supplies persisted metadata query fixtures; its synthetic file is not parsed as an activity.
func (factory *Factory) ImportRecord(options ...ActivityOption) ImportRecord {
	activity := factory.Activity(options...)
	activityFile := factory.ActivityFile(
		[]byte(factory.faker.UUID()), WithActivityFileOwner(activity.OwnerPid), WithActivityFileID(activity.ID),
	)
	metadata := factory.ImportMetadata(
		WithImportTitle(activity.Title), WithImportInterval(activity.StartAt, activity.StartAt.Add(time.Hour)),
	)

	return ImportRecord{File: activityFile.File, Activity: activity, Metadata: metadata}
}

const UnrelatedHistoryCount = 128

func LastActivityID() uuid.UUID { return uuid.MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff") }
func MidnightActivityTime() time.Time {
	return time.Date(2026, time.October, 28, 23, 50, 0, 0, time.UTC)
}

func (factory *Factory) Activities(count int, options ...ActivityOption) []*ent.Activity {
	rows := make([]*ent.Activity, 0, count)
	for range count {
		rows = append(rows, factory.Activity(options...))
	}

	return rows
}

func (factory *Factory) SavedActivity() activities.Activity {
	row := factory.Activity()

	return activities.Activity{
		ID: row.ID, Title: row.Title, Start: row.StartAt, Location: row.Location,
		Type: activitytypes.Type(row.ActivityType),
	}
}

func (factory *Factory) ImportHistory(ownerID uuid.UUID, before time.Time) []ImportRecord {
	records := make([]ImportRecord, 0, UnrelatedHistoryCount)
	for index := range UnrelatedHistoryCount {
		records = append(records, factory.ImportRecord(
			WithActivityOwner(ownerID), WithActivityStart(before.Add(-time.Duration(index+1)*24*time.Hour)),
		))
	}

	return records
}
