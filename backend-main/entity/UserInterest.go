package entity

import "time"

type UserInterest struct {
	ID         int
	UserID     int
	InterestID int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  time.Time
}
