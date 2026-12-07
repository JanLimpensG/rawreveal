package imageproc

import (
	"fmt"
	"testing"

	"image"
)

func TestApplyWhiteBalance(t *testing.T) {
	tests := []struct {
		name          string
		wbValue       float32
		inputNeutral  bool
		expectedScale float32
	}{
		{"zero wb value", 0.0, true, 1.0},
		{"neutral gray input - mid range", 50.0, false, 1.425},
		{"neutral gray input - negative", -50.0, false, 0.575},
		{"positive extreme value", 100.0, false, 1.25},
		{"negative extreme value", -100.0, false, 0.8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			width := 4
			height := 4
			rImg := make([]float32, width*height)
			gImg := make([]float32, width*height)
			bImg := make([]float32, width*height)

			// Create a neutral gray test image
			const gray = float32(180.0)
			for i := 0; i < width*height; i++ {
				rImg[i] = gray
				gImg[i] = gray
				bImg[i] = gray
			}

			img, err := NewLinearImage(rImg, gImg, bImg, image.Rect(0, 0, width, height))
			if err != nil {
				t.Fatalf("NewLinearImage failed: %v", err)
			}

			// Apply white balance
			ApplyWhiteBalance(img, tt.wbValue)

			// Verify zero wb value results in no change (identity transform)
			if tt.wbValue == 0.0 {
				for i := 0; i < len(rImg); i++ {
					if img.R[i] != rImg[i] {
						t.Errorf("Red channel at index %d changed unexpectedly: got %.4f, want %.4f", i, img.R[i], rImg[i])
					}
					if img.G[i] != gImg[i] {
						t.Errorf("Green channel at index %d changed unexpectedly: got %.4f, want %.4f", i, img.G[i], gImg[i])
					}
					if img.B[i] != bImg[i] {
						t.Errorf("Blue channel at index %d changed unexpectedly: got %.4f, want %.4f", i, img.B[i], bImg[i])
					}
				}
			} else {
				// Verify that neutral gray remains approximately neutral after white balance adjustment
				for i := 0; i < len(rImg); i++ {
					if img.R[i] != img.G[i] && fmt.Sprintf("%.4f", img.R[i]) != fmt.Sprintf("%.4f", img.G[i]) {
						t.Errorf("Red and green should remain close after white balance adjustment: R=%.4f, G=%.4f at index %d", img.R[i], img.G[i], i)
					}
					if img.G[i] != img.B[i] && fmt.Sprintf("%.4f", img.G[i]) != fmt.Sprintf("%.4f", img.B[i]) {
						t.Errorf("Green and blue should remain close after white balance adjustment: G=%.4f, B=%.4f at index %d", img.G[i], img.B[i], i)
					}
				}

				// Verify color channels remain within [0.0, 1.0] bounds
				for i := 0; i < len(rImg); i++ {
					if img.R[i] < 0.0 || img.R[i] > 1.0 {
						t.Errorf("Red channel value out of bounds: %.4f", img.R[i])
					}
					if img.G[i] < 0.0 || img.G[i] > 1.0 {
						t.Errorf("Green channel value out of bounds: %.4f", img.G[i])
					}
					if img.B[i] < 0.0 || img.B[i] > 1.0 {
						t.Errorf("Blue channel value out of bounds: %.4f", img.B[i])
					}
				}

				// Test with colored image - verify independent channel adjustment
				coloredRImg := make([]float32, width*height)
				coloredGImg := make([]float32, width*height)
				coloredBImg := make([]float32, width*height)

				for i := 0; i < width*height; i++ {
					coloredRImg[i] = 0.3 + float32(i%4)*0.15 // Varying red values
					coloredGImg[i] = 0.4 + float32(i%3)*0.10 // Varying green values
					coloredBImg[i] = 0.5 - float32(i%2)*0.075 // Varying blue values
				}

				coloredImg, err := NewLinearImage(coloredRImg, coloredGImg, coloredBImg, image.Rect(0, 0, width, height))
				if err != nil {
					t.Fatalf("NewLinearImage failed: %v", err)
				}

				ApplyWhiteBalance(coloredImg, tt.wbValue)

				// All channels should still be within bounds
				for i := 0; i < len(rImg); i++ {
					if coloredImg.R[i] < 0.0 || coloredImg.R[i] > 1.0 {
						t.Errorf("Red channel out of bounds after adjustment: %.4f", coloredImg.R[i])
					}
					if coloredImg.G[i] < 0.0 || coloredImg.G[i] > 1.0 {
						t.Errorf("Green channel out of bounds after adjustment: %.4f", coloredImg.G[i])
					}
					if coloredImg.B[i] < 0.0 || coloredImg.B[i] > 1.0 {
						t.Errorf("Blue channel out of bounds after adjustment: %.4f", coloredImg.B[i])
					}
				}
			}
		})
	}
}

func TestGetWhiteBalanceDescription(t *testing.T) {
	tests := []struct {
		name     string
		wbValue  float32
		expected string
	}{
		{"zero value", 0.0, "Neutral"},
		{"positive value", 25.0, "Warmer 25%"},
		{"negative value", -30.0, "Cooler 30%"},
		{"max positive", 100.0, "Warmer 100%"},
		{"min negative", -100.0, "Cooler 100%"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetWhiteBalanceDescription(tt.wbValue)
			if result != tt.expected {
				t.Errorf("GetWhiteBalanceDescription(%v) = %q, want %q", tt.wbValue, result, tt.expected)
			}
		})
	}
}

func TestApplyWhiteBalanceEmptyImage(t *testing.T) {
	// Create an empty LinearImage (0x0 dimensions)
	rImg := make([]float32, 0)
	gImg := make([]float32, 0)
	bImg := make([]float32, 0)

	img, err := NewLinearImage(rImg, gImg, bImg, image.Rect(0, 0, 0, 0))
	if err != nil {
		t.Fatalf("NewLinearImage failed: %v", err)
	}

	// Should not panic on empty image
	ApplyWhiteBalance(img, 50.0)

	// Image should remain valid
	if img.Width != 0 || img.Height != 0 {
		t.Errorf("Empty image dimensions changed: Width=%d, Height=%d", img.Width, img.Height)
	}
}
