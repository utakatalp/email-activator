package models

import "time"

type Verification struct {
	ID        int       `json:"id"`
	ClientID  int       `json:"client_id"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Verified  bool      `json:"verified"`
}
