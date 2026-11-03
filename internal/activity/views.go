package activity

// ChartPoint is a bounded display observation; distances are local to ProgressPart.
// Source sample indexes retain correspondence with full-resolution effort windows.
type ChartPoint struct {
	SampleNo       int      `json:"sample_no"`
	ProgressPart   int      `json:"progress_part"`
	Estimated      bool     `json:"estimated"`
	ElapsedSeconds float64  `json:"elapsed_seconds"`
	DistanceM      *float64 `json:"distance_m"`
	ElevationM     *float64 `json:"elevation_m"`
	SpeedMPS       *float64 `json:"speed_mps"`
	HeartRateBPM   *float64 `json:"heart_rate_bpm"`
	CadenceRPM     *float64 `json:"cadence_rpm"`
	PowerW         *float64 `json:"power_w"`
	Break          bool     `json:"break"`
}
