package entity

import "time"

// Article is the domain representation of an article.
type Article struct {
	ID        int64
	AuthorID  int64
	Title     string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}
