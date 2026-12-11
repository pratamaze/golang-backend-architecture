package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/pratamaze/golang-backend-architecture/internal/apperror"
	"github.com/pratamaze/golang-backend-architecture/internal/entity"
	"gorm.io/gorm"
)

// AuthorRepository reads authors from PostgreSQL.
type AuthorRepository struct {
	db *gorm.DB
}

// NewAuthorRepository creates an author repository.
func NewAuthorRepository(db *gorm.DB) *AuthorRepository {
	return &AuthorRepository{db: db}
}

// GetByID returns an author by id.
func (r *AuthorRepository) GetByID(ctx context.Context, id int64) (entity.Author, error) {
	var record authorRecord
	if err := Conn(ctx, r.db).First(&record, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Author{}, apperror.New(apperror.NotFound, fmt.Errorf("author %d", id))
		}
		return entity.Author{}, apperror.New(apperror.Internal, fmt.Errorf("get author %d: %w", id, err))
	}

	return toAuthorEntity(record), nil
}
