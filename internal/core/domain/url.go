package domain

import "time"

// URL represents a shortened URL.
type URL struct {
	ID          string    `gorm:"primaryKey" json:"id"` // Short code
	OriginalURL string    `gorm:"not null" json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
	Visits      int64     `json:"visits"`
}

// Stats holds analytics data.
type Stats struct {
	TotalVisits int64 `json:"total_visits"`
}
