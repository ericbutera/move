package activity

import (
	"context"
	"time"
)

// Provider identifies the account export, independently of an activity's native file format.
type Provider string

const (
	ProviderGarmin Provider = "garmin"
	ProviderStrava Provider = "strava"
)

func (provider Provider) Valid() bool {
	return provider == ProviderGarmin || provider == ProviderStrava
}

// ObjectReference names retained source metadata or permanent import reports.
// These objects contain references and scalar metadata, never normalized samples.
type ObjectReference struct {
	URI    string `json:"uri"`
	SHA256 string `json:"sha256"`
}

// SourceMetadata contains only fields whose relationship to an original was established by the export.
// Observed totals remain available for comparison without replacing native totals.
type SourceMetadata struct {
	Provider       Provider   `json:"provider"`
	ActivityID     string     `json:"activity_id"`
	ArchiveSHA256  string     `json:"archive_sha256"`
	EntryPath      string     `json:"entry_path"`
	OriginalSHA256 string     `json:"original_sha256"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	Title          string     `json:"title,omitempty"`
	SportType      string     `json:"sport_type,omitempty"`
	Trainer        *bool      `json:"trainer,omitempty"`
	LocationName   string     `json:"location_name,omitempty"`
	MovingSeconds  *float64   `json:"moving_seconds,omitempty"`
	DistanceMeters *float64   `json:"distance_meters,omitempty"`
	ElapsedSeconds *float64   `json:"elapsed_seconds,omitempty"`
	AscentMeters   *float64   `json:"ascent_meters,omitempty"`
}

// ArchiveWorkspace identifies one DAG's temporary, published extraction directory.
// It contains no host path and is scoped to the owner/archive by the storage boundary.
type ArchiveWorkspace struct {
	ID string `json:"id"`
}

// PrepareArchiveRequest creates one workspace from an original that remains retained forever.
type PrepareArchiveRequest struct {
	Source    Import           `json:"source"`
	Workspace ArchiveWorkspace `json:"workspace"`
	Provider  Provider         `json:"provider"`
}

// ArchivePosition identifies the next logical record in the immutable extraction, never a byte offset.
// Part selects a sorted Garmin nested ZIP; Index selects a ZIP entry or Strava CSV row.
// Members counts entries in completed nested parts for global identity and archive limits.
type ArchivePosition struct {
	Part    int `json:"part"`
	Index   int `json:"index"`
	Members int `json:"members"`
}

// ArchiveEntry is one retained original or a source-specific extraction failure.
type ArchiveEntry struct {
	Index    int     `json:"index"`
	Filename string  `json:"filename"`
	Source   *Source `json:"source,omitempty"`
	Error    string  `json:"error,omitempty"`
}

// ArchiveBatch contains only the current bounded batch of source descriptors.
type ArchiveBatch struct {
	Entries []ArchiveEntry  `json:"entries"`
	Next    ArchivePosition `json:"next"`
	Skipped int             `json:"skipped"`
	Done    bool            `json:"done"`
}

// ArchiveCursor is the settled continuation state, stored only in Temporal history.
type ArchiveCursor struct {
	Position ArchivePosition `json:"position"`
	Result   ArchiveResult   `json:"result"`
}

// ArchiveItemResult records a per-file outcome in an object, independently of workflow history.
type ArchiveItemResult struct {
	Index       int     `json:"index"`
	Filename    string  `json:"filename"`
	Source      *Source `json:"source,omitempty"`
	RecordingID string  `json:"recording_id,omitempty"`
	Error       string  `json:"error,omitempty"`
}

// ArchiveError is a compact preview of failures; complete per-file outcomes stay in the retained report.
type ArchiveError struct {
	Filename string `json:"filename"`
	Message  string `json:"message"`
}

// ArchiveResult is the small completed result; processed includes idempotently reused activities.
type ArchiveResult struct {
	Provider  Provider         `json:"provider"`
	Total     int              `json:"total"`
	Processed int              `json:"processed"`
	Failed    int              `json:"failed"`
	Skipped   int              `json:"skipped"`
	Errors    []ArchiveError   `json:"errors,omitempty"`
	Report    *ObjectReference `json:"report,omitempty"`
}

// ArchiveReportBatch publishes permanent per-file outcomes. Previous links completed batches.
type ArchiveReportBatch struct {
	Previous *ObjectReference    `json:"previous,omitempty"`
	Source   Import              `json:"source"`
	Items    []ArchiveItemResult `json:"items"`
}

// ArchiveReader is the provider-specific bounded batch Activity signature.
type ArchiveReader func(context.Context, Import, ArchiveWorkspace, ArchivePosition) (ArchiveBatch, error)
