package entity

import "time"

type Interest struct {
	ID        int
	Name      string
	Emoji     string
	Sequence  int
	CreatedAt time.Time
	DeletedAt time.Time
}
