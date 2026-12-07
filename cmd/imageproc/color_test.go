package imageproc

import (
	"fmt"
	"testing"

	"image"
)

func TestApplyGrayWorldWhiteBalance(t *testing.T) {
	tests := []struct {
		name          string
		wbValue       float32
	}{
		{"zero wb value", 0.0},
		{"neutral gray input", 1.0},
		{"extreme values test", 2.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			width := 3
			height := 3
			rImg := make([]float32, width*height)
			gImg := make([]float32, width*height)
			bImg := make([]float32, width*height)

			// Create a test image with uniform mid-gray values
			const gray = float32(128.0)
			for i := 0; i < width*height; i++ {
				rImg[i] = gray
				gImg[i] = gray
				bImg[i] = gray
			}

			img, err := NewLinearImage(rImg, gImg, bImg, image.Rect(0, 0, width, height))
			assert.NoError(t, err)

			// Apply white balance with different values
			result := ApplyGrayWorldWhiteBalance(img, tt.wbValue)
			if result == nil {
				t.Fatal("ApplyGrayWorldWhiteBalance returned nil result")
			}

			// Verify image dimensions are preserved
			assert.InDelta(t, float32(width*height), float32(len(result.R)), 0.1, "Red channel length should match")
			assert.InDelta(t, float32(width*height), float32(len(result.G)), 0.1, "Green channel length should match")
			assert.InDelta(t, float32(width*height), float32(len(result.B)), 0.1, "Blue channel length should match")

			// For zero wbValue, result should be identical to original (identity transform)
			if tt.wbValue == 0.0 {
				for i := 0; i < len(rImg); i++ {
					assert.InDelta(t, rImg[i], result.R[i], 0.01, fmt.Sprintf("Red channel at index %d should be unchanged", i))
					assert.InDelta(t, gImg[i], result.G[i], 0.01, fmt.Sprintf("Green channel at index %d should be unchanged", i))
					assert.InDelta(t, bImg[i], result.B[i], 0.01, fmt.Sprintf("Blue channel at index %d should be unchanged", i))
				}
			} else {
				// With non-zero wbValue, neutral gray should remain neutral (grayworld assumption)
				for i := 0; i < len(rImg); i++ {
					assert.InDelta(t, result.R[i], result.G[i], 0.1, fmt.Sprintf("Red and green should be close at index %d", i))
					assert.InDelta(t, result.G[i], result.B[i], 0.1, fmt.Sprintf("Green and blue should be close at index %d", i))
				}
			}
		})
	}
}
