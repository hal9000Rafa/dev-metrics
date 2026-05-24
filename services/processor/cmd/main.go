package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/dev-metrics/processor/internal/infra/config"
	infraqueue "github.com/dev-metrics/processor/internal/infra/queue"
	"github.com/dev-metrics/processor/internal/infra/worker"
	"github.com/dev-metrics/processor/internal/usecase"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg := config.Load()

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(cfg.AWSRegion),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider("test", "test", ""),
		),
		awsconfig.WithEndpointResolverWithOptions(
			aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
				return aws.Endpoint{URL: cfg.AWSEndpoint}, nil
			}),
		),
	)
	if err != nil {
		slog.Error("falha ao configurar AWS", "error", err)
		os.Exit(1)
	}

	sqsClient := sqs.NewFromConfig(awsCfg)

	consumer, err := infraqueue.NewConsumer(sqsClient, cfg.RawEventsQueue)
	if err != nil {
		slog.Error("falha ao criar consumer", "error", err)
		os.Exit(1)
	}

	publisher, err := infraqueue.NewPublisher(sqsClient, cfg.ProcessedEventsQueue)
	if err != nil {
		slog.Error("falha ao criar publisher", "error", err)
		os.Exit(1)
	}

	processUC := usecase.NewProcessEventUseCase(publisher)
	pool := worker.NewPool(cfg.NumWorkers, consumer, processUC)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	slog.Info("processor iniciado", "workers", cfg.NumWorkers)
	pool.Run(ctx)
	slog.Info("processor encerrado")
}