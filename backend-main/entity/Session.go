package entity

type Session struct {
	UserID int    `json:"userID"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	TTL    uint64 `json:"ttl"` // in minutes
}
