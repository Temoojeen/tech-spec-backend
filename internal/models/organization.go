package models

import "time"

type Organization struct {
	ID            int       `json:"id"`
	Name          string    `json:"name"`
	BIN           string    `json:"bin,omitempty"`
	Address       string    `json:"address,omitempty"`
	ContactPerson string    `json:"contact_person,omitempty"`
	ContactPhone  string    `json:"contact_phone,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateOrganizationRequest struct {
	Name          string `json:"name" binding:"required"`
	BIN           string `json:"bin"`
	Address       string `json:"address"`
	ContactPerson string `json:"contact_person"`
	ContactPhone  string `json:"contact_phone"`
}
