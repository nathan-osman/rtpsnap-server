package source

import (
	"fmt"
	"syscall"

	"github.com/nathan-osman/rtpsnap-server/command"
	"github.com/nathan-osman/rtpsnap-server/config"
)

// Source represents an RTP audio source
type Source struct {
	FIFO string
	cmd  *command.Command
}

// New creates a new Source instance.
func New(cfg *config.Source) (*Source, error) {
	fifo := fmt.Sprintf("/tmp/%s.fifo", cfg.Name)
	if err := syscall.Mkfifo(fifo, 0666); err != nil {
		return nil, err
	}
	cmd, err := command.New(
		fmt.Sprintf("gstreamer-%s", cfg.Name),
		"gst-launch-1.0",
		"udpsrc",
		fmt.Sprintf("port=%d", cfg.Port),
		"caps=\"application/x-rtp,media=audio,encoding-name=OPUS,payload=96\"", "!",
		"rtpjitterbuffer", "latency=100", "!",
		"rtpopusdepay", "!",
		"opusdec", "!",
		"audioconvert", "!",
		"audioresample", "!",
		"audio/x-raw,format=S16LE,channels=2,rate=48000", "!",
		"filesink",
		fmt.Sprintf("location=%s", fifo),
	)
	if err != nil {
		return nil, err
	}
	return &Source{
		FIFO: fifo,
		cmd:  cmd,
	}, nil
}

// Close terminates the source.
func (s *Source) Close() {
	s.cmd.Close()
}
