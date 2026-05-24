package config

import (
	"os"
	"strconv"
)

type Config struct {
	AWSEndpoint          string
	AWSRegion            string
	RawEventsQueue       string
	ProcessedEventsQueue string
	NumWorkers           int
}

func Load() Config {
	return Config{
		AWSEndpoint:          getEnv("AWS_ENDPOINT", "http://localstack:4566"),
		AWSRegion:            getEnv("AWS_REGION", "us-east-1"),
		RawEventsQueue:       getEnv("RAW_EVENTS_QUEUE", "raw-events"),
		ProcessedEventsQueue: getEnv("PROCESSED_EVENTS_QUEUE", "processed-events"),
		NumWorkers:           getEnvInt("NUM_WORKERS", 5),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}