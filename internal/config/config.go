package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	GRPCPort string
	DBDSN    string

	AuthAddr     string
	SearchAddr   string
	AuthRequired bool

	AuthTimeout   time.Duration
	SearchTimeout time.Duration

	ValidateTracks       bool
	ValidateTracksStrict bool
}

func Load() (Config, error) {
	cfg := Config{
		GRPCPort: getenv("GRPC_PORT", "8080"),
		DBDSN:    os.Getenv("DB_DSN"),

		AuthAddr:   os.Getenv("AUTH_ADDR"),
		SearchAddr: os.Getenv("SEARCH_ADDR"),

		AuthRequired: getenvBool("AUTH_REQUIRED", false),

		AuthTimeout:   getenvDuration("AUTH_TIMEOUT", 2*time.Second),
		SearchTimeout: getenvDuration("SEARCH_TIMEOUT", 2*time.Second),
		
		ValidateTracks:       getenvBool("VALIDATE_TRACKS", false),
		ValidateTracksStrict: getenvBool("VALIDATE_TRACKS_STRICT", false),
	}

	if cfg.DBDSN == "" {
		return Config{}, fmt.Errorf("DB_DSN is required (example: postgres://playlist:playlist@127.0.0.1:5433/playlist?sslmode=disable)")
	}

	return cfg, nil
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func getenvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

func getenvDuration(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}
