package repository

import (
	"time"

	"github.com/pratamaze/golang-backend-architecture/internal/entity"
)

type authorRecord struct {
	ID        int64     `gorm:"primaryKey"`
	Name      string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
}

func (authorRecord) TableName() string {
	return "authors"
}

func toAuthorEntity(record authorRecord) entity.Author {
	return entity.Author{
		ID:        record.ID,
		Name:      record.Name,
		CreatedAt: record.CreatedAt,
	}
}
