package segment

import "math"

func matchingEnd(definition Definition, route matchingRoute, start int, ends []int) (int, float64) {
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

		acceptable := matchesShape(definition, route, start, end)

		endpointError := pointDistance(route.points[start].Point, definition.Points[0]) +
			pointDistance(route.points[end].Point, definition.Points[len(definition.Points)-1])
		if acceptable && endpointError < score {
			best, score = end, endpointError
		}
	}

	return best, score
}

// Align complete curves in source order without assuming equal distance progress.
// Uneven GPS noise changes cumulative length even when both traces follow the same path.
func matchesShape(definition Definition, route matchingRoute, first, last int) bool {
	count := max(12, min(512, int(math.Ceil(definition.DistanceMeters/20))+1))
	reference := sampleCurve(definition.Points, pointDistances(definition.Points), count)

	points := make([]Point, last-first+1)
	for index := range points {
		points[index] = route.points[first+index].Point
	}

	candidate := sampleCurve(points, route.distance[first:last+1], count)
	maximum := math.Min(50, definition.DistanceMeters*0.15)
	average := orderedShapeError(reference, candidate, maximum)

	return average <= math.Min(25, definition.DistanceMeters*0.08)
}

func sampleCurve(points []Point, distances []float64, count int) []Point {
	result := make([]Point, count)
	for index := range result {
		result[index] = pointAt(points, distances, float64(index)/float64(count-1))
	}

	return result
}

// Each monotone step advances one or both curves. A diagonal contributes twice,
// so every complete alignment has the same total weight: len(reference)+len(candidate).
// The maximum error is enforced at every pair; averaging cannot hide a remote detour.
func orderedShapeError(reference, candidate []Point, maximum float64) float64 {
	previous := make([]float64, len(candidate)+1)
	for index := 1; index < len(previous); index++ {
		previous[index] = math.Inf(1)
	}

	current := make([]float64, len(previous))
	for _, point := range reference {
		current[0] = math.Inf(1)

		for index, other := range candidate {
			distance := pointDistance(point, other)
			current[index+1] = math.Inf(1)

			if distance <= maximum {
				current[index+1] = math.Min(previous[index]+2*distance,
					math.Min(previous[index+1], current[index])+distance)
			}
		}

		previous, current = current, previous
	}

	return previous[len(candidate)] / float64(len(reference)+len(candidate))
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
		StartedAt:      route.points[first].Time,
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
