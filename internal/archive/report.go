package archive

import (
	"context"
	"encoding/json"
	"io"

	"github.com/ericbutera/move/internal/activity"
)

// Report is a permanent batch of import outcomes. The last report links all prior
// batches; no accumulated index or temporary recovery state is stored externally.
type Report struct {
	ArchiveSHA256 string                       `json:"archive_sha256"`
	Previous      *activity.ObjectReference    `json:"previous,omitempty"`
	Items         []activity.ArchiveItemResult `json:"items"`
}

func (extractor *Extractor) Record(ctx context.Context, batch activity.ArchiveReportBatch,
) (activity.ObjectReference, error) {
	if err := activity.ValidateArchivePayload(batch); err != nil {
		return activity.ObjectReference{}, err
	}

	if len(batch.Items) > BatchSize {
		return activity.ObjectReference{}, Invalid("too many report items")
	}

	if batch.Previous != nil {
		data, err := extractor.objects.ReadArtifact(ctx, batch.Source.UserID, *batch.Previous)
		if err != nil {
			return activity.ObjectReference{}, err
		}

		var previous Report
		if err := json.Unmarshal(data, &previous); err != nil || previous.ArchiveSHA256 != batch.Source.SHA256 {
			return activity.ObjectReference{}, Invalid("report does not belong to this archive")
		}
	}

	return extractor.objects.WriteArtifact(ctx, batch.Source.UserID, "results.json", func(writer io.Writer) error {
		return json.NewEncoder(writer).Encode(Report{
			ArchiveSHA256: batch.Source.SHA256, Previous: batch.Previous, Items: batch.Items,
		})
	})
}
