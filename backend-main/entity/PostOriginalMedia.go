package entity

import "time"

type PostOriginalMedia struct {
	ID        int
	UUID      string
	PostID    int
	MediaType string
	Name      string
	Sequence  int
	MediaPath string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
