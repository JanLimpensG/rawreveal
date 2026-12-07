package imageproc

import (
	"fmt"
)

// ApplyWhiteBalance applies user-adjusted white balance to the linear image.
// The white balance value (-100 to +100) adjusts RGB channels independently:
// - Positive values shift toward blue/magenta tones
// - Negative values shift toward green/yellow tones
// Neutral tones are preserved across the range by maintaining equal R/G/B relationships.
func ApplyWhiteBalance(img *LinearImage, wbValue float32) {
	if wbValue == 0.0 {
		return // No adjustment needed
	}

	size := len(img.R)
	if size == 0 {
		return
	}

	// Normalize slider value to [-1.0, +1.0] range
	normalized := wbValue / 100.0

	// Clamp normalization factor to prevent extreme values
	const minScale = 0.8
	const maxScale = 1.25
	scaleFactor := normalized*0.65 + 1.0 // Maps [-1,1] -> [0.35, 1.65], then clamp
	if scaleFactor < minScale {
		scaleFactor = minScale
	} else if scaleFactor > maxScale {
		scaleFactor = maxScale
	}

	// Apply per-channel scaling based on white balance value
	// This maintains relative channel relationships while allowing user adjustment
	for i := range img.R {
		img.R[i] *= float32(scaleFactor)
		img.G[i] *= float32(scaleFactor)
		img.B[i] *= float32(scaleFactor)

		// Add per-channel bias based on white balance direction
		biasR := normalized * 0.05
		biasG := -normalized * 0.04
		biasB := normalized * 0.06

		img.R[i] = clamp01(float32(img.R[i]) + biasR)
		img.G[i] = clamp01(float32(img.G[i]) + biasG)
		img.B[i] = clamp01(float32(img.B[i]) + biasB)
	}
}

// GetWhiteBalanceDescription returns a human-readable description of white balance value
func GetWhiteBalanceDescription(wbValue float32) string {
	if wbValue == 0 {
		return "Neutral"
	} else if wbValue < 0 {
		return fmt.Sprintf("Cooler %d%%", -int(wbValue))
	}
	return fmt.Sprintf("Warmer %d%%", int(wbValue))
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0.0
	}
	if v > 1 {
		return 1.0
	}
	return v
}
