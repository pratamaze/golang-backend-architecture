package config

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	deliveryhttp "github.com/pratamaze/golang-backend-architecture/internal/delivery/http"
	"github.com/pratamaze/golang-backend-architecture/internal/delivery/http/middleware"
	"github.com/pratamaze/golang-backend-architecture/internal/delivery/http/route"
	"github.com/pratamaze/golang-backend-architecture/internal/gateway/cache"
	messaginggateway "github.com/pratamaze/golang-backend-architecture/internal/gateway/messaging"
	"github.com/pratamaze/golang-backend-architecture/internal/repository"
	"github.com/pratamaze/golang-backend-architecture/internal/usecase"
)

// Application owns the HTTP server and infrastructure resources.
type Application struct {
	Server *http.Server
	logger *slog.Logger
	close  func() error
}

// NewApplication wires the API using the current environment configuration.
func NewApplication(ctx context.Context) (*Application, error) {
	config, err := Load()
	if err != nil {
		return nil, err
	}

	logger := NewLogger(os.Stdout, config.LogLevel)
	db, closeDatabase, err := OpenDatabase(ctx, config.Database)
	if err != nil {
		return nil, err
	}
	closers := []func() error{closeDatabase}

	authorRepository := repository.NewAuthorRepository(db)
	articleRepository := repository.NewArticleRepository(db)
	authorUsecase := usecase.NewAuthorUsecase(authorRepository)

	articleCache := usecase.ArticleCache(cache.NewNoopCache())
	if config.Redis.Enabled {
		redisClient := NewRedisClient(config.Redis)
		closers = append(closers, redisClient.Close)
		articleCache = cache.NewRedisCache(redisClient)
	}

	articlePublisher := usecase.ArticlePublisher(messaginggateway.NewNoopPublisher())
	if config.Kafka.Enabled {
		publisher := messaginggateway.NewKafkaPublisher(config.Kafka.Brokers, ArticleEventsTopic)
		closers = append(closers, publisher.Close)
		articlePublisher = publisher
	}

	articleUsecase := usecase.NewArticleUsecase(
		articleRepository,
		authorUsecase,
		repository.NewTransactor(db),
		articleCache,
		articlePublisher,
		NewValidator(),
		logger,
	)

	engine := NewGin()
	engine.Use(middleware.RequestID(logger))
	route.Register(engine, deliveryhttp.NewArticleController(articleUsecase), NewReadinessCheck(db))

	return &Application{
		Server: &http.Server{
			Addr:         config.AppAddr,
			Handler:      engine,
			ReadTimeout:  config.HTTPReadTimeout,
			WriteTimeout: config.HTTPWriteTimeout,
		},
		logger: logger,
		close:  joinClosers(closers...),
	}, nil
}

// Shutdown stops HTTP traffic and closes the database connection.
func (a *Application) Shutdown(ctx context.Context) error {
	return errors.Join(a.Server.Shutdown(ctx), a.close())
}

// Logger returns the application logger for process-level messages.
func (a *Application) Logger() *slog.Logger {
	return a.logger
}

// Run starts the HTTP server.
func (a *Application) Run() error {
	err := a.Server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("serve http: %w", err)
	}
	return nil
}

func joinClosers(closers ...func() error) func() error {
	return func() error {
		var errs []error
		for i := len(closers) - 1; i >= 0; i-- {
			if closers[i] == nil {
				continue
			}
			if err := closers[i](); err != nil {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}
}
