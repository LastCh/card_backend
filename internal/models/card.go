package models

import "time"

type Card struct {
	ID         int64     `json:"id"`
	CardNumber string    `json:"card_number"`
	Balance    float64   `json:"balance"`
	IsBlocked  bool      `json:"is_blocked"`
	OwnerName  string    `json:"owner_name"`
	KeyID      int64     `json:"key_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
