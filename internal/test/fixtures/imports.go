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
	ActivityFileOption   func(*activities.Source)
)

type ActivityFileFixture struct {
	Source activities.Source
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
		OwnerID: uuid.MustParse(factory.faker.UUID()), SourceID: uuid.MustParse(factory.faker.UUID()),
	}
	for _, option := range options {
		option(&command)
	}

	return activities.NewCommand(command.OwnerID, command.SourceID, command.AllowDuplicates)
}

func WithImportOwner(ownerID uuid.UUID) ImportCommandOption {
	return func(command *activities.Command) { command.OwnerID = ownerID }
}

func WithImportSource(sourceID uuid.UUID) ImportCommandOption {
	return func(command *activities.Command) { command.SourceID = sourceID }
}

func WithAllowDuplicates() ImportCommandOption {
	return func(command *activities.Command) { command.AllowDuplicates = true }
}

func (factory *Factory) ActivityFile(data []byte, options ...ActivityFileOption) ActivityFileFixture {
	digest := sha256.Sum256(data)

	source := activities.Source{
		ID: uuid.MustParse(factory.faker.UUID()), OwnerID: uuid.MustParse(factory.faker.UUID()),
		Filename: "synthetic.activity", Size: int64(len(data)), SHA256: hex.EncodeToString(digest[:]),
	}
	for _, option := range options {
		option(&source)
	}

	return ActivityFileFixture{Source: source, Data: bytes.Clone(data)}
}

func WithActivityFileOwner(ownerID uuid.UUID) ActivityFileOption {
	return func(source *activities.Source) { source.OwnerID = ownerID }
}

func WithActivityFileID(id uuid.UUID) ActivityFileOption {
	return func(source *activities.Source) { source.ID = id }
}

func WithActivityFileFilename(filename string) ActivityFileOption {
	return func(source *activities.Source) { source.Filename = filename }
}

func ImportedResult(command activities.Command) activities.Result {
	return activities.Result{
		Command: command, Status: activities.Imported, ActivityID: &command.ID, Duplicates: []activities.Duplicate{},
	}
}

func RejectedDuplicateResult(command activities.Command) activities.Result {
	return activities.Result{Command: command, Status: activities.RejectedDuplicate, Duplicates: []activities.Duplicate{}}
}

// ImportCommands exercises both duplicate choices for one retained source.
func (factory *Factory) ImportCommands() []activities.Command {
	command := factory.ImportCommand()
	allowed := factory.ImportCommand(
		WithImportOwner(command.OwnerID), WithImportSource(command.SourceID), WithAllowDuplicates(),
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
