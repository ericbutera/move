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
	workspace activity.ArchiveWorkspace, position activity.ArchivePosition,
) (activity.ArchiveBatch, error) {
	return steps.readArchive(ctx, source, workspace, position, garminarchive.Extract)
}

func (steps *Activities) ReadStravaArchive(ctx context.Context, source activity.Import,
	workspace activity.ArchiveWorkspace, position activity.ArchivePosition,
) (activity.ArchiveBatch, error) {
	return steps.readArchive(ctx, source, workspace, position, stravaarchive.Extract)
}

func (steps *Activities) readArchive(ctx context.Context, source activity.Import,
	workspace activity.ArchiveWorkspace, position activity.ArchivePosition, extract archive.Extract,
) (activity.ArchiveBatch, error) {
	if err := activity.ValidateArchivePayload([]any{source, workspace, position}); err != nil {
		return activity.ArchiveBatch{}, contentError(err)
	}

	stopHeartbeat := startArchiveHeartbeat(ctx)
	defer stopHeartbeat()

	result, err := steps.Archives.Batch(ctx, source, workspace, position, extract)

	return archiveOutput(result, err)
}

func (steps *Activities) PrepareArchive(ctx context.Context, request activity.PrepareArchiveRequest) error {
	if err := activity.ValidateArchivePayload(request); err != nil {
		return contentError(err)
	}

	if !request.Provider.Valid() {
		return contentError(archive.Invalid("unsupported archive provider"))
	}

	var nested func(string) bool
	if request.Provider == activity.ProviderGarmin {
		nested = garminarchive.UploadedPart
	}

	stopHeartbeat := startArchiveHeartbeat(ctx)
	defer stopHeartbeat()

	return contentError(steps.Archives.Prepare(ctx, request.Source, request.Workspace, nested))
}

func (steps *Activities) CleanupArchive(ctx context.Context, source activity.Import,
	workspace activity.ArchiveWorkspace,
) error {
	if err := activity.ValidateArchivePayload([]any{source, workspace}); err != nil {
		return contentError(err)
	}

	stopHeartbeat := startArchiveHeartbeat(ctx)
	defer stopHeartbeat()

	return contentError(steps.Archives.Cleanup(ctx, source, workspace))
}

func startArchiveHeartbeat(ctx context.Context) func() {
	heartbeat, stop := context.WithCancel(ctx)

	done := make(chan struct{})
	go archiveHeartbeat(heartbeat, done)

	return func() { stop(); <-done }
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
