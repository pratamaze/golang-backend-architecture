//go:build integration

package test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/pratamaze/golang-backend-architecture/internal/apperror"
	"github.com/pratamaze/golang-backend-architecture/internal/entity"
	"github.com/pratamaze/golang-backend-architecture/internal/model"
	"github.com/pratamaze/golang-backend-architecture/internal/repository"
)

func TestArticleIntegrationCreateGetUpdate(t *testing.T) {
	articles, db, _ := newIntegrationArticleUsecase(t)
	article, err := articles.Create(context.Background(), model.CreateArticleInput{
		AuthorID: 1,
		Title:    "integration title",
		Content:  "integration content",
	})
	if err != nil {
		t.Fatalf("create article: %v", err)
	}
	t.Cleanup(func() {
		deleteArticle(t, db, article.ID)
	})

	got, err := articles.GetByID(context.Background(), article.ID)
	if err != nil {
		t.Fatalf("get article: %v", err)
	}
	if got.Title != article.Title || got.Content != article.Content {
		t.Fatalf("unexpected article: %#v", got)
	}

	updated, err := articles.Update(context.Background(), article.ID, model.UpdateArticleInput{
		Title:   "updated integration title",
		Content: "updated integration content",
	})
	if err != nil {
		t.Fatalf("update article: %v", err)
	}
	if updated.Title != "updated integration title" || updated.UpdatedAt.IsZero() {
		t.Fatalf("unexpected updated article: %#v", updated)
	}
}

func TestArticleIntegrationTransactionRollback(t *testing.T) {
	_, db, transactor := newIntegrationArticleUsecase(t)
	articleRepository := repository.NewArticleRepository(db)
	article := entity.Article{AuthorID: 1, Title: "rollback", Content: "content"}

	err := transactor.WithinTx(context.Background(), func(ctx context.Context) error {
		if err := articleRepository.Create(ctx, &article); err != nil {
			return err
		}
		return errors.New("force rollback")
	})
	if err == nil {
		t.Fatal("expected transaction error")
	}
	t.Cleanup(func() {
		deleteArticle(t, db, article.ID)
	})

	_, err = articleRepository.GetByID(context.Background(), article.ID)
	if !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("expected rolled-back article to be absent, got %v", err)
	}
}

func TestArticleIntegrationNestedTransactionRollback(t *testing.T) {
	_, db, transactor := newIntegrationArticleUsecase(t)
	articleRepository := repository.NewArticleRepository(db)
	outer := entity.Article{AuthorID: 1, Title: "outer rollback", Content: "content"}
	inner := entity.Article{AuthorID: 1, Title: "inner rollback", Content: "content"}

	err := transactor.WithinTx(context.Background(), func(ctx context.Context) error {
		if err := articleRepository.Create(ctx, &outer); err != nil {
			return err
		}
		return transactor.WithinTx(ctx, func(nestedCtx context.Context) error {
			if err := articleRepository.Create(nestedCtx, &inner); err != nil {
				return err
			}
			return fmt.Errorf("force nested rollback")
		})
	})
	if err == nil {
		t.Fatal("expected nested transaction error")
	}
	t.Cleanup(func() {
		deleteArticle(t, db, outer.ID)
		deleteArticle(t, db, inner.ID)
	})

	for _, id := range []int64{outer.ID, inner.ID} {
		_, err := articleRepository.GetByID(context.Background(), id)
		if !errors.Is(err, apperror.ErrNotFound) {
			t.Fatalf("expected rolled-back article %d to be absent, got %v", id, err)
		}
	}
}
