package models

import "time"

type Client struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	APIKey      string    `json:"api_key"`
	CallbackURL string    `json:"callback_url"`
	CreatedAt   time.Time `json:"created_at"`
}
