package worker

import (
	"context"
	"fmt"
	"io"

	"github.com/ericbutera/move/internal/activities"
	stravaactivities "github.com/ericbutera/move/internal/integrations/strava/activities"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/samber/mo"
)

type Deliveries interface {
	Find(context.Context, uuid.UUID) (mo.Option[stravaactivities.Receipt], error)
	CheckConnection(context.Context, stravaactivities.Delivery) error
}

type ActivityFiles interface {
	PutReader(context.Context, activities.ActivityFile, io.Reader) (activities.ActivityFile, error)
}
type ActivityImports interface {
	CreateImport(context.Context, activities.Command) error
}
type Client interface {
	Open(context.Context, uuid.UUID, *stravav1.RetainedSource) (io.Reader, error)
}

type Processor struct {
	deliveries Deliveries
	imports    ActivityImports
	files      ActivityFiles
	reader     Client
	appID      string
}

func NewProcessor(
	deliveries Deliveries, imports ActivityImports, files ActivityFiles, reader Client, appID string,
) *Processor {
	return &Processor{deliveries: deliveries, imports: imports, files: files, reader: reader, appID: appID}
}

// PrepareActivityFile verifies the current connection and retains original bytes without parsing them.
func (steps *Processor) PrepareActivityFile(
	ctx context.Context, input workflows.ImportInput,
) (activities.ImportInput, error) {
	saved, err := steps.deliveries.Find(ctx, input.DeliveryID)
	if err != nil {
		return activities.ImportInput{}, err
	}

	receipt, found := saved.Get()
	if !found {
		return activities.ImportInput{}, activities.ErrNotFound
	}

	accepted, err := stravaactivities.DecodeDelivery(receipt, input.UserID, steps.appID)
	if err != nil {
		return activities.ImportInput{}, err
	}

	if err = steps.deliveries.CheckConnection(ctx, accepted); err != nil {
		return activities.ImportInput{}, err
	}

	fileInfo, err := stravaactivities.ActivityJSONFile(accepted)
	if err != nil {
		return activities.ImportInput{}, err
	}

	content, err := steps.reader.Open(ctx, input.UserID, fileInfo)
	if err != nil {
		return activities.ImportInput{}, err
	}

	filename := fmt.Sprintf("%d.json", accepted.ActivityID)

	file, err := activities.NewActivityFileFromHash(
		input.UserID, filename, fileInfo.GetSha256(), int64(fileInfo.GetByteLength()),
	)
	if err != nil {
		return activities.ImportInput{}, err
	}

	file, err = steps.files.PutReader(ctx, file, content)
	if err != nil {
		return activities.ImportInput{}, err
	}

	command := activities.Command{ID: receipt.ID, UserID: input.UserID, ActivityFileID: file.ID}
	if err = steps.imports.CreateImport(ctx, command); err != nil {
		return activities.ImportInput{}, err
	}

	return activities.ImportInput{Command: command, ActivityFile: file}, nil
}
