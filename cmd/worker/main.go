package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/pratamaze/golang-backend-architecture/internal/config"
	deliverymessaging "github.com/pratamaze/golang-backend-architecture/internal/delivery/messaging"
)

func main() {
	ctx := context.Background()
	appConfig, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	if !appConfig.Kafka.Enabled {
		slog.Error("worker requires KAFKA_ENABLED=true")
		os.Exit(1)
	}

	logger := config.NewLogger(os.Stdout, appConfig.LogLevel)
	reader := config.NewKafkaReader(appConfig.Kafka, config.ArticleEventsTopic)
	dlqWriter := config.NewKafkaWriter(appConfig.Kafka, config.ArticleEventsDLQTopic)
	consumer := deliverymessaging.NewConsumer(
		reader,
		dlqWriter,
		deliverymessaging.NewArticleCreatedHandler(config.NewValidator(), logger),
		logger,
	)
	defer func() {
		if err := reader.Close(); err != nil {
			logger.Error("close kafka reader", "error", err)
		}
		if err := dlqWriter.Close(); err != nil {
			logger.Error("close kafka writer", "error", err)
		}
	}()

	workerContext, cancel := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := consumer.Run(workerContext); err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("run worker", "error", err)
		os.Exit(1)
	}
}
