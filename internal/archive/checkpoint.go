package archive

import (
	"context"
	"encoding/json"
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// Checkpoint is extraction progress saved in Temporal heartbeat details. Offsets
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
		return invalid("checkpoint does not belong to this archive extraction")
	}

	if err := checkpoint.validateOffset(); err != nil {
		return err
	}

	return checkpoint.validateOutput(source.UserID)
}

func (checkpoint Checkpoint) validateOffset() error {
	if checkpoint.Part < 0 || checkpoint.Part > maxEntries || checkpoint.Offset < 0 || checkpoint.Offset > maxEntries ||
		checkpoint.CompletedEntries < 0 || checkpoint.CompletedEntries > maxEntries ||
		checkpoint.Skipped < 0 || checkpoint.Skipped > maxEntries {
		return invalid("invalid extraction checkpoint offset")
	}

	return nil
}

func (checkpoint Checkpoint) validateOutput(owner uuid.UUID) error {
	if checkpoint.Provider == activity.ProviderStrava && checkpoint.Part == 0 && checkpoint.Total != checkpoint.Offset {
		return invalid("Strava checkpoint row count does not match its offset")
	}

	if checkpoint.Total < 0 || checkpoint.Total > MaxActivities || len(checkpoint.Pending) >= BatchSize ||
		checkpoint.Total != len(checkpoint.Pages)*BatchSize+len(checkpoint.Pending) {
		return invalid("invalid extraction checkpoint output")
	}

	for index, entry := range checkpoint.Pending {
		if entry.Index != len(checkpoint.Pages)*BatchSize+index || (entry.Source == nil) == (entry.Error == "") ||
			(entry.Source != nil && entry.Source.UserID != owner) {
			return invalid("invalid checkpoint entry")
		}
	}

	return nil
}

func (builder *builder) advance(part, offset int) {
	builder.state.Part, builder.state.Offset = part, offset
	if builder.progress != nil {
		builder.progress(builder.state)
	}
}

func (builder *builder) emit(ctx context.Context, entry activity.ArchiveEntry) error {
	if builder.state.Total >= MaxActivities {
		return invalid("too many activity entries")
	}

	if len(entry.Filename) > 255 {
		entry.Filename = entry.Filename[:255]
	}

	entry.Index = builder.state.Total
	builder.state.Pending = append(builder.state.Pending, entry)

	builder.state.Total++
	if len(builder.state.Pending) < BatchSize {
		return nil
	}

	page, err := builder.objects.WriteArtifact(ctx, builder.source.UserID, "extracted.jsonl",
		func(writer io.Writer) error {
			return encodeEntries(writer, builder.state.Pending)
		},
	)
	if err != nil {
		return err
	}

	builder.state.Pages = append(builder.state.Pages, page)
	// Do not reuse the pending backing array: older heartbeat snapshots may still
	// be read by the heartbeat goroutine while extraction proceeds.
	builder.state.Pending = nil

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

func (builder *builder) manifest(ctx context.Context) (activity.ArchiveManifest, error) {
	if builder.state.Total == 0 {
		return activity.ArchiveManifest{}, invalid("no activity recordings found")
	}

	reference, err := builder.objects.WriteArtifact(ctx, builder.source.UserID, "activities.jsonl",
		func(writer io.Writer) error {
			for _, page := range builder.state.Pages {
				data, err := builder.objects.ReadArtifact(ctx, builder.source.UserID, page)
				if err != nil {
					return err
				}

				if _, err := writer.Write(data); err != nil {
					return err
				}
			}

			return encodeEntries(writer, builder.state.Pending)
		},
	)

	return activity.ArchiveManifest{
		URI: reference.URI, SHA256: reference.SHA256,
		Provider: builder.state.Provider, Total: builder.state.Total, Skipped: builder.state.Skipped,
	}, err
}
