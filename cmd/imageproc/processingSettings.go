package imageproc

type ProcessingSettings struct {
	Exposure    float32 `json:"exposure"`
	WhiteBalance float32 `json:"whiteBalance"`
	Tint        float32 `json:"tint"`
	Invert      bool    `json:"invert"`
}

func SetDefaultProcessingSettings() ProcessingSettings {
	return ProcessingSettings{
		Exposure:    0.0,
		WhiteBalance: 0.0,
		Tint:        0.0,
		Invert:      false,
	}
}
