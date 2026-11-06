package heatmap

import "image/color"

// Thirty-two edge coverage levels and five frequency bands fit in one PNG palette.
// Colored pixels always have complete outer coverage because the casing is one pixel wider.
func coveragePalette(emphasis int) color.Palette {
	palette := make(color.Palette, 1, 1+6*coverageSteps)
	palette[0] = color.NRGBA{}

	for coverage := uint8(1); coverage <= coverageSteps; coverage++ {
		palette = append(palette, coverageColor(0, coverage, 0))
	}

	for _, count := range [...]uint16{1, 2, 5, 10, 25} {
		for coverage := uint8(1); coverage <= coverageSteps; coverage++ {
			palette = append(palette, coverageColor(coverage, coverageSteps, alpha(count, emphasis)))
		}
	}

	return palette
}

// Partition a pixel into colored ink, uncovered casing and background.
// Frequency controls the ink's opacity, never the amount of white underneath it.
func coverageColor(ink, outline, alpha uint8) color.NRGBA {
	colored := int(ink) * int(alpha)
	casing := max(0, int(outline)-int(ink)) * 220

	opacity := colored + casing
	if opacity == 0 {
		return color.NRGBA{}
	}

	return color.NRGBA{
		R: uint8(255 * casing / opacity),
		G: uint8((96*colored + 255*casing) / opacity),
		B: uint8((223*colored + 255*casing) / opacity),
		A: uint8((opacity + coverageSteps/2) / coverageSteps),
	}
}
