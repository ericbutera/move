package recording

// GPSBreak exposes the shared policy boundary to external unit tests.
func GPSBreak(meters float64, seconds *float64) string { return gpsBreak(meters, seconds) }
