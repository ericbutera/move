package activity

import "context"

// Provider identifies the account export, independently of an activity's native file format.
type Provider string

const (
	ProviderGarmin Provider = "garmin"
	ProviderStrava Provider = "strava"
)

// ObjectReference names immutable metadata, extraction manifests or import reports.
// These objects contain references and scalar metadata, never normalized samples.
type ObjectReference struct {
	URI    string `json:"uri"`
	SHA256 string `json:"sha256"`
}

// SourceMetadata contains only fields whose relationship to an original was established by the export.
// Observed totals remain available for comparison without replacing native totals.
type SourceMetadata struct {
	Provider       Provider `json:"provider"`
	ActivityID     string   `json:"activity_id"`
	ArchiveSHA256  string   `json:"archive_sha256"`
	EntryPath      string   `json:"entry_path"`
	OriginalSHA256 string   `json:"original_sha256"`
	Title          string   `json:"title,omitempty"`
	SportType      string   `json:"sport_type,omitempty"`
	Trainer        *bool    `json:"trainer,omitempty"`
	LocationName   string   `json:"location_name,omitempty"`
	MovingSeconds  *float64 `json:"moving_seconds,omitempty"`
	DistanceMeters *float64 `json:"distance_meters,omitempty"`
	ElapsedSeconds *float64 `json:"elapsed_seconds,omitempty"`
	AscentMeters   *float64 `json:"ascent_meters,omitempty"`
}

// ArchiveManifest references completed extraction output outside Temporal history.
type ArchiveManifest struct {
	Version  int
	URI      string
	SHA256   string
	Total    int
	Skipped  int
	Provider Provider
}

// ArchiveEntry is one retained original or a source-specific extraction failure.
type ArchiveEntry struct {
	Index    int     `json:"index"`
	Filename string  `json:"filename"`
	Source   *Source `json:"source,omitempty"`
	Error    string  `json:"error,omitempty"`
}

// ArchiveBatch bounds workflow payloads; observations never enter this structure.
type ArchiveBatch struct {
	Entries []ArchiveEntry
	Next    int
	Done    bool
}

// ArchiveCursor carries only the bounded continuation state for an account export.
type ArchiveCursor struct {
	Manifest ArchiveManifest
	Offset   int
	Result   ArchiveResult
	// Reports is read from old workflow histories, migrated once, and omitted from new continuations.
	Reports     []ObjectReference `json:"reports,omitempty"`
	ReportIndex *ObjectReference  `json:"report_index,omitempty"`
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

// ArchiveReportBatch publishes one completed page of file outcomes, not another activity store.
type ArchiveReportBatch struct {
	// Version zero preserves the old page-only result; version one returns an external report index.
	Version  int              `json:"version,omitempty"`
	Previous *ObjectReference `json:"previous,omitempty"`
	Source   Import
	Items    []ArchiveItemResult
}

// ArchiveExtraction is the provider-specific worker registration signature.
type ArchiveExtraction func(context.Context, Import) (ArchiveManifest, error)
