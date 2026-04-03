package models

import "time"

type Terminal struct {
	ID                  int64     `json:"id"`
	SerialNumber        string    `json:"serial_number"`
	Name                string    `json:"name"`
	InstallationAddress string    `json:"installation_address"`
	Description         string    `json:"description"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}
