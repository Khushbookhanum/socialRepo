package entity

import "time"

type UserRole struct {
	ID        int
	UserID    int
	RoleID    int
	CreatedAt time.Time
	DeletedAt time.Time
}
