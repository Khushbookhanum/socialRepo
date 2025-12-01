package entity

import "time"

type PostComment struct {
	ID            int
	PostID        int
	UserID        int
	PostCommentID int
	Comment       string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     time.Time
}
