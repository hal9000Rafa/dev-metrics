package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type MetricType string

const (
	MetricCommits           MetricType = "commits"
	MetricPullRequests      MetricType = "pull_requests"
	MetricReviewTimeMinutes MetricType = "review_time_minutes"
)

type RawEvent struct {
	EventID     string     `json:"event_id"`
	DeveloperID string     `json:"developer_id"`
	MetricType  MetricType `json:"metric_type"`
	Value       float64    `json:"value"`
	Repository  string     `json:"repository"`
	Timestamp   time.Time  `json:"timestamp"`
}

type ProcessedEvent struct {
	RawEvent
	ProcessedAt time.Time `json:"processed_at"`
	ProcessorID string    `json:"processor_id"`
}

var (
	ErrInvalidEventID    = errors.New("event_id inválido: deve ser UUID v4")
	ErrEmptyDeveloperID  = errors.New("developer_id não pode ser vazio")
	ErrInvalidMetricType = errors.New("metric_type inválido")
	ErrNegativeValue     = errors.New("value deve ser >= 0")
	ErrValueExceedsMax   = errors.New("review_time_minutes não pode exceder 1440")
	ErrFutureTimestamp   = errors.New("timestamp não pode ser no futuro")
	ErrEmptyTimestamp    = errors.New("timestamp é obrigatório")
)

func (e *RawEvent) Validate() error {
	if _, err := uuid.Parse(e.EventID); err != nil {
		return ErrInvalidEventID
	}
	if e.DeveloperID == "" {
		return ErrEmptyDeveloperID
	}
	switch e.MetricType {
	case MetricCommits, MetricPullRequests, MetricReviewTimeMinutes:
	default:
		return ErrInvalidMetricType
	}
	if e.Value < 0 {
		return ErrNegativeValue
	}
	if e.MetricType == MetricReviewTimeMinutes && e.Value > 1440 {
		return ErrValueExceedsMax
	}
	if e.Timestamp.IsZero() {
		return ErrEmptyTimestamp
	}
	if e.Timestamp.After(time.Now().Add(5 * time.Second)) {
		return ErrFutureTimestamp
	}
	return nil
}
