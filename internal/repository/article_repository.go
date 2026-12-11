package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/pratamaze/golang-backend-architecture/internal/apperror"
	"github.com/pratamaze/golang-backend-architecture/internal/entity"
	"gorm.io/gorm"
)

// ArticleRepository persists articles in PostgreSQL.
type ArticleRepository struct {
	db *gorm.DB
}

// NewArticleRepository creates an article repository.
func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

// Create inserts article and assigns its database fields.
func (r *ArticleRepository) Create(ctx context.Context, article *entity.Article) error {
	record := toArticleRecord(*article)
	if err := Conn(ctx, r.db).Create(&record).Error; err != nil {
		return apperror.New(apperror.Internal, fmt.Errorf("create article: %w", err))
	}

	*article = toArticleEntity(record)
	return nil
}

// GetByID returns an article by id.
func (r *ArticleRepository) GetByID(ctx context.Context, id int64) (entity.Article, error) {
	var record articleRecord
	if err := Conn(ctx, r.db).First(&record, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Article{}, apperror.New(apperror.NotFound, fmt.Errorf("article %d", id))
		}
		return entity.Article{}, apperror.New(apperror.Internal, fmt.Errorf("get article %d: %w", id, err))
	}

	return toArticleEntity(record), nil
}

// Update replaces mutable article fields and reports a missing article.
func (r *ArticleRepository) Update(ctx context.Context, article *entity.Article) error {
	var current articleRecord
	if err := Conn(ctx, r.db).First(&current, article.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.New(apperror.NotFound, fmt.Errorf("article %d", article.ID))
		}
		return apperror.New(apperror.Internal, fmt.Errorf("get article %d: %w", article.ID, err))
	}

	now := time.Now().UTC()
	result := Conn(ctx, r.db).Model(&articleRecord{}).Where("id = ?", article.ID).Updates(map[string]any{
		"title":      article.Title,
		"content":    article.Content,
		"updated_at": now,
	})
	if result.Error != nil {
		return apperror.New(apperror.Internal, fmt.Errorf("update article %d: %w", article.ID, result.Error))
	}
	if result.RowsAffected == 0 {
		return apperror.New(apperror.NotFound, fmt.Errorf("article %d", article.ID))
	}

	var record articleRecord
	if err := Conn(ctx, r.db).First(&record, article.ID).Error; err != nil {
		return apperror.New(apperror.Internal, fmt.Errorf("read updated article %d: %w", article.ID, err))
	}

	*article = toArticleEntity(record)
	return nil
}
