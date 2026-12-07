package imageproc

import (
	"fmt"
	"testing"

	"image"
)

// assert is a minimal stdlib stand-in for the testify calls used below
// (imageproc is standard-library only).
var assert assertions

type assertions struct{}

func (assertions) NoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func (assertions) InDelta(t *testing.T, want, got, delta float32, msg string) {
	t.Helper()
	diff := want - got
	if diff < 0 {
		diff = -diff
	}
	if diff > delta {
		t.Errorf("%s: want %v, got %v (delta %v)", msg, want, got, delta)
	}
}

func (assertions) Less(t *testing.T, got, limit float32, msg string) {
	t.Helper()
	if !(got < limit) {
		t.Errorf("%s: %v is not less than %v", msg, got, limit)
	}
}

func (assertions) Greater(t *testing.T, got, limit float32, msg string) {
	t.Helper()
	if !(got > limit) {
		t.Errorf("%s: %v is not greater than %v", msg, got, limit)
	}
}

func TestExposureProcessing(t *testing.T) {
	tests := []struct {
		name      string
		exposure  float32
		isOriginal bool
	}{
		{"negative exposure", -50, false},
		{"zero exposure", 0.0, true},
		{"positive exposure", +50, false},
		{"max negative", -100, false},
		{"max positive", +100, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a 3x3 test image with known RGB values
			width := 3
			height := 3
			rImg := make([]float32, width*height)
			gImg := make([]float32, width*height)
			bImg := make([]float32, width*height)

			// Set known values (mid-gray)
			const gray = float32(128.0)
			for i := 0; i < width*height; i++ {
				rImg[i] = gray
				gImg[i] = gray
				bImg[i] = gray
			}

			img, err := NewLinearImage(rImg, gImg, bImg, image.Rect(0, 0, width, height))
			assert.NoError(t, err)
			
			// Clone original for comparison
			rCopy := make([]float32, len(rImg))
			gCopy := make([]float32, len(gImg))
			bCopy := make([]float32, len(bImg))
			copy(rCopy, rImg)
			copy(gCopy, gImg)
			copy(bCopy, bImg)

			// Apply exposure (modifies in place)
			err = img.ApplySettings(ProcessingSettings{Exposure: tt.exposure})
			assert.NoError(t, err)

			if tt.isOriginal {
				// Zero exposure should preserve original values
				for i := 0; i < len(rImg); i++ {
					assert.InDelta(t, rCopy[i], rImg[i], 0.01, fmt.Sprintf("Red channel at index %d should be unchanged", i))
					assert.InDelta(t, gCopy[i], gImg[i], 0.01, fmt.Sprintf("Green channel at index %d should be unchanged", i))
					assert.InDelta(t, bCopy[i], bImg[i], 0.01, fmt.Sprintf("Blue channel at index %d should be unchanged", i))
				}
			} else {
				// Apply exposure (modifies in place) - check for brightness change
				multiplier := float32(1.0 + tt.exposure/100.0)
				
				// Calculate expected values with clamp bounds
				clampFloor := float32(0.3)
				clampCeil := float32(3.0)
				if multiplier < clampFloor {
					multiplier = clampFloor
				} else if multiplier > clampCeil {
					multiplier = clampCeil
				}

				// Test center pixel (index 1)
				centerIdx := 1
				expectedValue := gray * float32(multiplier)
				
				assert.InDelta(t, expectedValue, rImg[centerIdx], 1.0, fmt.Sprintf("Red channel should be approximately %f", expectedValue))
				assert.InDelta(t, expectedValue, gImg[centerIdx], 1.0, fmt.Sprintf("Green channel should be approximately %f", expectedValue))
				assert.InDelta(t, expectedValue, bImg[centerIdx], 1.0, fmt.Sprintf("Blue channel should be approximately %f", expectedValue))
				
				if tt.exposure < 0 {
					assert.Less(t, rImg[centerIdx], gray-1.0, "Negative exposure should darken")
				} else if tt.exposure > 0 {
					assert.Greater(t, rImg[centerIdx], gray+1.0, "Positive exposure should brighten")
				}
			}
		})
	}
}

