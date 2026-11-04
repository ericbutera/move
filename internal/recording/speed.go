package recording

// SpeedFromDistance returns metres per second for an explicit positive duration.
// The caller chooses elapsed or timer seconds; zero distance is a real observation.
func SpeedFromDistance(metres, seconds *float64) *float64 {
	metres, seconds = Nonnegative(metres), Nonnegative(seconds)
	if metres == nil || seconds == nil || *seconds == 0 {
		return nil
	}

	return Nonnegative(new(*metres / *seconds))
}
