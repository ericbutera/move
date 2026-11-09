package segments

import "github.com/ericbutera/move/internal/segment"

func CandidateEnvelope(points []segment.Point) [4]float64 {
	bounds := boundsFor(points)

	return [4]float64{bounds.west, bounds.south, bounds.east, bounds.north}
}
