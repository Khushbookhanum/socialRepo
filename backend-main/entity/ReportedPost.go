package entity

import "time"

type ReportedPost struct {
	ID           int
	PostUserID   int
	PostID       int
	ReportedByID int
	Reason       string
	CreatedAt    time.Time
	DeletedAt    time.Time
}
