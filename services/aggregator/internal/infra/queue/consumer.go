package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/dev-metrics/aggregator/internal/domain"
	"github.com/dev-metrics/aggregator/internal/usecase"
)

type SQSClient interface {
	ReceiveMessage(ctx context.Context, params *sqs.ReceiveMessageInput, optFns ...func(*sqs.Options)) (*sqs.ReceiveMessageOutput, error)
	DeleteMessage(ctx context.Context, params *sqs.DeleteMessageInput, optFns ...func(*sqs.Options)) (*sqs.DeleteMessageOutput, error)
	GetQueueUrl(ctx context.Context, params *sqs.GetQueueUrlInput, optFns ...func(*sqs.Options)) (*sqs.GetQueueUrlOutput, error)
}

type Consumer struct {
	client   SQSClient
	queueURL string
	useCase  *usecase.AggregateEventUseCase
	logger   *slog.Logger
}

func NewConsumer(client SQSClient, queueName string, useCase *usecase.AggregateEventUseCase) (*Consumer, error) {
	out, err := client.GetQueueUrl(context.Background(), &sqs.GetQueueUrlInput{
		QueueName: aws.String(queueName),
	})
	if err != nil {
		return nil, fmt.Errorf("falha ao obter URL da fila %s: %w", queueName, err)
	}
	return &Consumer{client: client, queueURL: *out.QueueUrl, useCase: useCase, logger: slog.Default()}, nil
}

func (c *Consumer) Run(ctx context.Context) {
	c.logger.Info("aggregator consumer iniciado")
	for {
		select {
		case <-ctx.Done():
			c.logger.Info("consumer encerrando")
			return
		default:
			c.poll(ctx)
		}
	}
}

func (c *Consumer) poll(ctx context.Context) {
	out, err := c.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(c.queueURL),
		MaxNumberOfMessages: 10,
		WaitTimeSeconds:     5,
	})
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		c.logger.Error("erro ao receber mensagens", "error", err)
		time.Sleep(2 * time.Second)
		return
	}
	for _, msg := range out.Messages {
		c.processMessage(ctx, msg)
	}
}

func (c *Consumer) processMessage(ctx context.Context, msg types.Message) {
	var event domain.ProcessedEvent
	if err := json.Unmarshal([]byte(*msg.Body), &event); err != nil {
		c.logger.Error("JSON inválido", "error", err)
		c.delete(ctx, *msg.ReceiptHandle)
		return
	}
	if err := c.useCase.Execute(ctx, event); err != nil {
		c.logger.Error("falha ao agregar", "event_id", event.EventID, "error", err)
		return
	}
	c.delete(ctx, *msg.ReceiptHandle)
}

func (c *Consumer) delete(ctx context.Context, receiptHandle string) {
	if _, err := c.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(c.queueURL),
		ReceiptHandle: aws.String(receiptHandle),
	}); err != nil {
		c.logger.Error("falha ao deletar mensagem", "error", err)
	}
}