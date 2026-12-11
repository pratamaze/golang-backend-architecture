package entity

import "time"

// Author is the domain representation of an article author.
type Author struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}
