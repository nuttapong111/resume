package domain

import "time"

// Admin is the single owner of the site.
type Admin struct {
	Email        string
	PasswordHash string
}

type Session struct {
	TokenHash string
	ExpiresAt time.Time
}
