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
		ID: uuid.MustParse(factory.faker.UUID()), UserPid: uuid.MustParse(factory.faker.UUID()),
		Title: "Synthetic activity", StartAt: ActivityTime(), Location: "Portland, Oregon",
		ActivityType: string(activitytypes.Bike), CreatedAt: ActivityTime(),
	}
	for _, option := range options {
		option(row)
	}

	return row
}

func WithActivityUser(userID uuid.UUID) ActivityOption {
	return func(row *ent.Activity) { row.UserPid = userID }
}

func WithActivityType(kind activitytypes.Type) ActivityOption {
	return func(row *ent.Activity) { row.ActivityType = string(kind) }
}

func WithActivityStart(start time.Time) ActivityOption {
	return func(row *ent.Activity) { row.StartAt = start }
}
func WithActivityID(id uuid.UUID) ActivityOption { return func(row *ent.Activity) { row.ID = id } }

type ImportRecord struct {
	ActivityFile   activities.ActivityFile
	Activity       *ent.Activity
	ParsedActivity activities.ParsedActivity
}

// ImportRecord supplies saved Activity query fixtures; its synthetic file is not parsed as an activity.
func (factory *Factory) ImportRecord(options ...ActivityOption) ImportRecord {
	activity := factory.Activity(options...)
	activityFile := factory.ActivityFile(
		[]byte(factory.faker.UUID()), WithActivityFileUser(activity.UserPid), WithActivityFileID(activity.ID),
	)
	parsedActivity := factory.ParsedActivity(
		WithParsedActivityTitle(activity.Title),
		WithParsedActivityInterval(activity.StartAt, activity.StartAt.Add(time.Hour)),
	)

	return ImportRecord{ActivityFile: activityFile.ActivityFile, Activity: activity, ParsedActivity: parsedActivity}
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

func (factory *Factory) ImportHistory(userID uuid.UUID, before time.Time) []ImportRecord {
	records := make([]ImportRecord, 0, UnrelatedHistoryCount)
	for index := range UnrelatedHistoryCount {
		records = append(records, factory.ImportRecord(
			WithActivityUser(userID), WithActivityStart(before.Add(-time.Duration(index+1)*24*time.Hour)),
		))
	}

	return records
}
