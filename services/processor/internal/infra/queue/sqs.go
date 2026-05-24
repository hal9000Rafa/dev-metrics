package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/dev-metrics/processor/internal/domain"
)

type SQSClient interface {
	ReceiveMessage(ctx context.Context, params *sqs.ReceiveMessageInput, optFns ...func(*sqs.Options)) (*sqs.ReceiveMessageOutput, error)
	DeleteMessage(ctx context.Context, params *sqs.DeleteMessageInput, optFns ...func(*sqs.Options)) (*sqs.DeleteMessageOutput, error)
	SendMessage(ctx context.Context, params *sqs.SendMessageInput, optFns ...func(*sqs.Options)) (*sqs.SendMessageOutput, error)
	GetQueueUrl(ctx context.Context, params *sqs.GetQueueUrlInput, optFns ...func(*sqs.Options)) (*sqs.GetQueueUrlOutput, error)
}

type Consumer struct {
	client   SQSClient
	queueURL string
	logger   *slog.Logger
}

func NewConsumer(client SQSClient, queueName string) (*Consumer, error) {
	out, err := client.GetQueueUrl(context.Background(), &sqs.GetQueueUrlInput{
		QueueName: aws.String(queueName),
	})
	if err != nil {
		return nil, fmt.Errorf("falha ao obter URL da fila %s: %w", queueName, err)
	}
	return &Consumer{client: client, queueURL: *out.QueueUrl, logger: slog.Default()}, nil
}

func (c *Consumer) Messages(ctx context.Context) <-chan types.Message {
	ch := make(chan types.Message, 10)
	go func() {
		defer close(ch)
		for {
			select {
			case <-ctx.Done():
				return
			default:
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
					continue
				}
				for _, msg := range out.Messages {
					select {
					case ch <- msg:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()
	return ch
}

func (c *Consumer) Delete(ctx context.Context, receiptHandle string) error {
	_, err := c.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(c.queueURL),
		ReceiptHandle: aws.String(receiptHandle),
	})
	return err
}

func ParseMessage(body string) (domain.RawEvent, error) {
	var event domain.RawEvent
	if err := json.Unmarshal([]byte(body), &event); err != nil {
		return domain.RawEvent{}, fmt.Errorf("JSON inválido: %w", err)
	}
	return event, nil
}

type Publisher struct {
	client   SQSClient
	queueURL string
}

func NewPublisher(client SQSClient, queueName string) (*Publisher, error) {
	out, err := client.GetQueueUrl(context.Background(), &sqs.GetQueueUrlInput{
		QueueName: aws.String(queueName),
	})
	if err != nil {
		return nil, fmt.Errorf("falha ao obter URL da fila %s: %w", queueName, err)
	}
	return &Publisher{client: client, queueURL: *out.QueueUrl}, nil
}

func (p *Publisher) Publish(ctx context.Context, event domain.ProcessedEvent) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("erro ao serializar: %w", err)
	}
	_, err = p.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(p.queueURL),
		MessageBody: aws.String(string(body)),
	})
	return err
}

func RetryWithBackoff(ctx context.Context, maxAttempts int, fn func() error) error {
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := fn(); err == nil {
			return nil
		} else {
			lastErr = err
		}
		if attempt < maxAttempts-1 {
			wait := time.Duration(math.Pow(2, float64(attempt))) * time.Second
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	return lastErr
}