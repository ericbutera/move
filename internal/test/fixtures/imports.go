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
	Data []byte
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
		UserID: uuid.MustParse(factory.faker.UUID()), FileID: uuid.MustParse(factory.faker.UUID()),
	}
	for _, option := range options {
		option(&command)
	}

	return activities.NewCommand(command.UserID, command.FileID, command.AllowDuplicates)
}

func WithImportUser(userID uuid.UUID) ImportCommandOption {
	return func(command *activities.Command) { command.UserID = userID }
}

func WithImportFile(fileID uuid.UUID) ImportCommandOption {
	return func(command *activities.Command) { command.FileID = fileID }
}

func WithAllowDuplicates() ImportCommandOption {
	return func(command *activities.Command) { command.AllowDuplicates = true }
}

func (factory *Factory) ActivityFile(data []byte, options ...ActivityFileOption) ActivityFileFixture {
	digest := sha256.Sum256(data)

	source := activities.ActivityFile{
		ID: uuid.MustParse(factory.faker.UUID()), UserID: uuid.MustParse(factory.faker.UUID()),
		Filename: "synthetic.activity", Size: int64(len(data)), SHA256: hex.EncodeToString(digest[:]),
	}
	for _, option := range options {
		option(&source)
	}

	return ActivityFileFixture{File: source, Data: bytes.Clone(data)}
}

func WithActivityFileUser(userID uuid.UUID) ActivityFileOption {
	return func(source *activities.ActivityFile) { source.UserID = userID }
}

func WithActivityFileID(id uuid.UUID) ActivityFileOption {
	return func(source *activities.ActivityFile) { source.ID = id }
}

func WithActivityFileFilename(filename string) ActivityFileOption {
	return func(source *activities.ActivityFile) { source.Filename = filename }
}

func ImportedResult(command activities.Command) activities.Result {
	return activities.Result{
		Command: command, Status: activities.Imported, ActivityID: &command.ID, Duplicates: []activities.Duplicate{},
	}
}

func RejectedDuplicateResult(command activities.Command) activities.Result {
	return activities.Result{Command: command, Status: activities.RejectedDuplicate, Duplicates: []activities.Duplicate{}}
}

// ImportCommands exercises both duplicate choices for one retained activity file.
func (factory *Factory) ImportCommands() []activities.Command {
	command := factory.ImportCommand()
	allowed := factory.ImportCommand(
		WithImportUser(command.UserID), WithImportFile(command.FileID), WithAllowDuplicates(),
	)

	return []activities.Command{command, allowed}
}

type ImportDecision struct {
	Name       string
	Command    activities.Command
	Duplicates []activities.Duplicate
	Expected   activities.Result
}

func (factory *Factory) ImportDecisions() []ImportDecision {
	commands := factory.ImportCommands()
	command, allowed := commands[0], commands[1]
	duplicates := []activities.Duplicate{{Activity: factory.SavedActivity(), Reason: "Overlapping activity"}}

	rejected := RejectedDuplicateResult(command)
	rejected.Duplicates = duplicates

	permitted := ImportedResult(allowed)
	permitted.Duplicates = duplicates

	return []ImportDecision{
		{
			Name: "new activity", Command: command, Duplicates: []activities.Duplicate{},
			Expected: ImportedResult(command),
		},
		{Name: "duplicate rejected", Command: command, Duplicates: duplicates, Expected: rejected},
		{Name: "duplicate explicitly allowed", Command: allowed, Duplicates: duplicates, Expected: permitted},
	}
}
