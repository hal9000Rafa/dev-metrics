package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/dev-metrics/processor/internal/domain"
)

type Publisher interface {
	Publish(ctx context.Context, event domain.ProcessedEvent) error
}

type ProcessEventUseCase struct {
	publisher   Publisher
	processorID string
	logger      *slog.Logger
}

func NewProcessEventUseCase(publisher Publisher) *ProcessEventUseCase {
	processorID := os.Getenv("PROCESSOR_ID")
	if processorID == "" {
		processorID = "processor-1"
	}
	return &ProcessEventUseCase{
		publisher:   publisher,
		processorID: processorID,
		logger:      slog.Default(),
	}
}

func (uc *ProcessEventUseCase) Execute(ctx context.Context, event domain.RawEvent) error {
	log := uc.logger.With("event_id", event.EventID, "developer_id", event.DeveloperID)

	if err := event.Validate(); err != nil {
		log.Warn("evento inválido", "reason", err.Error())
		return &ValidationError{Reason: err.Error()}
	}

	processed := domain.ProcessedEvent{
		RawEvent:    event,
		ProcessedAt: time.Now().UTC(),
		ProcessorID: uc.processorID,
	}

	if err := uc.publisher.Publish(ctx, processed); err != nil {
		return fmt.Errorf("falha ao publicar: %w", err)
	}

	log.Info("evento processado", "metric_type", event.MetricType)
	return nil
}

type ValidationError struct {
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s", e.Reason)
}