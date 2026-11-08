package heatmap_test

import (
	"math"
	"testing"

	"github.com/ericbutera/move/internal/heatmap"
)

// Authored routes make sparse, overlapping and densely sampled workloads reproducible.
// This measures tile rendering and PNG encoding, excluding database and network time.
func BenchmarkRaster(b *testing.B) {
	for _, workload := range []struct {
		name       string
		activities int
		points     int
	}{
		{"Sparse3", 3, 80},
		{"Dense1000", 1000, 80},
		{"Detailed3", 3, 5000},
	} {
		b.Run(workload.name, func(b *testing.B) {
			routes := benchmarkRoutes(workload.activities, workload.points)

			b.ReportAllocs()
			b.ResetTimer()

			for b.Loop() {
				raster := heatmap.NewRaster(14)
				for _, route := range routes {
					raster.Add(route, [4]float64{0, 0, 512, 512})
				}

				data, err := raster.PNG(100, heatmap.PaletteBlue)
				if err != nil {
					b.Fatal(err)
				}

				b.ReportMetric(float64(len(data)), "tile-bytes")
			}
		})
	}
}

func benchmarkRoutes(activities, points int) [][][][]float64 {
	routes := make([][][][]float64, activities)
	for activity := range activities {
		line := make([][]float64, points)
		for point := range points {
			t := float64(point) / float64(points-1)
			x := 8 + t*496
			y := 256 + 180*math.Sin(t*math.Pi*2+float64(activity%71)*0.03) + float64(activity%13)*0.1
			line[point] = []float64{x, y}
		}

		routes[activity] = [][][]float64{line}
	}

	return routes
}
