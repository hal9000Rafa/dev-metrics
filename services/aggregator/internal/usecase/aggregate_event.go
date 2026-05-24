package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/dev-metrics/aggregator/internal/domain"
	"github.com/dev-metrics/aggregator/internal/infra/repository"
)

type Repository interface {
	SaveEvent(ctx context.Context, event domain.ProcessedEvent) error
	UpdateSummary(ctx context.Context, event domain.ProcessedEvent) error
	GetEventsByDeveloper(ctx context.Context, developerID string) ([]domain.ProcessedEvent, error)
	GetSummary(ctx context.Context, developerID string) (*domain.DeveloperSummary, error)
	CheckHealth(ctx context.Context) error
}

type AggregateEventUseCase struct {
	repo   Repository
	logger *slog.Logger
}

func NewAggregateEventUseCase(repo Repository) *AggregateEventUseCase {
	return &AggregateEventUseCase{repo: repo, logger: slog.Default()}
}

func (uc *AggregateEventUseCase) Execute(ctx context.Context, event domain.ProcessedEvent) error {
	log := uc.logger.With("event_id", event.EventID, "developer_id", event.DeveloperID)

	if err := uc.repo.SaveEvent(ctx, event); err != nil {
		if errors.Is(err, repository.ErrDuplicateEvent) {
			log.Info("evento duplicado ignorado")
			return nil
		}
		return fmt.Errorf("falha ao salvar: %w", err)
	}

	if err := uc.repo.UpdateSummary(ctx, event); err != nil {
		log.Error("falha ao atualizar summary", "error", err)
		return fmt.Errorf("falha ao atualizar summary: %w", err)
	}

	log.Info("evento agregado", "metric_type", event.MetricType)
	return nil
}