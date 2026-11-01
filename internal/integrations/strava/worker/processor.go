package worker

import (
	"context"
	"fmt"
	"io"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
)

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
	imports ActivityImports
	files   ActivityFiles
	reader  Client
}

func NewProcessor(
	imports ActivityImports, files ActivityFiles, reader Client,
) *Processor {
	return &Processor{imports: imports, files: files, reader: reader}
}

// PrepareActivityFile reads accepted original bytes without repeating connection or checksum checks.
func (steps *Processor) PrepareActivityFile(
	ctx context.Context, input workflows.ImportInput,
) (activities.ImportInput, error) {
	fileInfo := input.ActivityFile

	content, err := steps.reader.Open(ctx, input.UserID, fileInfo)
	if err != nil {
		return activities.ImportInput{}, err
	}

	filename := fmt.Sprintf("%d.json", input.ActivityID)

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

	command := activities.Command{ID: input.ImportID, UserID: input.UserID, ActivityFileID: file.ID}
	if err = steps.imports.CreateImport(ctx, command); err != nil {
		return activities.ImportInput{}, err
	}

	return activities.ImportInput{Command: command, ActivityFile: file}, nil
}
