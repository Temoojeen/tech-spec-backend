package models

import "time"

type TechnicalCondition struct {
	ID             int        `json:"id"`
	OrganizationID int        `json:"organization_id"`
	Organization   string     `json:"organization_name,omitempty"`
	ObjectID       int        `json:"object_id"`             // Добавлено
	ObjectName     string     `json:"object_name,omitempty"` // Добавлено
	TCType         string     `json:"tc_type"`
	ResourceType   string     `json:"resource_type"`
	TCNumber       string     `json:"tc_number"`
	PowerAmount    float64    `json:"power_amount"`
	IssueDate      time.Time  `json:"issue_date"`
	ExpiryDate     *time.Time `json:"expiry_date,omitempty"`
	Status         string     `json:"status"`
	DocumentLink   string     `json:"document_link,omitempty"`
	Notes          string     `json:"notes,omitempty"`
	CreatedBy      int        `json:"created_by,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateTCRequest struct {
	OrganizationID int        `json:"organization_id" binding:"required"`
	ObjectID       int        `json:"object_id" binding:"required"` // Добавлено
	TCType         string     `json:"tc_type" binding:"required,oneof=temporary permanent"`
	ResourceType   string     `json:"resource_type" binding:"required,oneof=electricity water"`
	TCNumber       string     `json:"tc_number" binding:"required"`
	PowerAmount    float64    `json:"power_amount" binding:"required"`
	IssueDate      time.Time  `json:"issue_date" binding:"required"`
	ExpiryDate     *time.Time `json:"expiry_date"`
	DocumentLink   string     `json:"document_link"`
	Notes          string     `json:"notes"`
}
