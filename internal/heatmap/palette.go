package heatmap

import "image/color"

// Thirty-two edge coverage levels and five frequency bands fit in one PNG palette.
// Colored pixels always have complete outer coverage because the casing is one pixel wider.
func coveragePalette(emphasis int, palette Palette) color.Palette {
	output := make(color.Palette, 1, 1+6*coverageSteps)
	output[0] = color.NRGBA{}
	outline := color.NRGBA{R: 255, G: 255, B: 255, A: 220}

	if palette == PaletteRedHeat {
		outline = color.NRGBA{R: 59, G: 11, B: 19, A: 220}
	}

	for coverage := uint8(1); coverage <= coverageSteps; coverage++ {
		edge := outline
		edge.A = uint8((int(coverage)*int(outline.A) + coverageSteps/2) / coverageSteps)
		output = append(output, edge)
	}

	for _, count := range [...]uint16{1, 2, 5, 10, 25} {
		intensity := alpha(count, emphasis)
		stroke := color.NRGBA{G: 96, B: 223, A: intensity}

		if palette == PaletteRedHeat {
			stroke = redHeatColor(intensity)
		}

		for coverage := uint8(1); coverage <= coverageSteps; coverage++ {
			output = append(output, coverageColor(coverage, stroke, outline))
		}
	}

	return output
}

// Partition a pixel into colored ink, uncovered casing and background.
func coverageColor(coverage uint8, stroke, outline color.NRGBA) color.NRGBA {
	colored := int(coverage) * int(stroke.A)
	casing := (coverageSteps - int(coverage)) * int(outline.A)

	opacity := colored + casing
	if opacity == 0 {
		return color.NRGBA{}
	}

	return color.NRGBA{
		R: uint8((int(stroke.R)*colored + int(outline.R)*casing) / opacity),
		G: uint8((int(stroke.G)*colored + int(outline.G)*casing) / opacity),
		B: uint8((int(stroke.B)*colored + int(outline.B)*casing) / opacity),
		A: uint8((opacity + coverageSteps/2) / coverageSteps),
	}
}
