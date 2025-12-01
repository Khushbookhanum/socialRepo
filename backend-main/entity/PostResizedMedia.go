package entity

import "time"

type PostResizedMedia struct {
	ID              int
	PostID          int
	OriginalMediaID int
	Name            string
	WIDth           int
	Height          int
	MediaPath       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       time.Time
}
