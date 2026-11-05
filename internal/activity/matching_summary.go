package activity

// MatchingSummary describes completion of generated match and playback facts.
type MatchingSummary struct {
	MapPartCount, MapPointCount int
	SegmentCount                int
	EffortCount                 int
	ViewCount                   int
	MatchingComplete            bool
	PlaybackPopulated           bool
}

func (summary MatchingSummary) PlaybackComplete() bool {
	return summary.MatchingComplete && summary.EffortCount == summary.ViewCount
}
