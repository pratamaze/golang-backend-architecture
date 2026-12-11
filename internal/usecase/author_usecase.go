package usecase

import (
	"context"

	"github.com/pratamaze/golang-backend-architecture/internal/model"
	"github.com/pratamaze/golang-backend-architecture/internal/model/converter"
)

// AuthorUsecase reads authors for other application use cases.
type AuthorUsecase struct {
	authors AuthorRepository
}

// NewAuthorUsecase creates an author use case.
func NewAuthorUsecase(authors AuthorRepository) *AuthorUsecase {
	return &AuthorUsecase{authors: authors}
}

// GetByID returns an author by id.
func (u *AuthorUsecase) GetByID(ctx context.Context, id int64) (model.Author, error) {
	author, err := u.authors.GetByID(ctx, id)
	if err != nil {
		return model.Author{}, err
	}

	return converter.ToAuthor(author), nil
}
