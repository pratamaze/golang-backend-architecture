package usecase

import (
	"context"
	"time"

	"github.com/pratamaze/golang-backend-architecture/internal/entity"
	"github.com/pratamaze/golang-backend-architecture/internal/model"
)

// Transactor runs a function in a transaction.
type Transactor interface {
	WithinTx(context.Context, func(context.Context) error) error
}

// ArticleRepository persists articles.
type ArticleRepository interface {
	Create(context.Context, *entity.Article) error
	GetByID(context.Context, int64) (entity.Article, error)
	Update(context.Context, *entity.Article) error
}

// AuthorRepository persists authors.
type AuthorRepository interface {
	GetByID(context.Context, int64) (entity.Author, error)
}

// AuthorReader is the small cross-feature dependency used by articles.
type AuthorReader interface {
	GetByID(context.Context, int64) (model.Author, error)
}

// ArticleCache caches article delivery models.
type ArticleCache interface {
	GetArticle(context.Context, int64) (model.Article, bool, error)
	SetArticle(context.Context, model.Article, time.Duration) error
	DeleteArticle(context.Context, int64) error
}

// ArticlePublisher publishes article domain events.
type ArticlePublisher interface {
	PublishArticleCreated(context.Context, model.ArticleCreatedEvent) error
}
