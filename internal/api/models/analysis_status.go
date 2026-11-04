package models

// AnalysisStatus describes saved results independently for each detail output.
type AnalysisStatus struct {
	Signals        string `json:"signals"          enum:"pending,ready,empty,unavailable,failed"`
	Segments       string `json:"segments"         enum:"pending,ready,empty,unavailable,failed"`
	EffortViews    string `json:"effort_views"     enum:"pending,ready,empty,unavailable,failed"`
	Laps           string `json:"laps"             enum:"pending,ready,empty,unavailable,failed"`
	Climbs         string `json:"climbs"           enum:"pending,ready,empty,unavailable,failed"`
	HeartRateZones string `json:"heart_rate_zones" enum:"pending,ready,empty,unavailable,failed"`
}

// SavedAnalysisStatus distinguishes completed empty output from unfinished work.
// A saved completion wins over a diagnostic from an earlier failed attempt.
func SavedAnalysisStatus(complete, populated bool, failure *string) string {
	if complete {
		if populated {
			return "ready"
		}

		return "empty"
	}

	if failure != nil && *failure != "" {
		return "failed"
	}

	return "pending"
}
