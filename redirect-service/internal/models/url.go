package models

import "time"

type URL struct {
	ID         int64      `gorm:"primaryKey" json:"id"`
	ShortCode  string     `gorm:"uniqueIndex" json:"short_code"`
	LongURL    string     `json:"long_url"`
	UserID     string     `json:"user_id"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	ClickCount int64      `json:"click_count" gorm:"default:0"`
}

func (URL) TableName() string {
	return "urls"
}

type CachedURL struct {
	LongURL   string     `json:"long_url"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type ClickEvent struct {
	EventID   string    `json:"event_id"`
	ShortCode string    `json:"short_code"`
	LongURL   string    `json:"long_url"`
	UserAgent string    `json:"user_agent"`
	IP        string    `json:"ip"`
	Country   string    `json:"country"`
	Timestamp time.Time `json:"timestamp"`
	Referrer  string    `json:"referrer"`
}
