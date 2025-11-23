package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

const filename = "/config.yaml"

// Source represents an RTP source for incoming audio.
type Source struct {

	// Name provides a unique name for the audio source.
	Name string `yaml:"name"`

	// Port indicates the RTP port used for listening.
	Port uint16 `yaml:"port"`
}

// Config provides configuration for the application.
type Config struct {
	Sources []*Source `yaml:"sources"`
}

// Load opens and parses the configuration file.
func Load() (*Config, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	c := &Config{}
	if err := yaml.NewDecoder(f).Decode(c); err != nil {
		return nil, err
	}
	return c, nil
}
