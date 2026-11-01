package fixtures

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"path"
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/google/uuid"
)

type (
	ParsedActivityOption func(*activities.ParsedActivity)
	ImportCommandOption  func(*activities.Command)
	ActivityFileOption   func(*activities.ActivityFile)
)

type ActivityFileFixture struct {
	ActivityFile activities.ActivityFile
	Data         []byte
}

func ActivityTime() time.Time { return time.Date(2026, time.October, 28, 20, 0, 0, 0, time.UTC) }

func (factory *Factory) ParsedActivity(options ...ParsedActivityOption) activities.ParsedActivity {
	parsedActivity := activities.ParsedActivity{
		Title: "Synthetic ride", Start: ActivityTime(), End: ActivityTime().Add(time.Hour),
		Location: "Portland, Oregon", Type: activitytypes.Bike, RawType: "cycling/generic", Timezone: "UTC (FIT)",
	}
	for _, option := range options {
		option(&parsedActivity)
	}

	return parsedActivity
}

func WithParsedActivityInterval(start, end time.Time) ParsedActivityOption {
	return func(parsedActivity *activities.ParsedActivity) { parsedActivity.Start, parsedActivity.End = start, end }
}

func WithParsedActivityType(kind activitytypes.Type) ParsedActivityOption {
	return func(parsedActivity *activities.ParsedActivity) { parsedActivity.Type = kind }
}

func WithParsedActivityTitle(title string) ParsedActivityOption {
	return func(parsedActivity *activities.ParsedActivity) { parsedActivity.Title = title }
}

func (factory *Factory) ImportCommand(options ...ImportCommandOption) activities.Command {
	command := activities.Command{
		ID:     uuid.MustParse(factory.faker.UUID()),
		UserID: uuid.MustParse(factory.faker.UUID()), ActivityFileID: uuid.MustParse(factory.faker.UUID()),
	}
	for _, option := range options {
		option(&command)
	}

	return command
}

func WithImportUser(userID uuid.UUID) ImportCommandOption {
	return func(command *activities.Command) { command.UserID = userID }
}

func WithImportActivityFile(activityFileID uuid.UUID) ImportCommandOption {
	return func(command *activities.Command) { command.ActivityFileID = activityFileID }
}

func (factory *Factory) ActivityFile(data []byte, options ...ActivityFileOption) ActivityFileFixture {
	digest := sha256.Sum256(data)

	activityFile := activities.ActivityFile{
		ID: uuid.MustParse(factory.faker.UUID()), UserID: uuid.MustParse(factory.faker.UUID()),
		Filename: "synthetic.activity", Size: int64(len(data)), SHA256: hex.EncodeToString(digest[:]),
	}
	for _, option := range options {
		option(&activityFile)
	}

	activityFile.ObjectKey = path.Join(activityFile.UserID.String(), activityFile.SHA256[:2], activityFile.SHA256)

	return ActivityFileFixture{ActivityFile: activityFile, Data: bytes.Clone(data)}
}

func WithActivityFileUser(userID uuid.UUID) ActivityFileOption {
	return func(activityFile *activities.ActivityFile) { activityFile.UserID = userID }
}

func WithActivityFileID(id uuid.UUID) ActivityFileOption {
	return func(activityFile *activities.ActivityFile) { activityFile.ID = id }
}

func WithActivityFileFilename(filename string) ActivityFileOption {
	return func(activityFile *activities.ActivityFile) { activityFile.Filename = filename }
}

func ImportedResult(command activities.Command) activities.Result {
	return activities.Result{
		Status: activities.Imported, ActivityID: &command.ID, Duplicates: []activities.Duplicate{},
	}
}

type ImportDecision struct {
	Name       string
	Command    activities.Command
	Duplicates []activities.Duplicate
	Expected   activities.Result
}

func (factory *Factory) ImportDecisions() []ImportDecision {
	command := factory.ImportCommand()
	duplicates := []activities.Duplicate{{Activity: factory.SavedActivity(), Reason: "Overlapping activity"}}

	return []ImportDecision{
		{Name: "new activity", Command: command, Duplicates: []activities.Duplicate{}, Expected: ImportedResult(command)},
		{
			Name: "duplicate ignored", Command: command, Duplicates: duplicates,
			Expected: activities.Result{Status: activities.Ignored, Duplicates: duplicates},
		},
	}
}
