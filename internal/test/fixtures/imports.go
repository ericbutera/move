package fixtures

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/importer"
	"github.com/google/uuid"
)

type (
	ImportMetadataOption func(*importer.Metadata)
	ImportCommandOption  func(*importer.Command)
	RecordingOption      func(*importer.Source)
)

type RecordingFixture struct {
	Source importer.Source
	Data   []byte
}

func RecordingTime() time.Time { return time.Date(2026, time.October, 28, 20, 0, 0, 0, time.UTC) }

func (factory *Factory) ImportMetadata(options ...ImportMetadataOption) importer.Metadata {
	metadata := importer.Metadata{
		Title: "Synthetic ride", Start: RecordingTime(), End: RecordingTime().Add(time.Hour),
		Location: "Portland, Oregon", Type: activitytypes.Bike, RawType: "cycling/generic", Timezone: "UTC (FIT)",
	}
	for _, option := range options {
		option(&metadata)
	}

	return metadata
}

func WithImportInterval(start, end time.Time) ImportMetadataOption {
	return func(metadata *importer.Metadata) { metadata.Start, metadata.End = start, end }
}

func WithImportType(kind activitytypes.Type) ImportMetadataOption {
	return func(metadata *importer.Metadata) { metadata.Type = kind }
}

func WithImportTitle(title string) ImportMetadataOption {
	return func(metadata *importer.Metadata) { metadata.Title = title }
}

func (factory *Factory) ImportCommand(options ...ImportCommandOption) importer.Command {
	command := importer.Command{
		OwnerID: uuid.MustParse(factory.faker.UUID()), SourceID: uuid.MustParse(factory.faker.UUID()),
	}
	for _, option := range options {
		option(&command)
	}

	return importer.NewCommand(command.OwnerID, command.SourceID, command.AllowDuplicates)
}

func WithImportOwner(ownerID uuid.UUID) ImportCommandOption {
	return func(command *importer.Command) { command.OwnerID = ownerID }
}

func WithImportSource(sourceID uuid.UUID) ImportCommandOption {
	return func(command *importer.Command) { command.SourceID = sourceID }
}

func WithAllowDuplicates() ImportCommandOption {
	return func(command *importer.Command) { command.AllowDuplicates = true }
}

func (factory *Factory) Recording(data []byte, options ...RecordingOption) RecordingFixture {
	digest := sha256.Sum256(data)

	source := importer.Source{
		ID: uuid.MustParse(factory.faker.UUID()), OwnerID: uuid.MustParse(factory.faker.UUID()),
		Filename: "synthetic.recording", Size: int64(len(data)), SHA256: hex.EncodeToString(digest[:]),
	}
	for _, option := range options {
		option(&source)
	}

	return RecordingFixture{Source: source, Data: bytes.Clone(data)}
}

func WithRecordingOwner(ownerID uuid.UUID) RecordingOption {
	return func(source *importer.Source) { source.OwnerID = ownerID }
}

func WithRecordingID(id uuid.UUID) RecordingOption {
	return func(source *importer.Source) { source.ID = id }
}

func WithRecordingFilename(filename string) RecordingOption {
	return func(source *importer.Source) { source.Filename = filename }
}

func ImportedResult(command importer.Command) importer.Result {
	return importer.Result{
		Command: command, Status: importer.Imported, ActivityID: &command.ID, Duplicates: []importer.Duplicate{},
	}
}

func RejectedDuplicateResult(command importer.Command) importer.Result {
	return importer.Result{Command: command, Status: importer.RejectedDuplicate, Duplicates: []importer.Duplicate{}}
}

// ImportCommands exercises both duplicate choices for one retained source.
func (factory *Factory) ImportCommands() []importer.Command {
	command := factory.ImportCommand()
	allowed := factory.ImportCommand(
		WithImportOwner(command.OwnerID), WithImportSource(command.SourceID), WithAllowDuplicates(),
	)

	return []importer.Command{command, allowed}
}

type PublicationDecision struct {
	Name       string
	Command    importer.Command
	Duplicates []importer.Duplicate
	Expected   importer.Result
}

func (factory *Factory) PublicationDecisions() []PublicationDecision {
	commands := factory.ImportCommands()
	command, allowed := commands[0], commands[1]
	duplicates := []importer.Duplicate{{Activity: factory.PublishedActivity(), Reason: "Overlapping activity"}}

	rejected := RejectedDuplicateResult(command)
	rejected.Duplicates = duplicates

	permitted := ImportedResult(allowed)
	permitted.Duplicates = duplicates

	return []PublicationDecision{
		{
			Name: "new activity", Command: command, Duplicates: []importer.Duplicate{},
			Expected: ImportedResult(command),
		},
		{Name: "duplicate rejected", Command: command, Duplicates: duplicates, Expected: rejected},
		{Name: "duplicate explicitly allowed", Command: allowed, Duplicates: duplicates, Expected: permitted},
	}
}
