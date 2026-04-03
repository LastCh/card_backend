package models

import "time"

type Transaction struct {
	ID         int64     `json:"id"`
	Amount     float64   `json:"amount"`
	CardID     int64     `json:"card_id"`
	TerminalID int64     `json:"terminal_id"`
	Authorized bool      `json:"authorized"`
	CreatedAt  time.Time `json:"created_at"`
}
