package domain

import (
	"errors"
	"time"
)

var (
	ErrInvalidURL = errors.New("invalid URL")
	ErrNotFound   = errors.New("URL not found")
	ErrCodeTaken  = errors.New("short code already in use")
)

// URL represents a shortened URL.
type URL struct {
	ID          string    `gorm:"primaryKey" json:"id"` // Short code
	OriginalURL string    `gorm:"not null" json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
	Visits      int64     `gorm:"not null;default:0" json:"visits"`
}
