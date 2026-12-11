package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	validator "github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/pratamaze/golang-backend-architecture/internal/apperror"
	"github.com/pratamaze/golang-backend-architecture/internal/model"
	"github.com/pratamaze/golang-backend-architecture/internal/model/converter"
)

const articleCacheTTL = 5 * time.Minute

// ArticleUsecase contains article business operations.
type ArticleUsecase struct {
	articles   ArticleRepository
	authors    AuthorReader
	transactor Transactor
	cache      ArticleCache
	publisher  ArticlePublisher
	validate   *validator.Validate
	logger     *slog.Logger
}

// NewArticleUsecase creates an article use case.
func NewArticleUsecase(
	articles ArticleRepository,
	authors AuthorReader,
	transactor Transactor,
	cache ArticleCache,
	publisher ArticlePublisher,
	validate *validator.Validate,
	logger *slog.Logger,
) *ArticleUsecase {
	return &ArticleUsecase{
		articles:   articles,
		authors:    authors,
		transactor: transactor,
		cache:      cache,
		publisher:  publisher,
		validate:   validate,
		logger:     logger,
	}
}

// Create validates and persists an article, then publishes its event after commit.
func (u *ArticleUsecase) Create(ctx context.Context, input model.CreateArticleInput) (model.Article, error) {
	if err := u.validate.Struct(input); err != nil {
		return model.Article{}, apperror.New(apperror.Invalid, fmt.Errorf("validate article: %w", err))
	}
	if _, err := u.authors.GetByID(ctx, input.AuthorID); err != nil {
		return model.Article{}, err
	}

	article := converter.ToNewArticle(input)
	if err := u.transactor.WithinTx(ctx, func(txCtx context.Context) error {
		return u.articles.Create(txCtx, &article)
	}); err != nil {
		return model.Article{}, err
	}

	result := converter.ToArticle(article)
	occurredAt := time.Now().UTC()
	event := model.ArticleCreatedEvent{
		Event: model.Event{
			EventID:    uuid.NewString(),
			Type:       "article.created",
			OccurredAt: occurredAt,
		},
		Article: result,
	}
	if err := u.publisher.PublishArticleCreated(ctx, event); err != nil {
		u.logger.Error("publish article.created", "error", err, "article_id", article.ID)
	}

	return result, nil
}

// GetByID reads an article from cache when available, then from the repository.
func (u *ArticleUsecase) GetByID(ctx context.Context, id int64) (model.Article, error) {
	if article, found, err := u.cache.GetArticle(ctx, id); err != nil {
		u.logger.Warn("read article cache", "error", err, "article_id", id)
	} else if found {
		return article, nil
	}

	article, err := u.articles.GetByID(ctx, id)
	if err != nil {
		return model.Article{}, err
	}

	result := converter.ToArticle(article)
	if err := u.cache.SetArticle(ctx, result, articleCacheTTL); err != nil {
		u.logger.Warn("write article cache", "error", err, "article_id", id)
	}

	return result, nil
}

// Update validates and replaces an article, then invalidates its cache entry after commit.
func (u *ArticleUsecase) Update(ctx context.Context, id int64, input model.UpdateArticleInput) (model.Article, error) {
	if id <= 0 {
		return model.Article{}, apperror.New(apperror.Invalid, fmt.Errorf("article id must be greater than zero"))
	}
	if err := u.validate.Struct(input); err != nil {
		return model.Article{}, apperror.New(apperror.Invalid, fmt.Errorf("validate article: %w", err))
	}
	article := converter.ToUpdatedArticle(id, input)
	if err := u.transactor.WithinTx(ctx, func(txCtx context.Context) error {
		return u.articles.Update(txCtx, &article)
	}); err != nil {
		return model.Article{}, err
	}

	if err := u.cache.DeleteArticle(ctx, id); err != nil {
		u.logger.Warn("invalidate article cache", "error", err, "article_id", id)
	}

	return converter.ToArticle(article), nil
}
