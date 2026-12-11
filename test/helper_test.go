//go:build integration

package test

import (
	"context"
	"os"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/pratamaze/golang-backend-architecture/internal/config"
	"github.com/pratamaze/golang-backend-architecture/internal/gateway/cache"
	messaginggateway "github.com/pratamaze/golang-backend-architecture/internal/gateway/messaging"
	"github.com/pratamaze/golang-backend-architecture/internal/repository"
	"github.com/pratamaze/golang-backend-architecture/internal/usecase"
	"gorm.io/gorm"
)

func newIntegrationArticleUsecase(t *testing.T) (*usecase.ArticleUsecase, *gorm.DB, *repository.Transactor) {
	t.Helper()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://app:app@localhost:5432/app?sslmode=disable"
	}
	db, closeDatabase, err := config.OpenDatabase(context.Background(), config.DatabaseConfig{
		URL:             databaseURL,
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: 0,
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := closeDatabase(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	authorRepository := repository.NewAuthorRepository(db)
	articleRepository := repository.NewArticleRepository(db)
	transactor := repository.NewTransactor(db)
	return usecase.NewArticleUsecase(
		articleRepository,
		usecase.NewAuthorUsecase(authorRepository),
		transactor,
		cache.NewNoopCache(),
		messaginggateway.NewNoopPublisher(),
		validator.New(),
		config.NewLogger(os.Stderr, config.Config{}.LogLevel),
	), db, transactor
}

func deleteArticle(t *testing.T, db *gorm.DB, id int64) {
	t.Helper()
	if id == 0 {
		return
	}
	if err := repository.Conn(context.Background(), db).Exec("DELETE FROM articles WHERE id = ?", id).Error; err != nil {
		t.Errorf("delete article %d: %v", id, err)
	}
}
