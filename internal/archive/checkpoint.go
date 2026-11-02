package archive

import (
	"context"
	"encoding/json"
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// Checkpoint is extraction progress persisted as an immutable object, never a new heartbeat payload. Offsets
// identify ZIP entries/CSV rows, never arbitrary offsets in compressed bytes.
// Pages contain exactly BatchSize completed descriptors. Pending is smaller than
// one page and references only originals/metadata already retained successfully.
type Checkpoint struct {
	Version       int               `json:"version"`
	Owner         uuid.UUID         `json:"owner"`
	ArchiveSHA256 string            `json:"archive_sha256"`
	Provider      activity.Provider `json:"provider"`
	// Part is the next sorted Garmin ZIP part. Strava uses 0 for CSV and 1 for complete.
	Part int `json:"part"`
	// Offset is the next ZIP entry or CSV row within that part.
	Offset int `json:"offset"`
	// CompletedEntries counts entries in completed nested ZIP parts, excluding the root/current ZIP.
	// The JSON key stays compatible with already recorded Temporal checkpoints.
	CompletedEntries int `json:"members"`
	// Total counts extraction outcomes, including files that will later fail loading.
	Total   int                        `json:"total"`
	Skipped int                        `json:"skipped"`
	Pages   []activity.ObjectReference `json:"pages,omitempty"`
	Pending []activity.ArchiveEntry    `json:"pending,omitempty"`
}

func (checkpoint Checkpoint) validate(source activity.Import, provider activity.Provider) error {
	if checkpoint.Version != 1 || checkpoint.Owner != source.UserID || checkpoint.ArchiveSHA256 != source.SHA256 ||
		checkpoint.Provider != provider {
		return Invalid("checkpoint does not belong to this archive extraction")
	}

	if err := checkpoint.validateOffset(); err != nil {
		return err
	}

	return checkpoint.validateOutput(source.UserID)
}

func (checkpoint Checkpoint) validateOffset() error {
	if checkpoint.Part < 0 || checkpoint.Part > MaxEntries || checkpoint.Offset < 0 || checkpoint.Offset > MaxEntries ||
		checkpoint.CompletedEntries < 0 || checkpoint.CompletedEntries > MaxEntries ||
		checkpoint.Skipped < 0 || checkpoint.Skipped > MaxEntries {
		return Invalid("invalid extraction checkpoint offset")
	}

	return nil
}

func (checkpoint Checkpoint) validateOutput(owner uuid.UUID) error {
	if checkpoint.Total < 0 || checkpoint.Total > MaxActivities || len(checkpoint.Pending) >= BatchSize ||
		checkpoint.Total != len(checkpoint.Pages)*BatchSize+len(checkpoint.Pending) {
		return Invalid("invalid extraction checkpoint output")
	}

	for index, entry := range checkpoint.Pending {
		if entry.Index != len(checkpoint.Pages)*BatchSize+index || (entry.Source == nil) == (entry.Error == "") ||
			(entry.Source != nil && entry.Source.UserID != owner) {
			return Invalid("invalid checkpoint entry")
		}
	}

	return nil
}

func (extraction *Extraction) Advance(ctx context.Context, part, offset int) error {
	extraction.state.Part, extraction.state.Offset = part, offset
	extractor := New(extraction.objects)

	reference, err := extractor.SaveCheckpoint(ctx, extraction.source, extraction.state.Provider, extraction.state)
	if err != nil {
		return err
	}

	if extraction.progress != nil {
		extraction.progress(reference)
	}

	return nil
}

func (extraction *Extraction) Emit(ctx context.Context, entry activity.ArchiveEntry) error {
	if extraction.state.Total >= MaxActivities {
		return Invalid("too many activity entries")
	}

	if len(entry.Filename) > 255 {
		entry.Filename = entry.Filename[:255]
	}

	entry.Index = extraction.state.Total
	extraction.state.Pending = append(extraction.state.Pending, entry)

	extraction.state.Total++
	if len(extraction.state.Pending) < BatchSize {
		return nil
	}

	page, err := extraction.objects.WriteArtifact(ctx, extraction.source.UserID, "extracted.jsonl",
		func(writer io.Writer) error {
			return encodeEntries(writer, extraction.state.Pending)
		},
	)
	if err != nil {
		return err
	}

	extraction.state.Pages = append(extraction.state.Pages, page)
	extraction.state.Pending = nil

	return nil
}

func encodeEntries(writer io.Writer, entries []activity.ArchiveEntry) error {
	encoder := json.NewEncoder(writer)
	for _, entry := range entries {
		if err := encoder.Encode(entry); err != nil {
			return err
		}
	}

	return nil
}

func (extraction *Extraction) manifest(ctx context.Context) (activity.ArchiveManifest, error) {
	if extraction.state.Total == 0 {
		return activity.ArchiveManifest{}, Invalid("no activity recordings found")
	}

	pages := append([]activity.ObjectReference(nil), extraction.state.Pages...)
	if len(extraction.state.Pending) > 0 {
		page, err := extraction.objects.WriteArtifact(ctx, extraction.source.UserID, "extracted.jsonl",
			func(writer io.Writer) error { return encodeEntries(writer, extraction.state.Pending) })
		if err != nil {
			return activity.ArchiveManifest{}, err
		}

		pages = append(pages, page)
	}

	reference, err := extraction.objects.WriteArtifact(ctx, extraction.source.UserID, "activities.json",
		func(writer io.Writer) error { return json.NewEncoder(writer).Encode(pages) })

	return activity.ArchiveManifest{
		Version: 2, URI: reference.URI, SHA256: reference.SHA256,
		Provider: extraction.state.Provider, Total: extraction.state.Total, Skipped: extraction.state.Skipped,
	}, err
}
