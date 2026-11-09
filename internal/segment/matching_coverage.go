package segment

import "math"

// At least 80% of each curve must follow the other within the normal corridor.
// No single missing section may consume more than 20% of either curve. Ordered
// alignment still has to consume both complete curves, including departures.
func coveredCurve(points, other []Point, corridor, distance float64) bool {
	outside, run, longest := 0, 0, 0

	for _, point := range points {
		if distanceToCurve(point, other) <= corridor {
			run = 0

			continue
		}

		outside++
		run++
		longest = max(longest, run)
	}

	return float64(outside) <= float64(len(points))*0.2 && float64(longest)*distance/float64(len(points)) <= math.Min(250, distance*0.2)
}

func distanceToCurve(point Point, curve []Point) float64 {
	best := math.Inf(1)
	for index := 1; index < len(curve); index++ {
		best = math.Min(best, distanceToEdge(point, curve[index-1], curve[index]))
	}

	return best
}

// Local tangent projection only locates the closest point; shared spherical
// distance measures the error. Edges are at most one bounded curve-probe step.
func distanceToEdge(point, first, last Point) float64 {
	scale := math.Cos(point.Latitude * math.Pi / 180)
	x, y := (last.Longitude-first.Longitude)*scale, last.Latitude-first.Latitude

	length := x*x + y*y
	if length == 0 {
		return pointDistance(point, first)
	}

	fraction := math.Max(0, math.Min(1, ((point.Longitude-first.Longitude)*scale*x+(point.Latitude-first.Latitude)*y)/length))
	nearest := Point{Latitude: first.Latitude + fraction*(last.Latitude-first.Latitude), Longitude: first.Longitude + fraction*(last.Longitude-first.Longitude)}

	return pointDistance(point, nearest)
}

func reliableProgress(points []Observation) bool {
	for _, point := range points[1:] {
		if point.Estimated || point.ProgressPart != points[0].ProgressPart {
			return false
		}
	}

	return true
}
