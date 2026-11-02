package models

import (
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/uploads"
)

// StreamDeadline lets a slow, continuously progressing transfer exceed the normal
// API response timeout. tusd applies its own per-read idle timeout to PATCH bodies.
func StreamDeadline(writer http.ResponseWriter) error {
	err := http.NewResponseController(writer).SetWriteDeadline(time.Now().Add(30 * time.Minute))
	if errors.Is(err, http.ErrNotSupported) {
		return nil
	}

	return err
}

type ArchiveRequest struct {
	ID string `path:"id" minLength:"1" maxLength:"100"`
}

type ArchiveResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         uploads.ArchiveStatus
}

// ArchiveCompleteRequest contains no file body. Completion streams an already
// uploaded file into its retained object, which can outlast the normal API timeout.
type ArchiveCompleteRequest struct {
	ID string `path:"id" minLength:"73" maxLength:"73"`
}

func (*ArchiveCompleteRequest) Resolve(ctx huma.Context) []error {
	if writer, ok := ctx.BodyWriter().(http.ResponseWriter); ok {
		if err := StreamDeadline(writer); err != nil {
			return []error{err}
		}
	}

	return nil
}
