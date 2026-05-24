package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/dev-metrics/aggregator/internal/infra/api"
	"github.com/dev-metrics/aggregator/internal/infra/config"
	infraqueue "github.com/dev-metrics/aggregator/internal/infra/queue"
	"github.com/dev-metrics/aggregator/internal/infra/repository"
	"github.com/dev-metrics/aggregator/internal/usecase"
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
	dynamoClient := dynamodb.NewFromConfig(awsCfg)

	repo := repository.NewEventRepository(dynamoClient, cfg.EventsTable, cfg.SummaryTable)
	aggregateUC := usecase.NewAggregateEventUseCase(repo)

	consumer, err := infraqueue.NewConsumer(sqsClient, cfg.ProcessedEventsQueue, aggregateUC)
	if err != nil {
		slog.Error("falha ao criar consumer", "error", err)
		os.Exit(1)
	}

	handler := api.NewHandler(repo)
	router := api.NewRouter(handler)
	server := &http.Server{Addr: ":" + cfg.HTTPPort, Handler: router}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	go func() {
		slog.Info("servidor HTTP iniciado", "port", cfg.HTTPPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("servidor HTTP falhou", "error", err)
		}
	}()

	go consumer.Run(ctx)

	<-ctx.Done()
	slog.Info("iniciando graceful shutdown")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	server.Shutdown(shutdownCtx)

	slog.Info("aggregator encerrado")
}