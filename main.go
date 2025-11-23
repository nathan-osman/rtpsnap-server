package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/nathan-osman/rtpsnap-server/config"
	"github.com/nathan-osman/rtpsnap-server/source"
)

const filename = "/config.yaml"

func main() {

	// Load the configuration file
	c, err := config.Load()
	if err != nil {
		panic(err)
	}

	// Create a source for each entry
	for _, cfgSrc := range c.Sources {
		s, err := source.New(cfgSrc)
		if err != nil {
			panic(err)
		}
		defer s.Close()
	}

	//...

	// Continue running until SIGINT or SIGTERM are received
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
}
