package imageproc

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"math"
)

func Clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func SRGBToLinear(v float32) float32 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return float32(math.Pow(float64((v+0.055)/1.055), 2.4))
}

func LinearToSRGB(v float32) float32 {
	if v <= 0.0031308 {
		return v * 12.92
	}
	return 1.055*float32(math.Pow(float64(v), 1/2.4)) - 0.055
}

func ConvertToLinearImage(img image.Image) *LinearImage {
	bounds := img.Bounds()
	imageWidth, imageHeight := bounds.Dx(), bounds.Dy()
	size := imageWidth * imageHeight
	linearImage := &LinearImage{
		Width:  imageWidth,
		Height: imageHeight,
		R:      make([]float32, size),
		G:      make([]float32, size),
		B:      make([]float32, size),
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			i := linearImage.Index(x, y)
			linearImage.R[i] = SRGBToLinear(float32(r) / 65535.0)
			linearImage.G[i] = SRGBToLinear(float32(g) / 65535.0)
			linearImage.B[i] = SRGBToLinear(float32(b) / 65535.0)
		}
	}
	return linearImage
}

func ConvertToSRGBImage(img *LinearImage) image.Image {
	bounds := image.Rect(0, 0, img.Width, img.Height)
	srgbImage := image.NewRGBA(bounds)

	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			i := img.Index(x, y)
			r := Clamp01(LinearToSRGB(img.R[i]))
			g := Clamp01(LinearToSRGB(img.G[i]))
			b := Clamp01(LinearToSRGB(img.B[i]))

			srgbImage.SetRGBA(x, y, color.RGBA{
				R: uint8(r*255 + 0.5), // Adding 0.5 for rounding to the nearest integer
				G: uint8(g*255 + 0.5),
				B: uint8(b*255 + 0.5),
				A: 255,
			})
		}
	}
	return srgbImage
}

func EncodeJPEGBase64(img image.Image, quality int) (string, error) {
	var buf bytes.Buffer

	err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality})
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// computeChannelAverages calculates the mean color value for each channel across the image.
func computeChannelAverages(img *LinearImage) (float64, float64, float64) {
	size := int(len(img.R))

	if size == 0 {
		return 0.5, 0.5, 0.5
	}

	var sumR, sumG, sumB float64

	// Simple approach: iterate through all pixels (no sampling for simplicity)
	for i := 0; i < size; i++ {
		sumR += float64(img.R[i])
		sumG += float64(img.G[i])
		sumB += float64(img.B[i])
	}

	return sumR / float64(size), sumG / float64(size), sumB / float64(size)
}

// ApplyGrayWorldWhiteBalance applies grayworld white balance adjustment to the image.
// The grayworld assumption: average scene colors across R/G/B channels are approximately equal (neutral).
// We compute channel averages and scale each channel to restore neutral tones.
func ApplyGrayWorldWhiteBalance(img *LinearImage, wbValue float32) *LinearImage {
	if wbValue == 0.0 {
		return img // No white balance adjustment needed
	}

	// Compute channel averages using simple iteration through all pixels
	rAvg, gAvg, bAvg := computeChannelAverages(img)

	// Grayworld algorithm: neutralize by scaling each channel based on deviation from gray
	// Assumes average scene RGB values should be approximately equal (neutral gray)
	avg := (rAvg + gAvg + bAvg) / 3.0

	var rScale, gScale, bScale float64

	if math.Abs(rAvg-avg) > 1e-12 {
		rScale = avg / rAvg
	} else {
		rScale = 1.0
	}

	if math.Abs(gAvg-avg) > 1e-12 {
		gScale = avg / gAvg
	} else {
		gScale = 1.0
	}

	if math.Abs(bAvg-avg) > 1e-12 {
		bScale = avg / bAvg
	} else {
		bScale = 1.0
	}

	// Apply per-channel scaling to preserve color balance for neutral tones
	for i := range img.R {
		img.R[i] = float32(math.Min(1.0, math.Max(0.0, float64(img.R[i])*rScale)))
		img.G[i] = float32(math.Min(1.0, math.Max(0.0, float64(img.G[i])*gScale)))
		img.B[i] = float32(math.Min(1.0, math.Max(0.0, float64(img.B[i])*bScale)))
	}

	return img
}

func ApplySettings(img *LinearImage, settings ProcessingSettings) {
	if settings.Invert {
		InvertImage(img)
	}

	if settings.Exposure != 0 {
		ApplyExposure(img, settings.Exposure)
	}

	// Apply white balance using grayworld algorithm
	ApplyGrayWorldWhiteBalance(img, settings.WhiteBalance)

	// Tint scalar adjustment (green shift)
	tintAdjust := settings.Tint / 100.0 // Positive = more magenta, negative = more green
	if tintAdjust != 0.0 {
		for i := range img.R {
			deltaRFloat := math.Min(0.0, math.Max(-0.5, float64(tintAdjust)*0.1))
			deltaGFloat := -deltaRFloat * 0.8
			clampedR := math.Max(0.0, math.Min(1.0, float64(img.R[i])+deltaRFloat))
			clampedG := math.Max(0.0, math.Min(1.0, float64(img.G[i])+deltaGFloat))
			deltaBFloat := deltaRFloat * 0.85
			clampedB := math.Max(0.0, math.Min(1.0, float64(img.B[i])+deltaBFloat))
			img.R[i] = float32(clampedR)
			img.G[i] = float32(clampedG)
			img.B[i] = float32(clampedB)
		}
	}

}
