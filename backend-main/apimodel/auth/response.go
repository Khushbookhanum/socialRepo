package apimodel

type Session struct {
	UserID int    `json:"userID"`
	Name   string `json:"name,omitempty"`
	Roles  string `json:"roles,omitempty"`
	TTL    uint64 `json:"ttl"` // time to live in minutes
}
