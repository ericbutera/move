package ingestion

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	garminarchive "github.com/ericbutera/move/internal/integrations/garmin/archive"
	stravaarchive "github.com/ericbutera/move/internal/integrations/strava/archive"
	sdkactivity "go.temporal.io/sdk/activity"
)

func (steps *Activities) ReadGarminArchive(ctx context.Context, source activity.Import,
	position activity.ArchivePosition,
) (activity.ArchiveBatch, error) {
	return steps.readArchive(ctx, source, position, garminarchive.Extract)
}

func (steps *Activities) ReadStravaArchive(ctx context.Context, source activity.Import,
	position activity.ArchivePosition,
) (activity.ArchiveBatch, error) {
	return steps.readArchive(ctx, source, position, stravaarchive.Extract)
}

func (steps *Activities) readArchive(ctx context.Context, source activity.Import,
	position activity.ArchivePosition, extract archive.Extract,
) (activity.ArchiveBatch, error) {
	if err := activity.ValidateArchivePayload([]any{source, position}); err != nil {
		return activity.ArchiveBatch{}, contentError(err)
	}

	heartbeat, stop := context.WithCancel(ctx)
	done := make(chan struct{})

	defer func() { stop(); <-done }()

	go archiveHeartbeat(heartbeat, done)

	result, err := steps.Archives.Batch(ctx, source, position, extract)

	return archiveOutput(result, err)
}

// Heartbeats provide liveness only. Recovery rereads the bounded batch from its Activity input.
func archiveHeartbeat(ctx context.Context, done chan struct{}) {
	defer close(done)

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

func (steps *Activities) RecordArchiveBatch(ctx context.Context, batch activity.ArchiveReportBatch,
) (activity.ObjectReference, error) {
	if err := activity.ValidateArchivePayload(batch); err != nil {
		return activity.ObjectReference{}, contentError(err)
	}

	result, err := steps.Archives.Record(ctx, batch)

	return archiveOutput(result, err)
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
