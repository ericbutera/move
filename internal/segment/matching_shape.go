package segment

import "math"

func matchingEnd(definition Definition, route matchingRoute, start int, ends []int) (int, bool) {
	best, score := -1, math.Inf(1)

	for _, end := range ends {
		if end <= start {
			continue
		}

		if route.breaks[end] != route.breaks[start] {
			if route.breaks[end] > route.breaks[start] {
				break
			}

			continue
		}

		distance := route.distance[end] - route.distance[start]
		if distance > definition.DistanceMeters*1.2 {
			break
		}

		if distance < definition.DistanceMeters*0.8 || !forwardTime(route.points[start:end+1]) {
			continue
		}

		errorMeters, acceptable := shapeScore(definition, route, start, end)
		if acceptable && errorMeters < score {
			best, score = end, errorMeters
		}
	}

	return best, best >= 0
}

// Compare complete curves by distance progress, independent of speed, pauses and
// sample frequency. Checking interior positions rejects shortcuts and reversed traces.
func shapeScore(definition Definition, route matchingRoute, first, last int) (float64, bool) {
	segmentDistance := pointDistances(definition.Points)
	activityDistance := route.distance[first : last+1]

	activityPoints := make([]Point, last-first+1)
	for index := range activityPoints {
		activityPoints[index] = route.points[first+index].Point
	}

	count := max(12, min(512, int(math.Ceil(definition.DistanceMeters/20))+1))
	total, maximum := 0.0, 0.0

	for index := range count {
		fraction := float64(index) / float64(count-1)
		expected := pointAt(definition.Points, segmentDistance, fraction)
		actual := pointAt(activityPoints, activityDistance, fraction)
		errorMeters := pointDistance(expected, actual)
		total += errorMeters
		maximum = math.Max(maximum, errorMeters)
	}

	average := total / float64(count)

	return average + maximum*0.25, average <= math.Min(25, definition.DistanceMeters*0.08) &&
		maximum <= math.Min(50, definition.DistanceMeters*0.15)
}

func pointDistances(points []Point) []float64 {
	result := make([]float64, len(points))
	for index := 1; index < len(points); index++ {
		result[index] = result[index-1] + pointDistance(points[index-1], points[index])
	}

	return result
}

func pointAt(points []Point, distances []float64, fraction float64) Point {
	target := distances[0] + (distances[len(distances)-1]-distances[0])*fraction
	for index := 1; index < len(points); index++ {
		if distances[index] < target || distances[index] == distances[index-1] {
			continue
		}

		share := (target - distances[index-1]) / (distances[index] - distances[index-1])
		previous, current := points[index-1], points[index]

		return Point{
			Latitude:  previous.Latitude + (current.Latitude-previous.Latitude)*share,
			Longitude: previous.Longitude + (current.Longitude-previous.Longitude)*share,
		}
	}

	return points[len(points)-1]
}

func forwardTime(points []Observation) bool {
	for index := 1; index < len(points); index++ {
		previous, current := points[index-1].Time, points[index].Time
		if previous != nil && current != nil && current.Before(*previous) {
			return false
		}
	}

	first, last := points[0].Time, points[len(points)-1].Time

	return first == nil || last == nil || last.After(*first)
}

func matchedEffort(route matchingRoute, first, last int) Effort {
	result := Effort{
		FirstSample: route.points[first].Sample, LastSample: route.points[last].Sample,
		DistanceMeters: route.distance[last] - route.distance[first],
	}

	start, end := route.points[first], route.points[last]
	if start.Progress != nil && end.Progress != nil {
		distance := *end.Progress - *start.Progress
		if distance >= result.DistanceMeters*0.8 && distance <= result.DistanceMeters*1.2 {
			result.DistanceMeters = distance
		}
	}

	timed := true
	for _, point := range route.points[first : last+1] {
		timed = timed && point.Time != nil
	}

	if timed {
		result.DurationSeconds = new(end.Time.Sub(*start.Time).Seconds())
	}

	return result
}
