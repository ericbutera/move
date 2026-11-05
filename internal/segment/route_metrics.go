package segment

import "github.com/ericbutera/move/internal/recording"

// Route metrics use endpoint heights and complete normalized route distance.
// Missing endpoint heights leave both measurements unavailable.
func routeMetrics(points []Point, distance float64) (*float64, *float64) {
	if len(points) < 2 {
		return nil, nil
	}

	first, last := recording.Number(points[0].Elevation), recording.Number(points[len(points)-1].Elevation)
	if first == nil || last == nil {
		return nil, nil
	}

	change := recording.Number(new(*last - *first))
	if change == nil {
		return nil, nil
	}

	return change, recording.AverageGradePercent(*change, distance)
}
