package imageproc

import (
	"fmt"
)

func ApplyExposure(img *LinearImage, exposure float32) {
	// Normalize slider value to linear multiplier space
	// Slider range [-100, 100], neutral at 0
	// Map: -100 -> ~0.5x, 0 -> 1.0x, +100 -> ~2.0x
	multiplier := float32(1.0) + exposure/100.0 // Direct mapping: 0->1.0, -100->0.0 (would clip), +100->2.0

	// Clamp multiplier to avoid pure black/white clipping extremes
	const MinMultiplier = 0.3
	const MaxMultiplier = 3.0
	if multiplier < MinMultiplier {
		multiplier = MinMultiplier
	} else if multiplier > MaxMultiplier {
		multiplier = MaxMultiplier
	}

	size := img.Width * img.Height
	for i := 0; i < size; i++ {
		img.R[i] *= multiplier
		img.G[i] *= multiplier
		img.B[i] *= multiplier
	}
}

// CalculateExposureHistogram calculates the histogram for an image with given exposure
func CalculateExposureHistogram(img *LinearImage, exposure float32) []uint32 {
	if exposure == 0 {
		return calculateBaseHistogram(img)
	}

	hist := make([]uint32, 256)
	sampleStep := 4

	for y := 0; y < img.Height; y += sampleStep {
		for x := 0; x < img.Width; x += sampleStep {
			idx := (y*img.Width + x)
			if idx < len(img.R) {
				r := int(img.R[idx])
				g := int(img.G[idx])
				b := int(img.B[idx])

				hist[r]++
				hist[g]++
				hist[b]++
			}
		}
	}

	return hist
}

// calculateBaseHistogram calculates histogram without exposure adjustment
func calculateBaseHistogram(img *LinearImage) []uint32 {
	hist := make([]uint32, 256)
	sampleStep := 4

	for y := 0; y < img.Height; y += sampleStep {
		for x := 0; x < img.Width; x += sampleStep {
			idx := (y*img.Width + x)
			if idx < len(img.R) {
				r := int(img.R[idx])
				g := int(img.G[idx])
				b := int(img.B[idx])

				hist[r]++
				hist[g]++
				hist[b]++
			}
		}
	}

	return hist
}

// GetExposureDescription returns a human-readable description of exposure value
func GetExposureDescription(exposure float32) string {
	if exposure == 0 {
		return "Neutral"
	} else if exposure < 0 {
		return "Darken " + fmt.Sprintf("%d%%", -int(exposure))
	}
	return "Brighten " + fmt.Sprintf("%d%%", int(exposure))
}
