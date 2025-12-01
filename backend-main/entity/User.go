package entity

import "time"

type User struct {
	ID          int
	Email       string
	Name        string
	Username    string
	Mobile      string
	Gender      string
	Dob         string
	Bio         string
	Website     string
	AccountType string
	IsVerified  string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   time.Time
}
