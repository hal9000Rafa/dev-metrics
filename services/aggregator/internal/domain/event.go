package domain

import "time"

type ProcessedEvent struct {
	EventID     string    `json:"event_id"`
	DeveloperID string    `json:"developer_id"`
	MetricType  string    `json:"metric_type"`
	Value       float64   `json:"value"`
	Repository  string    `json:"repository"`
	Timestamp   time.Time `json:"timestamp"`
	ProcessedAt time.Time `json:"processed_at"`
	ProcessorID string    `json:"processor_id"`
}

type DeveloperSummary struct {
	DeveloperID       string    `json:"developer_id"`
	TotalCommits      int64     `json:"total_commits"`
	TotalPullRequests int64     `json:"total_pull_requests"`
	TotalReviewTime   float64   `json:"-"`
	ReviewCount       int64     `json:"-"`
	AvgReviewTime     float64   `json:"avg_review_time_minutes"`
	EventsProcessed   int64     `json:"events_processed"`
	LastActivity      time.Time `json:"last_activity"`
}