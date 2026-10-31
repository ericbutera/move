// Package archive streams bounded activity batches independently of providers and HTTP transport.
package archive

import "errors"

const (
	MaxUploadSize     int64  = 2 << 30
	ActivityBatchSize        = 128
	MaxArchiveEntries        = 100000
	MaxExpandedSize   uint64 = 8 << 30
)

var ErrArchive = errors.New("unsupported, ambiguous or oversized activity archive")

type Entry struct {
	Outer    int    `json:"outer"`
	Inner    int    `json:"inner"`
	Name     string `json:"name"`
	Error    string `json:"error,omitempty"`
	Identity string `json:"identity,omitempty"`
}

// Activities summarizes the activity entries saved during a scan.
type Activities struct {
	Kind  string
	Total int
}

// Checkpoint identifies the next member (or Strava CSV row) after a committed batch.
type Checkpoint struct {
	Outer    int
	Inner    int
	Total    int
	Expanded uint64
}

type Batch struct {
	Kind    string
	Start   int
	Entries []Entry
	Next    Checkpoint
}

type Request struct {
	Path   string
	Resume Checkpoint
}
