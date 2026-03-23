package ffmpeg

type ffmpegClient struct {
}

type FFMPEGClient interface {
	Probe(filepath string) (FFMPEGProbeResult, error)
}

func NewFFMPEGClient() *ffmpegClient {
	return &ffmpegClient{}
}
