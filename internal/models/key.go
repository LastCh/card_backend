package models

import "time"

type CardKey struct {
	ID        int64     `json:"id"`
	KeyName   string    `json:"key_name"`
	KeyValue  string    `json:"key_value"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
