package heatmap

import "math"

type pixelPoint struct {
	x float64
	y float64
}

type pixelSegment struct {
	start                pixelPoint
	dx                   float64
	dy                   float64
	inverseLengthSquared float64
}

// Scan a narrow strip along the major axis, rather than a diagonal's whole bounding box.
// Distance to the unrounded segment supplies a one-pixel coverage ramp at both edges.
func (raster *Raster) trace(start, end pixelPoint) {
	swap := math.Abs(end.y-start.y) > math.Abs(end.x-start.x)
	if swap {
		start = pixelPoint{x: start.y, y: start.x}
		end = pixelPoint{x: end.y, y: end.x}
	}

	if start.x > end.x {
		start, end = end, start
	}

	segment := pixelSegment{start: start, dx: end.x - start.x, dy: end.y - start.y}

	lengthSquared := segment.dx*segment.dx + segment.dy*segment.dy
	if lengthSquared > 0 {
		segment.inverseLengthSquared = 1 / lengthSquared
	}

	slope := 0.0
	if segment.dx > 0 {
		slope = segment.dy / segment.dx
	}

	extent := raster.coverageRadius * (1 + math.Abs(slope))
	first := max(0, int(math.Ceil(start.x-raster.coverageRadius)))
	last := min(TileSize-1, int(math.Floor(end.x+raster.coverageRadius)))

	for x := first; x <= last; x++ {
		y := start.y + min(segment.dx, max(0, float64(x)-start.x))*slope

		bottom := max(0, int(math.Ceil(y-extent)))

		top := min(TileSize-1, int(math.Floor(y+extent)))
		for row := bottom; row <= top; row++ {
			distance := segment.distanceSquared(float64(x), float64(row))
			if distance >= raster.coverageRadius*raster.coverageRadius {
				continue
			}

			index := row*TileSize + x
			if swap {
				index = x*TileSize + row
			}

			raster.cover(index, math.Sqrt(distance))
		}
	}
}

func (segment pixelSegment) distanceSquared(x, y float64) float64 {
	x -= segment.start.x
	y -= segment.start.y
	t := min(1, max(0, (x*segment.dx+y*segment.dy)*segment.inverseLengthSquared))
	x -= t * segment.dx
	y -= t * segment.dy

	return x*x + y*y
}

func (raster *Raster) cover(index int, distance float64) {
	raster.outline[index] = max(raster.outline[index], edgeCoverage(raster.strokeRadius+1, distance))

	coverage := edgeCoverage(raster.strokeRadius, distance)
	if coverage == 0 {
		return
	}

	if raster.activity[index] == 0 {
		raster.touched = append(raster.touched, index)
	}

	raster.activity[index] = max(raster.activity[index], coverage)
}

func edgeCoverage(radius, distance float64) uint8 {
	return uint8(math.Round(min(1, max(0, radius+0.5-distance)) * coverageSteps))
}