func TestExposureClamping(t *testing.T) {
	width := 2
	height := 2
	rImg := make([]float32, width*height)
	gImg := make([]float32, width*height)
	bImg := make([]float32, width*height)

	const gray = float32(100.0)
	for i := 0; i < width*height; i++ {
		rImg[i] = gray
		gImg[i] = gray
		bImg[i] = gray
	}

	img, err := NewLinearImage(rImg, gImg, bImg, image.Rect(0, 0, width, height))
	assert.NoError(t, err)
	initialValue := gray

	// Apply extreme negative exposure (-100%)
	err = img.ApplySettings(ProcessingSettings{Exposure: -100})
	assert.NoError(t, err)
	resultNegative := rImg[0]
	
	// Should not clip to absolute black, should be near the clamp floor (~0.3x original)
	expectedNegative := initialValue * 0.3
	assert.InDelta(t, expectedNegative, resultNegative, 2.0, "Should darken but not over-black")

	// Apply extreme positive exposure (+100%) on a fresh image
	rImg2 := make([]float32, width*height)
	gImg2 := make([]float32, width*height)
	bImg2 := make([]float32, width*height)
	for i := 0; i < width*height; i++ {
		rImg2[i] = gray
		gImg2[i] = gray
		bImg2[i] = gray
	}

	img2, _ := NewLinearImage(rImg2, gImg2, bImg2, image.Rect(0, 0, width, height))
	err = img2.ApplySettings(ProcessingSettings{Exposure: +100})
	assert.NoError(t, err)
	resultPositive := rImg2[0]

	// +100% maps to 2.0x (1.0 + 100/100); the 3.0x ceiling is unreachable within the slider range
	expectedPositive := initialValue * 2.0
	assert.InDelta(t, expectedPositive, resultPositive, 2.0, "Should brighten but not over-white")
}

func TestExposureFormula(t *testing.T) {
	width := 1
	height := 1
	rImg := make([]float32, width*height)
	gImg := make([]float32, width*height)
	bImg := make([]float32, width*height)

	initialValue := float32(50.0)
	for i := 0; i < width*height; i++ {
		rImg[i] = initialValue
		gImg[i] = initialValue
		bImg[i] = initialValue
	}

	img, err := NewLinearImage(rImg, gImg, bImg, image.Rect(0, 0, width, height))
	assert.NoError(t, err)

	// Test +100% exposure = 2x multiplier (linear formula: 1.0 + 100/100 = 2.0)
	err = img.ApplySettings(ProcessingSettings{Exposure: +100})
	assert.NoError(t, err)
	resultPlus100 := rImg[0]
	expectedPositive := initialValue * 2.0
	assert.InDelta(t, expectedPositive, resultPlus100, 0.5, "+100% should approximately double brightness")

	// Test -100% exposure = clamp floor (1.0 + (-100)/100 = 0.0, but clamped to ~0.3)
	rImg2 := make([]float32, width*height)
	gImg2 := make([]float32, width*height)
	bImg2 := make([]float32, width*height)
	for i := 0; i < width*height; i++ {
		rImg2[i] = initialValue
		gImg2[i] = initialValue
		bImg2[i] = initialValue
	}

	img2, _ := NewLinearImage(rImg2, gImg2, bImg2, image.Rect(0, 0, width, height))
	err = img2.ApplySettings(ProcessingSettings{Exposure: -100})
	assert.NoError(t, err)
	resultMinus100 := rImg2[0]

	// With clamp floor at 0.3: expected ~= initialValue * 0.3
	expectedNegative := initialValue * 0.3
	assert.InDelta(t, expectedNegative, resultMinus100, 5.0, "-100% should approximately apply clamp floor")

	// Test 0 exposure = 1x multiplier (original)
	rImg3 := make([]float32, width*height)
	gImg3 := make([]float32, width*height)
	bImg3 := make([]float32, width*height)
	for i := 0; i < width*height; i++ {
		rImg3[i] = initialValue
		gImg3[i] = initialValue
		bImg3[i] = initialValue
	}

	img3, _ := NewLinearImage(rImg3, gImg3, bImg3, image.Rect(0, 0, width, height))
	err = img3.ApplySettings(ProcessingSettings{Exposure: 0})
	assert.NoError(t, err)
	resultZero := rImg3[0]
	expectedOriginal := initialValue * 1.0
	assert.InDelta(t, expectedOriginal, resultZero, 0.5, "0% should be original brightness")
}
