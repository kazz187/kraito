package waveform

type Waveform struct {
	AudioHash    string
	OverviewData []byte
	SampleCount  int32
}

type WaveformResponse struct {
	AudioHash    string `json:"audioHash"`
	OverviewData []byte `json:"overviewData"`
	SampleCount  int32  `json:"sampleCount"`
}
