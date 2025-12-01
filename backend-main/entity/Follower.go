package entity

import "time"

type Follower struct {
	ID         int
	UserID     int
	FollowerID int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  time.Time
}
