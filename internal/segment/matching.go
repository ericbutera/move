package segment

import (
	"math"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

// Observation is an accepted normalized route point, retaining its native sample index.
// Part must change at every saved GPS or progress discontinuity.
type Observation struct {
	Point

	Sample         int
	Part           int
	ProgressPart   int
	PreviousSample *int
	Estimated      bool
	Time           *time.Time
	Progress       *float64
}

// Effort references one ordered traversal. It never copies activity samples or invents timing.
type Effort struct {
	MaxHeartRateBPM     *float64
	StartedAt           *time.Time
	FirstSample         int
	LastSample          int
	DistanceMeters      float64
	DurationSeconds     *float64
	AscentM             *float64
	AverageGradePercent *float64
}

type matchingRoute struct {
	points   []Observation
	distance []float64
	breaks   []int
}

// Match finds distinct traversals of one fixed route. Call independently for each
// definition so nested and overlapping segments do not suppress one another.
func Match(definition Definition, observations []Observation) []Effort {
	result := []Effort{}
	if len(definition.Points) < 2 || len(observations) < 2 || definition.DistanceMeters <= 0 {
		return result
	}

	route := prepareMatchingRoute(observations)
	radius := math.Min(40, math.Max(5, definition.DistanceMeters*0.08))
	starts := endpointVisits(route.points, definition.Points[0], radius, true)
	ends := endpointVisits(route.points, definition.Points[len(definition.Points)-1], radius, false)

	// Among valid overlapping windows, closest endpoints preserve the actual timing anchors.
	first, last, score := -1, -1, math.Inf(1)
	for _, start := range starts {
		if last >= 0 && start >= last {
			result = append(result, matchedEffort(route, first, last))
			first, last, score = -1, -1, math.Inf(1)
		}

		end, endpointError := matchingEnd(definition, route, start, ends)
		if end >= 0 && endpointError < score {
			first, last, score = start, end, endpointError
		}
	}

	if first >= 0 {
		result = append(result, matchedEffort(route, first, last))
	}

	return result
}

func prepareMatchingRoute(points []Observation) matchingRoute {
	result := matchingRoute{points: points, distance: make([]float64, len(points)), breaks: make([]int, len(points))}
	for index := 1; index < len(points); index++ {
		result.distance[index] = result.distance[index-1]

		result.breaks[index] = result.breaks[index-1]
		if connected(points[index-1], points[index]) {
			result.distance[index] += pointDistance(points[index-1].Point, points[index].Point)
		} else {
			result.breaks[index]++
		}
	}

	return result
}

func pointDistance(first, second Point) float64 {
	return recording.Distance(
		activity.Sample{Latitude: &first.Latitude, Longitude: &first.Longitude},
		activity.Sample{Latitude: &second.Latitude, Longitude: &second.Longitude})
}

// Closest source samples anchor each visit, rather than the first sample inside
// an arbitrary endpoint circle. Start ties leave a stationary point; end ties enter it.
func endpointVisits(points []Observation, endpoint Point, radius float64, start bool) []int {
	result := []int{}
	best, errorMeters := -1, radius

	for index, point := range points {
		distance := pointDistance(point.Point, endpoint)
		if index > 0 && !connected(points[index-1], point) && best >= 0 {
			result = append(result, best)
			best, errorMeters = -1, radius
		}

		if distance > radius {
			if best >= 0 {
				result = append(result, best)
			}

			best, errorMeters = -1, radius

			continue
		}

		if best < 0 || distance < errorMeters || (start && distance == errorMeters) {
			best, errorMeters = index, distance
		}
	}

	if best >= 0 {
		result = append(result, best)
	}

	return result
}

func connected(previous, current Observation) bool {
	return previous.Part == current.Part && previous.ProgressPart == current.ProgressPart &&
		!current.Estimated && current.PreviousSample != nil &&
		*current.PreviousSample == previous.Sample
}
