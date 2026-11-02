package models

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/internal/uploads"
)

// ArchiveUploadRequest uses Huma's resolver context to preserve a streaming body.
// Declaring RawBody []byte here would buffer the entire account export before the handler.
type ArchiveUploadRequest struct {
	Filename string            `query:"filename" minLength:"1"        maxLength:"255"`
	Provider activity.Provider `query:"provider" enum:"garmin,strava" required:"true"`
	reader   io.Reader
}

func (input *ArchiveUploadRequest) Resolve(ctx huma.Context) []error {
	deadline := time.Now().Add(30 * time.Minute)
	if err := ctx.SetReadDeadline(deadline); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return []error{err}
	}

	input.reader = ctx.BodyReader()
	if writer, ok := ctx.BodyWriter().(http.ResponseWriter); ok {
		controller := http.NewResponseController(writer)
		if err := controller.SetWriteDeadline(deadline); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return []error{err}
		}

		input.reader = http.MaxBytesReader(writer, io.NopCloser(input.reader), bucket.MaxArchiveBytes)
	}

	return nil
}

func (input *ArchiveUploadRequest) Reader() io.Reader { return input.reader }

type ArchiveRequest struct {
	ID string `path:"id" minLength:"1" maxLength:"100"`
}

type ArchiveResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         uploads.ArchiveStatus
}
