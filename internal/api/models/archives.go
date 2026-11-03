package models

import (
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/activity"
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
	Body         ArchiveStatus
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

// ArchiveSummary is public progress without worker-owned original/report references.
type ArchiveSummary struct {
	Total     int                     `json:"total"`
	Processed int                     `json:"processed"`
	Failed    int                     `json:"failed"`
	Skipped   int                     `json:"skipped"`
	Errors    []activity.ArchiveError `json:"errors"    nullable:"false"`
}

type ArchiveStatus struct {
	ID       string            `json:"id"`
	Provider activity.Provider `json:"provider"          enum:"garmin,strava"`
	Filename string            `json:"filename"`
	Status   string            `json:"status"            enum:"running,completed,partial,failed,cancelled,retained"`
	Summary  *ArchiveSummary   `json:"summary,omitempty"`
	Message  string            `json:"message,omitempty"`
}
