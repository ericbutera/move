package activity

// Climb names one valley-to-summit window in full saved observations.
// Distances are local to ProgressPart. Heights are recorded, not corrected.
type Climb struct {
	Sequence                            int
	FirstSample, LastSample             int
	ProgressPart                        int
	StartDistanceM, EndDistanceM        float64
	DistanceM, DurationSeconds          float64
	AscentM, GainM, AverageGradePercent float64
}

// SupportsClimbs is the initial physical land-travel population.
func (sport Sport) SupportsClimbs() bool {
	return sport.SupportsCyclingRoute() || sport == SportRun || sport == SportWalk || sport == SportHike
}
