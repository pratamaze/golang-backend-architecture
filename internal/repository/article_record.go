package repository

import (
	"time"

	"github.com/pratamaze/golang-backend-architecture/internal/entity"
)

type articleRecord struct {
	ID        int64     `gorm:"primaryKey"`
	AuthorID  int64     `gorm:"not null"`
	Title     string    `gorm:"size:200;not null"`
	Content   string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

func (articleRecord) TableName() string {
	return "articles"
}

func toArticleRecord(article entity.Article) articleRecord {
	return articleRecord{
		ID:        article.ID,
		AuthorID:  article.AuthorID,
		Title:     article.Title,
		Content:   article.Content,
		CreatedAt: article.CreatedAt,
		UpdatedAt: article.UpdatedAt,
	}
}

func toArticleEntity(record articleRecord) entity.Article {
	return entity.Article{
		ID:        record.ID,
		AuthorID:  record.AuthorID,
		Title:     record.Title,
		Content:   record.Content,
		CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt,
	}
}
