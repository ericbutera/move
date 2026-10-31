package fixtures

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/google/uuid"
)

type (
	ImportMetadataOption func(*activities.Metadata)
	ImportCommandOption  func(*activities.Command)
	ActivityFileOption   func(*activities.ActivityFile)
)

type ActivityFileFixture struct {
	File activities.ActivityFile
	Data   []byte
}

func ActivityTime() time.Time { return time.Date(2026, time.October, 28, 20, 0, 0, 0, time.UTC) }

func (factory *Factory) ImportMetadata(options ...ImportMetadataOption) activities.Metadata {
	metadata := activities.Metadata{
		Title: "Synthetic ride", Start: ActivityTime(), End: ActivityTime().Add(time.Hour),
		Location: "Portland, Oregon", Type: activitytypes.Bike, RawType: "cycling/generic", Timezone: "UTC (FIT)",
	}
	for _, option := range options {
		option(&metadata)
	}

	return metadata
}

func WithImportInterval(start, end time.Time) ImportMetadataOption {
	return func(metadata *activities.Metadata) { metadata.Start, metadata.End = start, end }
}

func WithImportType(kind activitytypes.Type) ImportMetadataOption {
	return func(metadata *activities.Metadata) { metadata.Type = kind }
}

func WithImportTitle(title string) ImportMetadataOption {
	return func(metadata *activities.Metadata) { metadata.Title = title }
}

func (factory *Factory) ImportCommand(options ...ImportCommandOption) activities.Command {
	command := activities.Command{
		ID:      uuid.MustParse(factory.faker.UUID()),
		OwnerID: uuid.MustParse(factory.faker.UUID()), FileID: uuid.MustParse(factory.faker.UUID()),
	}
	for _, option := range options {
		option(&command)
	}

	return command
}

func WithImportOwner(ownerID uuid.UUID) ImportCommandOption {
	return func(command *activities.Command) { command.OwnerID = ownerID }
}

func WithImportFile(fileID uuid.UUID) ImportCommandOption {
	return func(command *activities.Command) { command.FileID = fileID }
}

func (factory *Factory) ActivityFile(data []byte, options ...ActivityFileOption) ActivityFileFixture {
	digest := sha256.Sum256(data)

	activityFile := activities.ActivityFile{
		ID: uuid.MustParse(factory.faker.UUID()), OwnerID: uuid.MustParse(factory.faker.UUID()),
		Filename: "synthetic.activity", Size: int64(len(data)), SHA256: hex.EncodeToString(digest[:]),
	}
	for _, option := range options {
		option(&activityFile)
	}

	return ActivityFileFixture{File: activityFile, Data: bytes.Clone(data)}
}

func WithActivityFileOwner(ownerID uuid.UUID) ActivityFileOption {
	return func(activityFile *activities.ActivityFile) { activityFile.OwnerID = ownerID }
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
