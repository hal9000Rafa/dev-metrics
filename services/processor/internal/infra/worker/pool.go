package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/dev-metrics/processor/internal/infra/queue"
	"github.com/dev-metrics/processor/internal/usecase"
)

type Pool struct {
	numWorkers int
	consumer   *queue.Consumer
	useCase    *usecase.ProcessEventUseCase
	logger     *slog.Logger
}

func NewPool(numWorkers int, consumer *queue.Consumer, useCase *usecase.ProcessEventUseCase) *Pool {
	return &Pool{
		numWorkers: numWorkers,
		consumer:   consumer,
		useCase:    useCase,
		logger:     slog.Default(),
	}
}

func (p *Pool) Run(ctx context.Context) {
	messages := p.consumer.Messages(ctx)
	var wg sync.WaitGroup
	for i := 0; i < p.numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			p.work(ctx, workerID, messages)
		}(i)
	}
	wg.Wait()
	p.logger.Info("todos os workers finalizaram")
}

func (p *Pool) work(ctx context.Context, workerID int, messages <-chan types.Message) {
	log := p.logger.With("worker_id", workerID)
	for msg := range messages {
		p.processMessage(ctx, log, msg)
	}
}

func (p *Pool) processMessage(ctx context.Context, log *slog.Logger, msg types.Message) {
	event, err := queue.ParseMessage(*msg.Body)
	if err != nil {
		log.Error("JSON inválido", "error", err)
		return
	}

	var processErr error
	queue.RetryWithBackoff(ctx, 3, func() error {
		processErr = p.useCase.Execute(ctx, event)
		var ve *usecase.ValidationError
		if errors.As(processErr, &ve) {
			return nil
		}
		return processErr
	})

	var ve *usecase.ValidationError
	if errors.As(processErr, &ve) {
		log.Warn("evento inválido", "event_id", event.EventID, "reason", ve.Reason)
	}

	if err := p.consumer.Delete(ctx, *msg.ReceiptHandle); err != nil {
		log.Error("falha ao deletar mensagem", "error", err)
	}
}