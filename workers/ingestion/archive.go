package ingestion

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/activity"
	sdkactivity "go.temporal.io/sdk/activity"
)

func (steps *Activities) ExtractGarmin(ctx context.Context, source activity.Import) (activity.ArchiveManifest, error) {
	return steps.extractArchive(ctx, source, activity.ProviderGarmin)
}

func (steps *Activities) ExtractStrava(ctx context.Context, source activity.Import) (activity.ArchiveManifest, error) {
	return steps.extractArchive(ctx, source, activity.ProviderStrava)
}

func (steps *Activities) extractArchive(ctx context.Context, source activity.Import, provider activity.Provider,
) (activity.ArchiveManifest, error) {
	// Extraction can stream many files. Heartbeats preserve normal Temporal failure detection.
	heartbeat, stop := context.WithCancel(ctx)
	defer stop()

	go archiveHeartbeat(heartbeat)

	result, err := steps.Archives.Extract(ctx, source, provider)

	return result, contentError(err)
}

func archiveHeartbeat(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sdkactivity.RecordHeartbeat(ctx)
		}
	}
}

func (steps *Activities) ReadArchiveBatch(ctx context.Context, source activity.Import,
	manifest activity.ArchiveManifest, offset int,
) (activity.ArchiveBatch, error) {
	result, err := steps.Archives.Batch(ctx, source, manifest, offset)

	return result, contentError(err)
}

func (steps *Activities) RecordArchiveBatch(ctx context.Context, batch activity.ArchiveReportBatch,
) (activity.ObjectReference, error) {
	result, err := steps.Archives.Record(ctx, batch)

	return result, contentError(err)
}

func (steps *Activities) FinishArchiveReport(ctx context.Context, source activity.Import,
	pages []activity.ObjectReference,
) (activity.ObjectReference, error) {
	result, err := steps.Archives.Finish(ctx, source, pages)

	return result, contentError(err)
}
