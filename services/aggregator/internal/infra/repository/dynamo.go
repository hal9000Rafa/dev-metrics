package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/dev-metrics/aggregator/internal/domain"
)

type DynamoDBClient interface {
	PutItem(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	UpdateItem(ctx context.Context, params *dynamodb.UpdateItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
	Scan(ctx context.Context, params *dynamodb.ScanInput, optFns ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error)
	DescribeTable(ctx context.Context, params *dynamodb.DescribeTableInput, optFns ...func(*dynamodb.Options)) (*dynamodb.DescribeTableOutput, error)
}

type EventRepository struct {
	client       DynamoDBClient
	eventsTable  string
	summaryTable string
	logger       *slog.Logger
}

func NewEventRepository(client DynamoDBClient, eventsTable, summaryTable string) *EventRepository {
	return &EventRepository{
		client:       client,
		eventsTable:  eventsTable,
		summaryTable: summaryTable,
		logger:       slog.Default(),
	}
}

func (r *EventRepository) SaveEvent(ctx context.Context, event domain.ProcessedEvent) error {
	item, err := attributevalue.MarshalMap(struct {
		EventID     string  `dynamodbav:"event_id"`
		DeveloperID string  `dynamodbav:"developer_id"`
		MetricType  string  `dynamodbav:"metric_type"`
		Value       float64 `dynamodbav:"value"`
		Repository  string  `dynamodbav:"repository"`
		Timestamp   string  `dynamodbav:"timestamp"`
		ProcessedAt string  `dynamodbav:"processed_at"`
		ProcessorID string  `dynamodbav:"processor_id"`
	}{
		EventID:     event.EventID,
		DeveloperID: event.DeveloperID,
		MetricType:  event.MetricType,
		Value:       event.Value,
		Repository:  event.Repository,
		Timestamp:   event.Timestamp.Format(time.RFC3339),
		ProcessedAt: event.ProcessedAt.Format(time.RFC3339),
		ProcessorID: event.ProcessorID,
	})
	if err != nil {
		return fmt.Errorf("erro ao serializar: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.eventsTable),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(event_id)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return ErrDuplicateEvent
		}
		return fmt.Errorf("erro ao salvar evento: %w", err)
	}
	return nil
}

func (r *EventRepository) UpdateSummary(ctx context.Context, event domain.ProcessedEvent) error {
	now := event.Timestamp.Format(time.RFC3339)

	updateExpr := "ADD events_processed :one SET last_activity = :ts"
	exprAttr := map[string]types.AttributeValue{
		":one": &types.AttributeValueMemberN{Value: "1"},
		":ts":  &types.AttributeValueMemberS{Value: now},
	}

	switch event.MetricType {
	case "commits":
		updateExpr = "ADD events_processed :one, total_commits :val SET last_activity = :ts"
		exprAttr[":val"] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%.0f", event.Value)}
	case "pull_requests":
		updateExpr = "ADD events_processed :one, total_pull_requests :val SET last_activity = :ts"
		exprAttr[":val"] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%.0f", event.Value)}
	case "review_time_minutes":
		updateExpr = "ADD events_processed :one, total_review_time :val, review_count :one SET last_activity = :ts"
		exprAttr[":val"] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%.2f", event.Value)}
	}

	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(r.summaryTable),
		Key: map[string]types.AttributeValue{
			"developer_id": &types.AttributeValueMemberS{Value: event.DeveloperID},
		},
		UpdateExpression:          aws.String(updateExpr),
		ExpressionAttributeValues: exprAttr,
	})
	return err
}

func (r *EventRepository) GetEventsByDeveloper(ctx context.Context, developerID string) ([]domain.ProcessedEvent, error) {
	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.eventsTable),
		FilterExpression: aws.String("developer_id = :dev"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":dev": &types.AttributeValueMemberS{Value: developerID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar eventos: %w", err)
	}

	events := make([]domain.ProcessedEvent, 0, len(out.Items))
	for _, item := range out.Items {
		var raw struct {
			EventID     string  `dynamodbav:"event_id"`
			DeveloperID string  `dynamodbav:"developer_id"`
			MetricType  string  `dynamodbav:"metric_type"`
			Value       float64 `dynamodbav:"value"`
			Repository  string  `dynamodbav:"repository"`
			Timestamp   string  `dynamodbav:"timestamp"`
			ProcessedAt string  `dynamodbav:"processed_at"`
			ProcessorID string  `dynamodbav:"processor_id"`
		}
		if err := attributevalue.UnmarshalMap(item, &raw); err != nil {
			r.logger.Warn("erro ao deserializar item", "error", err)
			continue
		}
		ts, _ := time.Parse(time.RFC3339, raw.Timestamp)
		pa, _ := time.Parse(time.RFC3339, raw.ProcessedAt)
		events = append(events, domain.ProcessedEvent{
			EventID:     raw.EventID,
			DeveloperID: raw.DeveloperID,
			MetricType:  raw.MetricType,
			Value:       raw.Value,
			Repository:  raw.Repository,
			Timestamp:   ts,
			ProcessedAt: pa,
			ProcessorID: raw.ProcessorID,
		})
	}
	return events, nil
}

func (r *EventRepository) GetSummary(ctx context.Context, developerID string) (*domain.DeveloperSummary, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.summaryTable),
		Key: map[string]types.AttributeValue{
			"developer_id": &types.AttributeValueMemberS{Value: developerID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar summary: %w", err)
	}
	if out.Item == nil {
		return nil, ErrNotFound
	}

	var raw struct {
		DeveloperID       string  `dynamodbav:"developer_id"`
		TotalCommits      int64   `dynamodbav:"total_commits"`
		TotalPullRequests int64   `dynamodbav:"total_pull_requests"`
		TotalReviewTime   float64 `dynamodbav:"total_review_time"`
		ReviewCount       int64   `dynamodbav:"review_count"`
		EventsProcessed   int64   `dynamodbav:"events_processed"`
		LastActivity      string  `dynamodbav:"last_activity"`
	}
	if err := attributevalue.UnmarshalMap(out.Item, &raw); err != nil {
		return nil, fmt.Errorf("erro ao deserializar: %w", err)
	}

	summary := &domain.DeveloperSummary{
		DeveloperID:       raw.DeveloperID,
		TotalCommits:      raw.TotalCommits,
		TotalPullRequests: raw.TotalPullRequests,
		TotalReviewTime:   raw.TotalReviewTime,
		ReviewCount:       raw.ReviewCount,
		EventsProcessed:   raw.EventsProcessed,
	}
	if raw.ReviewCount > 0 {
		summary.AvgReviewTime = raw.TotalReviewTime / float64(raw.ReviewCount)
	}
	if raw.LastActivity != "" {
		summary.LastActivity, _ = time.Parse(time.RFC3339, raw.LastActivity)
	}
	return summary, nil
}

func (r *EventRepository) CheckHealth(ctx context.Context) error {
	_, err := r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(r.eventsTable),
	})
	return err
}

var (
	ErrDuplicateEvent = errors.New("evento duplicado")
	ErrNotFound       = errors.New("não encontrado")
)