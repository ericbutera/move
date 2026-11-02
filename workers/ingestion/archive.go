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
	if err := activity.ValidateArchivePayload(source); err != nil {
		return activity.ArchiveManifest{}, contentError(err)
	}

	checkpoint, err := steps.restoreCheckpoint(ctx, source, provider)
	if err != nil {
		return activity.ArchiveManifest{}, contentError(err)
	}

	var latest atomic.Pointer[archive.CheckpointReference]

	heartbeat, stop := context.WithCancel(ctx)
	done := make(chan struct{})

	defer func() { stop(); <-done }()

	go archiveHeartbeat(heartbeat, &latest, done)

	result, err := steps.Archives.Resume(ctx, source, provider, extract, checkpoint,
		func(current archive.CheckpointReference) {
			latest.Store(&current)
			sdkactivity.RecordHeartbeat(ctx, current)
		})

	return archiveOutput(result, err)
}

// Keep the last progress details on periodic heartbeats too. An empty heartbeat
// here would replace the resume offset while a slow object read is in flight.
func archiveHeartbeat(ctx context.Context, latest *atomic.Pointer[archive.CheckpointReference], done chan struct{}) {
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
	if err := activity.ValidateArchivePayload([]any{source, manifest, offset}); err != nil {
		return activity.ArchiveBatch{}, contentError(err)
	}

	result, err := steps.Archives.Batch(ctx, source, manifest, offset)

	return archiveOutput(result, err)
}

func (steps *Activities) RecordArchiveBatch(ctx context.Context, batch activity.ArchiveReportBatch,
) (activity.ObjectReference, error) {
	if err := activity.ValidateArchivePayload(batch); err != nil {
		return activity.ObjectReference{}, contentError(err)
	}

	result, err := steps.Archives.Record(ctx, batch)

	return archiveOutput(result, err)
}

func (steps *Activities) FinishArchiveReport(ctx context.Context, source activity.Import,
	pages []activity.ObjectReference,
) (activity.ObjectReference, error) {
	if err := activity.ValidateArchivePayload([]any{source, pages}); err != nil {
		return activity.ObjectReference{}, contentError(err)
	}

	result, err := steps.Archives.Finish(ctx, source, pages)

	return archiveOutput(result, err)
}

// Legacy inline details are read once and republished externally; no new heartbeat emits them.
func (steps *Activities) restoreCheckpoint(ctx context.Context, source activity.Import,
	provider activity.Provider,
) (archive.CheckpointReference, error) {
	if !sdkactivity.HasHeartbeatDetails(ctx) {
		return archive.CheckpointReference{}, nil
	}

	var envelope struct{ Version int }
	if err := sdkactivity.GetHeartbeatDetails(ctx, &envelope); err != nil {
		return archive.CheckpointReference{}, fmt.Errorf("%w: cannot decode extraction checkpoint", archive.ErrInvalidArchive)
	}

	switch envelope.Version {
	case 1:
		var legacy archive.Checkpoint
		if err := sdkactivity.GetHeartbeatDetails(ctx, &legacy); err != nil {
			return archive.CheckpointReference{}, err
		}

		return steps.Archives.SaveCheckpoint(ctx, source, provider, legacy)
	case 2:
		var reference archive.CheckpointReference

		err := sdkactivity.GetHeartbeatDetails(ctx, &reference)

		return reference, err
	default:
		return archive.CheckpointReference{}, fmt.Errorf("%w: unsupported checkpoint version", archive.ErrInvalidArchive)
	}
}

func archiveOutput[T any](result T, err error) (T, error) {
	if err == nil {
		err = activity.ValidateArchivePayload(result)
	}

	if err != nil {
		var zero T

		return zero, contentError(err)
	}

	return result, nil
}
