package entity

import "time"

type PostLike struct {
	ID        int
	PostID    int
	UserID    int
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
