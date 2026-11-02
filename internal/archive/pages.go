package archive

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"

	"github.com/ericbutera/move/internal/activity"
)

// Batch returns at most BatchSize descriptors; normalized observations never enter workflow history.
func (extractor *Extractor) Batch(ctx context.Context, source activity.Import,
	manifest activity.ArchiveManifest, offset int,
) (activity.ArchiveBatch, error) {
	result := activity.ArchiveBatch{Entries: []activity.ArchiveEntry{}, Next: offset}
	if offset < 0 || offset > manifest.Total || manifest.Total > MaxActivities {
		return result, invalid("invalid manifest offset")
	}

	data, err := extractor.objects.ReadArtifact(ctx, source.UserID,
		activity.ObjectReference{URI: manifest.URI, SHA256: manifest.SHA256})
	if err != nil {
		return result, err
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 4096), 64*1024)

	index := 0
	for scanner.Scan() {
		if index >= offset && len(result.Entries) < BatchSize {
			var entry activity.ArchiveEntry
			if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil || entry.Index != index ||
				(entry.Source == nil) == (entry.Error == "") ||
				(entry.Source != nil && entry.Source.UserID != source.UserID) {
				return result, invalid("corrupt activity manifest")
			}

			result.Entries = append(result.Entries, entry)
			result.Next++
		}

		index++
	}

	if err := scanner.Err(); err != nil {
		return result, invalid("oversized or corrupt manifest record")
	}

	if index != manifest.Total {
		return result, invalid("incomplete activity manifest")
	}

	result.Done = result.Next == manifest.Total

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
