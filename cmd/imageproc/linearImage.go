package imageproc

import (
	"errors"
	"image"
)

type LinearImage struct {
	Width  int
	Height int
	R      []float32
	G      []float32
	B      []float32
}

// ApplySettings applies processing settings to the linear image in place
func (i *LinearImage) ApplySettings(settings ProcessingSettings) error {
	// Apply exposure adjustment using linear formula
	// multiplier = 1.0 + exposure/100: -100% = 0.0, 0% = 1.0, +100% = 2.0
	multiplier := 1.0 + float32(settings.Exposure)/float32(100)

	// Clamp multiplier to [0.3, 3.0] range to avoid extreme clipping
	const clampFloor = float32(0.3)
	const clampCeil = float32(3.0)
	if multiplier < clampFloor {
		multiplier = clampFloor
	} else if multiplier > clampCeil {
		multiplier = clampCeil
	}

	for idx := range i.R {
		i.R[idx] *= multiplier
		i.G[idx] *= multiplier
		i.B[idx] *= multiplier
	}

	// TODO: Apply white balance, tint, and invert when needed

	return nil
}

func (i *LinearImage) Index(x, y int) int {
	return y*i.Width + x
}

func (i *LinearImage) Clone() *LinearImage {
	clone := &LinearImage{
		Width:  i.Width,
		Height: i.Height,
		R:      make([]float32, len(i.R)),
		G:      make([]float32, len(i.G)),
		B:      make([]float32, len(i.B)),
	}
	copy(clone.R, i.R)
	copy(clone.G, i.G)
	copy(clone.B, i.B)
	return clone
}

// NewLinearImage creates a new LinearImage with the given pixel data and bounds
func NewLinearImage(r, g, b []float32, bounds image.Rectangle) (*LinearImage, error) {
	if len(r) != len(g) || len(g) != len(b) {
		return nil, ErrMismatchedChannels
	}
	img := &LinearImage{
		R:      r,
		G:      g,
		B:      b,
		Width:  bounds.Max.X - bounds.Min.X,
		Height: bounds.Max.Y - bounds.Min.Y,
	}
	return img, nil
}

type Error struct {
	Type string
}

var ErrMismatchedChannels = &Error{Type: "mismatched channels"}

func (e *Error) Unwrap() error {
	return errors.New("image processing error")
}

func (e *Error) Error() string {
	if e.Type == "parse error" {
		return "invalid data format"
	}
	return "image processing error"
}
