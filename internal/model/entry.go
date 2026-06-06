package model

import "time"

// Entry represents a single password record.
type Entry struct {
	ID        string    `json:"id"`
	SiteName  string    `json:"site_name"`
	URL       string    `json:"url"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
