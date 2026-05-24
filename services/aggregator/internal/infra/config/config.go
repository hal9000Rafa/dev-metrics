package config

import "os"

type Config struct {
	AWSEndpoint          string
	AWSRegion            string
	ProcessedEventsQueue string
	EventsTable          string
	SummaryTable         string
	HTTPPort             string
}

func Load() Config {
	return Config{
		AWSEndpoint:          getEnv("AWS_ENDPOINT", "http://localstack:4566"),
		AWSRegion:            getEnv("AWS_REGION", "us-east-1"),
		ProcessedEventsQueue: getEnv("PROCESSED_EVENTS_QUEUE", "processed-events"),
		EventsTable:          getEnv("EVENTS_TABLE", "events"),
		SummaryTable:         getEnv("SUMMARY_TABLE", "developer_summary"),
		HTTPPort:             getEnv("HTTP_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}