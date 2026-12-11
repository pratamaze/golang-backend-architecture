package usecase

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	validator "github.com/go-playground/validator/v10"
	"github.com/pratamaze/golang-backend-architecture/internal/apperror"
	"github.com/pratamaze/golang-backend-architecture/internal/entity"
	"github.com/pratamaze/golang-backend-architecture/internal/model"
)

func TestArticleUsecaseCreateInvalidInput(t *testing.T) {
	repository := &fakeArticleRepository{}
	usecase := newArticleUsecase(repository, &fakeAuthorReader{}, &fakeCache{}, &fakePublisher{})

	_, err := usecase.Create(context.Background(), model.CreateArticleInput{})
	if !errors.Is(err, apperror.ErrInvalid) {
		t.Fatalf("expected invalid error, got %v", err)
	}
	if repository.createCalls != 0 {
		t.Fatal("repository must not be called for invalid input")
	}
}

func TestArticleUsecaseCreateAuthorNotFound(t *testing.T) {
	usecase := newArticleUsecase(
		&fakeArticleRepository{},
		&fakeAuthorReader{err: apperror.New(apperror.NotFound, errors.New("author"))},
		&fakeCache{},
		&fakePublisher{},
	)

	_, err := usecase.Create(context.Background(), validCreateInput())
	if !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("expected not found error, got %v", err)
	}
}

func TestArticleUsecaseCreateSuccess(t *testing.T) {
	publisher := &fakePublisher{}
	usecase := newArticleUsecase(&fakeArticleRepository{}, &fakeAuthorReader{}, &fakeCache{}, publisher)

	article, err := usecase.Create(context.Background(), validCreateInput())
	if err != nil {
		t.Fatalf("create article: %v", err)
	}
	if article.ID != 1 {
		t.Fatalf("expected article id 1, got %d", article.ID)
	}
	if publisher.calls != 1 || publisher.event.Type != "article.created" || publisher.event.EventID == "" {
		t.Fatalf("expected one article.created event, got %#v", publisher)
	}
}

func TestArticleUsecaseCreatePublishFailureDoesNotFailRequest(t *testing.T) {
	usecase := newArticleUsecase(
		&fakeArticleRepository{},
		&fakeAuthorReader{},
		&fakeCache{},
		&fakePublisher{err: errors.New("kafka unavailable")},
	)

	if _, err := usecase.Create(context.Background(), validCreateInput()); err != nil {
		t.Fatalf("create article: %v", err)
	}
}

func TestArticleUsecaseGetByIDCacheReadErrorFallsBackToRepository(t *testing.T) {
	repository := &fakeArticleRepository{article: entity.Article{ID: 4, AuthorID: 1, Title: "cached later", Content: "body"}}
	cache := &fakeCache{getErr: errors.New("redis unavailable")}
	usecase := newArticleUsecase(repository, &fakeAuthorReader{}, cache, &fakePublisher{})

	article, err := usecase.GetByID(context.Background(), 4)
	if err != nil {
		t.Fatalf("get article: %v", err)
	}
	if article.ID != 4 || repository.getCalls != 1 || cache.setCalls != 1 {
		t.Fatalf("expected repository fallback and cache set, got %#v %#v", repository, cache)
	}
}

func TestArticleUsecaseGetByIDNotFound(t *testing.T) {
	repository := &fakeArticleRepository{getErr: apperror.New(apperror.NotFound, errors.New("article"))}
	usecase := newArticleUsecase(repository, &fakeAuthorReader{}, &fakeCache{}, &fakePublisher{})

	_, err := usecase.GetByID(context.Background(), 9)
	if !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("expected not found error, got %v", err)
	}
}

func TestArticleUsecaseUpdateInvalidatesCache(t *testing.T) {
	cache := &fakeCache{}
	usecase := newArticleUsecase(&fakeArticleRepository{}, &fakeAuthorReader{}, cache, &fakePublisher{})

	if _, err := usecase.Update(context.Background(), 8, model.UpdateArticleInput{
		Title:   "updated",
		Content: "body",
	}); err != nil {
		t.Fatalf("update article: %v", err)
	}
	if cache.deleteCalls != 1 || cache.deletedID != 8 {
		t.Fatalf("expected cache invalidation for id 8, got %#v", cache)
	}
}

func validCreateInput() model.CreateArticleInput {
	return model.CreateArticleInput{AuthorID: 1, Title: "title", Content: "content"}
}

func newArticleUsecase(
	articles *fakeArticleRepository,
	authors *fakeAuthorReader,
	cache *fakeCache,
	publisher *fakePublisher,
) *ArticleUsecase {
	return NewArticleUsecase(
		articles,
		authors,
		fakeTransactor{},
		cache,
		publisher,
		validator.New(),
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
}

type fakeTransactor struct{}

func (fakeTransactor) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeArticleRepository struct {
	article     entity.Article
	createCalls int
	getCalls    int
	getErr      error
}

func (f *fakeArticleRepository) Create(_ context.Context, article *entity.Article) error {
	f.createCalls++
	article.ID = 1
	article.CreatedAt = time.Now().UTC()
	article.UpdatedAt = article.CreatedAt
	return nil
}

func (f *fakeArticleRepository) GetByID(_ context.Context, _ int64) (entity.Article, error) {
	f.getCalls++
	if f.getErr != nil {
		return entity.Article{}, f.getErr
	}
	return f.article, nil
}

func (f *fakeArticleRepository) Update(_ context.Context, article *entity.Article) error {
	article.UpdatedAt = time.Now().UTC()
	return nil
}

type fakeAuthorReader struct {
	err error
}

func (f *fakeAuthorReader) GetByID(_ context.Context, id int64) (model.Author, error) {
	if f.err != nil {
		return model.Author{}, f.err
	}
	return model.Author{ID: id, Name: "author"}, nil
}

type fakeCache struct {
	getErr      error
	setCalls    int
	deleteCalls int
	deletedID   int64
}

func (f *fakeCache) GetArticle(context.Context, int64) (model.Article, bool, error) {
	return model.Article{}, false, f.getErr
}

func (f *fakeCache) SetArticle(context.Context, model.Article, time.Duration) error {
	f.setCalls++
	return nil
}

func (f *fakeCache) DeleteArticle(_ context.Context, id int64) error {
	f.deleteCalls++
	f.deletedID = id
	return nil
}

type fakePublisher struct {
	err   error
	calls int
	event model.ArticleCreatedEvent
}

func (f *fakePublisher) PublishArticleCreated(_ context.Context, event model.ArticleCreatedEvent) error {
	f.calls++
	f.event = event
	return f.err
}
