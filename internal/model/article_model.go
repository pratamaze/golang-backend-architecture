package model

import "time"

// Article is the delivery representation of an article.
type Article struct {
	ID        int64     `json:"id" validate:"required,gt=0"`
	AuthorID  int64     `json:"author_id" validate:"required,gt=0"`
	Title     string    `json:"title" validate:"required,max=200"`
	Content   string    `json:"content" validate:"required"`
	CreatedAt time.Time `json:"created_at" validate:"required"`
	UpdatedAt time.Time `json:"updated_at" validate:"required"`
}

// CreateArticleInput contains data required to create an article.
type CreateArticleInput struct {
	AuthorID int64  `json:"author_id" validate:"required,gt=0"`
	Title    string `json:"title" validate:"required,max=200"`
	Content  string `json:"content" validate:"required"`
}

// UpdateArticleInput contains a full replacement for an article.
type UpdateArticleInput struct {
	Title   string `json:"title" validate:"required,max=200"`
	Content string `json:"content" validate:"required"`
}
