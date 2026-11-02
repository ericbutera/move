package archive

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// Batch returns at most BatchSize descriptors; normalized observations never enter workflow history.
func (extractor *Extractor) Batch(ctx context.Context, source activity.Import,
	manifest activity.ArchiveManifest, offset int,
) (activity.ArchiveBatch, error) {
	result := activity.ArchiveBatch{Entries: []activity.ArchiveEntry{}, Next: offset}
	if offset < 0 || offset > manifest.Total || manifest.Total > MaxActivities {
		return result, Invalid("invalid manifest offset")
	}

	data, err := extractor.objects.ReadArtifact(ctx, source.UserID,
		activity.ObjectReference{URI: manifest.URI, SHA256: manifest.SHA256})
	if err != nil {
		return result, err
	}

	if manifest.Version == 0 {
		return scanBatch(data, source.UserID, 0, offset, manifest.Total)
	}

	if manifest.Version != 2 {
		return result, Invalid("unsupported activity manifest version")
	}

	var pages []activity.ObjectReference
	if err := json.Unmarshal(data, &pages); err != nil || len(pages) != (manifest.Total+BatchSize-1)/BatchSize {
		return result, Invalid("corrupt activity manifest index")
	}

	if offset == manifest.Total {
		result.Done = true

		return result, nil
	}

	if offset%BatchSize != 0 {
		return result, Invalid("invalid manifest page offset")
	}

	data, err = extractor.objects.ReadArtifact(ctx, source.UserID, pages[offset/BatchSize])
	if err != nil {
		return result, err
	}

	result, err = scanBatch(data, source.UserID, offset, offset, min(offset+BatchSize, manifest.Total))
	result.Done = result.Next == manifest.Total

	return result, err
}

func scanBatch(data []byte, owner uuid.UUID, first, offset, total int) (activity.ArchiveBatch, error) {
	result := activity.ArchiveBatch{Entries: []activity.ArchiveEntry{}, Next: offset}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 4096), 64*1024)

	index := first

	for scanner.Scan() {
		var entry activity.ArchiveEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil || entry.Index != index ||
			(entry.Source == nil) == (entry.Error == "") ||
			(entry.Source != nil && entry.Source.UserID != owner) {
			return result, Invalid("corrupt activity manifest page")
		}

		if index >= offset && len(result.Entries) < BatchSize {
			result.Entries = append(result.Entries, entry)
			result.Next++
		}

		index++
	}

	if err := scanner.Err(); err != nil {
		return result, Invalid("oversized or corrupt manifest record")
	}

	if index != total {
		return result, Invalid("incomplete activity manifest page")
	}

	result.Done = result.Next == total

	return result, nil
}

func (extractor *Extractor) Record(ctx context.Context, batch activity.ArchiveReportBatch,
) (activity.ObjectReference, error) {
	return extractor.objects.WriteArtifact(ctx, batch.Source.UserID, "results.jsonl", func(writer io.Writer) error {
		encoder := json.NewEncoder(writer)
		for _, item := range batch.Items {
			if err := encoder.Encode(item); err != nil {
				return err
			}
		}

		return nil
	})
}

func (extractor *Extractor) Finish(ctx context.Context, source activity.Import, pages []activity.ObjectReference,
) (activity.ObjectReference, error) {
	return extractor.objects.WriteArtifact(ctx, source.UserID, "report.json", func(writer io.Writer) error {
		return json.NewEncoder(writer).Encode(pages)
	})
}
