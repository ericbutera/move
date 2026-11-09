package fixtures

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// EffortReferences preserves owner-supplied positive examples independently of current matching decisions.
type EffortReferences struct {
	Source       string                   `json:"source"`
	CapturedOn   string                   `json:"captured_on"`
	Athlete      ReferenceAthlete         `json:"athlete"`
	TimingPolicy string                   `json:"timing_policy"`
	Segments     []SegmentEffortReference `json:"segments"`
}

// ReferenceAthlete identifies the athlete shared by every supplied leaderboard row.
type ReferenceAthlete struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SegmentEffortReference keeps one course identity across all historical efforts.
type SegmentEffortReference struct {
	Key               string            `json:"key"`
	Title             string            `json:"title"`
	Critical          bool              `json:"critical"`
	MatchRequired     bool              `json:"match_required"`
	DefinitionFixture string            `json:"definition_fixture,omitempty"`
	Efforts           []EffortReference `json:"efforts"`
}

// EffortReference retains reported values; a row is an effort, not a unique activity.
type EffortReference struct {
	Rank           int              `json:"rank"`
	ActivityID     string           `json:"activity_id"`
	Date           string           `json:"date"`
	SpeedMPH       float64          `json:"speed_mph"`
	HeartRateBPM   *int             `json:"heart_rate_bpm"`
	PowerWatts     *int             `json:"power_watts"`
	ElapsedSeconds int              `json:"elapsed_seconds"`
	NativeWindow   *ReferenceWindow `json:"native_window,omitempty"`
}

// ReferenceWindow links independently reviewed bounds to an existing checksum-pinned native source.
type ReferenceWindow struct {
	File        string `json:"file"`
	FirstSample int    `json:"first_sample"`
	LastSample  int    `json:"last_sample"`
}

// SegmentEffortReferences loads the external acceptance corpus, without deriving matcher expectations.
func SegmentEffortReferences(t *testing.T) EffortReferences {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(directory(t), "segment-effort-references.json"))
	require.NoError(t, err)

	var references EffortReferences
	require.NoError(t, json.Unmarshal(data, &references))

	return references
}
