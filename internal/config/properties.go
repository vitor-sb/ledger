package config

import (
	"errors"
	"os"
)

type Properties struct {
	DatabaseURL   string
	ServerAddress string
	PprofAddress  string // empty = profiling disabled
}

// Load reads the settings from environment variables.
func Load() (Properties, error) {
	properties := Properties{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		ServerAddress: ":8080",
		PprofAddress:  os.Getenv("PPROF_ADDR"),
	}
	if properties.DatabaseURL == "" {
		return Properties{}, errors.New("DATABASE_URL is required")
	}
	if port := os.Getenv("PORT"); port != "" {
		properties.ServerAddress = ":" + port
	}
	return properties, nil
}
