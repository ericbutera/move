package segment

// EffortPercentile inverts the standard relative competition rank so faster is higher.
// Equal durations share a percentile; a sole timed effort is the fastest available.
func EffortPercentile(rank, count int) *float64 {
	if count < 1 || rank < 1 || rank > count {
		return nil
	}

	if count == 1 {
		return new(100.0)
	}

	return new(100 * float64(count-rank) / float64(count-1))
}
