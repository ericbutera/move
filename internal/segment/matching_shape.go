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
		if distance > definition.DistanceMeters*1.5 {
			break
		}

		if distance < definition.DistanceMeters*0.65 || !forwardTime(route.points[start:end+1]) {
			continue
		}

		quality := shapeQuality(definition, route, start, end)

		endpointError := pointDistance(route.points[start].Point, definition.Points[0]) +
			pointDistance(route.points[end].Point, definition.Points[len(definition.Points)-1])
		// Prefer an already well-supported complete traversal over a wider
		// historical window that includes an endpoint loop or a prelude.
		if quality == 1 {
			endpointError += 2*maximumShapeError(definition.DistanceMeters) + 1
		}

		if quality > 0 && endpointError < score {
			best, score = end, endpointError
		}
	}

	return best, score
}

// Align complete curves in source order without assuming equal distance progress.
// Uneven GPS noise changes cumulative length even when both traces follow the same path.
func shapeQuality(definition Definition, route matchingRoute, first, last int) int {
	count := max(12, min(512, int(math.Ceil(definition.DistanceMeters/20))+1))
	reference := sampleCurve(definition.Points, pointDistances(definition.Points), count)

	points := make([]Point, last-first+1)
	for index := range points {
		points[index] = route.points[first+index].Point
	}

	candidate := sampleCurve(points, route.distance[first:last+1], count)
	corridor := maximumShapeError(definition.DistanceMeters)
	maximumMean := math.Min(25, definition.DistanceMeters*0.08)

	length := route.distance[last] - route.distance[first]
	if route.gaps[last] == route.gaps[first] && length >= definition.DistanceMeters*0.8 && length <= definition.DistanceMeters*1.2 && orderedShapeError(reference, candidate, corridor) <= maximumMean {
		return 2
	}

	departure := math.Min(150, definition.DistanceMeters*0.25)

	if !coveredCurve(reference, candidate, corridor, definition.DistanceMeters) || !coveredCurve(candidate, reference, corridor, route.distance[last]-route.distance[first]) {
		return 0
	}

	average := orderedShapeError(reference, candidate, departure)

	if average <= maximumMean {
		return 1
	}

	return 0
}

func maximumShapeError(distance float64) float64 {
	return math.Min(50, distance*0.15)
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
// A bounded departure permits local reroutes. Bidirectional coverage separately
// prevents the mean from concealing a missing section or a sustained parallel path.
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
	if reliableProgress(route.points[first:last+1]) && start.Progress != nil && end.Progress != nil {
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
