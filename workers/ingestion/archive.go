package ingestion

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	garminarchive "github.com/ericbutera/move/internal/integrations/garmin/archive"
	stravaarchive "github.com/ericbutera/move/internal/integrations/strava/archive"
	sdkactivity "go.temporal.io/sdk/activity"
)

func (steps *Activities) ExtractGarmin(ctx context.Context, source activity.Import) (activity.ArchiveManifest, error) {
	return steps.extractArchive(ctx, source, activity.ProviderGarmin, garminarchive.Extract)
}

func (steps *Activities) ExtractStrava(ctx context.Context, source activity.Import) (activity.ArchiveManifest, error) {
	return steps.extractArchive(ctx, source, activity.ProviderStrava, stravaarchive.Extract)
}

func (steps *Activities) extractArchive(ctx context.Context, source activity.Import,
	provider activity.Provider, extract archive.Extract,
) (activity.ArchiveManifest, error) {
	var checkpoint archive.Checkpoint
	if sdkactivity.HasHeartbeatDetails(ctx) {
		if err := sdkactivity.GetHeartbeatDetails(ctx, &checkpoint); err != nil || checkpoint.Version != 1 {
			failure := fmt.Errorf("%w: cannot restore extraction checkpoint", archive.ErrInvalidArchive)

			return activity.ArchiveManifest{}, contentError(failure)
		}
	}

	var latest atomic.Pointer[archive.Checkpoint]

	heartbeat, stop := context.WithCancel(ctx)
	done := make(chan struct{})

	defer func() { stop(); <-done }()

	go archiveHeartbeat(heartbeat, &latest, done)

	result, err := steps.Archives.Resume(ctx, source, provider, extract, checkpoint, func(current archive.Checkpoint) {
		latest.Store(&current)
		sdkactivity.RecordHeartbeat(ctx, current)
	})

	return result, contentError(err)
}

// Keep the last progress details on periodic heartbeats too. An empty heartbeat
// here would replace the resume offset while a slow object read is in flight.
func archiveHeartbeat(ctx context.Context, latest *atomic.Pointer[archive.Checkpoint], done chan struct{}) {
	defer close(done)

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if checkpoint := latest.Load(); checkpoint != nil {
				sdkactivity.RecordHeartbeat(ctx, *checkpoint)
			}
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
