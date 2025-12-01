package entity

import "time"

type Otp struct {
	ID        int
	UUID      string
	Otp       string
	SentTo    string
	SentOn    string
	OtpFor    string
	IsUsed    string
	ExpiresOn time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
