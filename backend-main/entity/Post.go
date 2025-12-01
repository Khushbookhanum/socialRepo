package entity

import "time"

type Post struct {
	ID            int
	UserID        int
	Caption       string
	Location      string
	LikesCount    int
	CommentsCount int
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     time.Time
}
