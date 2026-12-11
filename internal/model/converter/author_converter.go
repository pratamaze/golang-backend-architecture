package converter

import (
	"github.com/pratamaze/golang-backend-architecture/internal/entity"
	"github.com/pratamaze/golang-backend-architecture/internal/model"
)

// ToAuthor converts a domain author to its delivery model.
func ToAuthor(author entity.Author) model.Author {
	return model.Author{
		ID:        author.ID,
		Name:      author.Name,
		CreatedAt: author.CreatedAt,
	}
}
