package models

import (
	"mime/multipart"
	"time"
)

type TechnicalCondition struct {
	ID               int        `json:"id"`
	OrganizationID   int        `json:"organization_id"`
	Organization     string     `json:"organization_name,omitempty"`
	ObjectID         int        `json:"object_id"`
	ObjectName       string     `json:"object_name,omitempty"`
	ObjectType       string     `json:"object_type,omitempty"`
	CellID           *int       `json:"cell_id,omitempty"`
	CellName         string     `json:"cell_name,omitempty"`
	TCType           string     `json:"tc_type"`
	TCNumber         string     `json:"tc_number"`
	PowerAmount      float64    `json:"power_amount"`
	PowerUnit        string     `json:"power_unit"`
	IssueDate        time.Time  `json:"issue_date"`
	ExpiryDate       *time.Time `json:"expiry_date,omitempty"`
	Status           string     `json:"status"`
	DocumentFile     string     `json:"document_file,omitempty"`      // base64 PDF
	DocumentFileName string     `json:"document_file_name,omitempty"` // оригинальное имя файла
	DocumentLink     string     `json:"document_link,omitempty"`
	Notes            string     `json:"notes,omitempty"`
	CreatedBy        int        `json:"created_by,omitempty"`
	CreatedByName    string     `json:"created_by_name,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type CreateTCRequest struct {
	OrganizationID int                   `form:"organization_id" binding:"required"`
	ObjectID       int                   `form:"object_id" binding:"required"`
	CellID         *int                  `form:"cell_id"`
	TCType         string                `form:"tc_type" binding:"required,oneof=temporary permanent"`
	TCNumber       string                `form:"tc_number" binding:"required"`
	PowerAmount    float64               `form:"power_amount" binding:"required,min=0.01"`
	PowerUnit      string                `form:"power_unit" binding:"required,oneof=kw mw"`
	IssueDate      time.Time             `form:"issue_date" binding:"required" time_format:"2006-01-02"`
	ExpiryDate     *time.Time            `form:"expiry_date" time_format:"2006-01-02"`
	DocumentLink   string                `form:"document_link"`
	DocumentFile   *multipart.FileHeader `form:"document_file"`
	Notes          string                `form:"notes"`
}

type UpdateTCFormRequest struct {
	OrganizationID int                   `form:"organization_id" binding:"required"`
	ObjectID       int                   `form:"object_id" binding:"required"`
	CellID         *int                  `form:"cell_id"`
	TCType         string                `form:"tc_type" binding:"required,oneof=temporary permanent"`
	TCNumber       string                `form:"tc_number" binding:"required"`
	PowerAmount    float64               `form:"power_amount" binding:"required,min=0.01"`
	PowerUnit      string                `form:"power_unit" binding:"required,oneof=kw mw"`
	IssueDate      time.Time             `form:"issue_date" binding:"required" time_format:"2006-01-02"`
	ExpiryDate     *time.Time            `form:"expiry_date" time_format:"2006-01-02"`
	DocumentLink   string                `form:"document_link"`
	DocumentFile   *multipart.FileHeader `form:"document_file"`
	Notes          string                `form:"notes"`
}

type UpdateTCRequest struct {
	OrganizationID *int       `json:"organization_id,omitempty"`
	ObjectID       *int       `json:"object_id,omitempty"`
	CellID         *int       `json:"cell_id,omitempty"`
	TCType         *string    `json:"tc_type,omitempty" binding:"omitempty,oneof=temporary permanent"`
	TCNumber       *string    `json:"tc_number,omitempty"`
	PowerAmount    *float64   `json:"power_amount,omitempty" binding:"omitempty,min=0.01"`
	PowerUnit      *string    `json:"power_unit,omitempty" binding:"omitempty,oneof=kw mw"`
	IssueDate      *time.Time `json:"issue_date,omitempty"`
	ExpiryDate     *time.Time `json:"expiry_date,omitempty"`
	DocumentLink   *string    `json:"document_link,omitempty"`
	DocumentFile   string     `json:"document_file,omitempty"`
	Notes          *string    `json:"notes,omitempty"`
	Status         *string    `json:"status,omitempty" binding:"omitempty,oneof=active expired cancelled"`
}

type TCDetails struct {
	TechnicalCondition
	OrganizationDetails *Organization `json:"organization_details,omitempty"`
	ObjectDetails       *Object       `json:"object_details,omitempty"`
}

type TCFilter struct {
	TCType         string     `json:"tc_type,omitempty"`
	Status         string     `json:"status,omitempty"`
	OrganizationID int        `json:"organization_id,omitempty"`
	ObjectID       int        `json:"object_id,omitempty"`
	DateFrom       *time.Time `json:"date_from,omitempty"`
	DateTo         *time.Time `json:"date_to,omitempty"`
	Search         string     `json:"search,omitempty"`
}

type TCStats struct {
	TotalCount   int     `json:"total_count"`
	ActiveCount  int     `json:"active_count"`
	ExpiredCount int     `json:"expired_count"`
	TotalPowerKW float64 `json:"total_power_kw"`
}

func (tc *TechnicalCondition) GetPowerDisplay() (float64, string) {
	switch tc.PowerUnit {
	case "mw":
		return tc.PowerAmount, "МВт"
	case "kw":
		if tc.PowerAmount >= 1000 {
			return tc.PowerAmount / 1000, "МВт"
		}
		return tc.PowerAmount, "кВт"
	}
	return tc.PowerAmount, tc.PowerUnit
}

func ValidateTCPowerUnit(powerUnit string) bool {
	return powerUnit == "mw" || powerUnit == "kw"
}

func GetAvailableUnitsForTC() []string {
	return []string{"kw", "mw"}
}

func GetUnitDisplayName(unit string) string {
	switch unit {
	case "mw":
		return "МВт"
	case "kw":
		return "кВт"
	default:
		return unit
	}
}

func ConvertToBaseUnit(amount float64, unit string) float64 {
	switch unit {
	case "mw":
		return amount * 1000
	case "kw":
		return amount
	default:
		return amount
	}
}

func ConvertFromBaseUnit(amount float64, targetUnit string) float64 {
	switch targetUnit {
	case "mw":
		return amount / 1000
	case "kw":
		return amount
	default:
		return amount
	}
}

func IsValidStatus(status string) bool {
	switch status {
	case "active", "expired", "cancelled":
		return true
	default:
		return false
	}
}

func GetStatusDisplay(status string) string {
	switch status {
	case "active":
		return "Активный"
	case "expired":
		return "Истекший"
	case "cancelled":
		return "Отмененный"
	default:
		return status
	}
}

func (tc *TechnicalCondition) IsExpired() bool {
	if tc.TCType == "permanent" {
		return false
	}
	if tc.ExpiryDate == nil {
		return false
	}
	return tc.ExpiryDate.Before(time.Now())
}

func (tc *TechnicalCondition) GetDaysUntilExpiry() int {
	if tc.TCType == "permanent" || tc.ExpiryDate == nil {
		return -1
	}
	days := int(time.Until(*tc.ExpiryDate).Hours() / 24)
	if days < 0 {
		return 0
	}
	return days
}

func (tc *TechnicalCondition) GetStatusWithWarning() (string, bool) {
	if tc.Status != "active" {
		return tc.Status, false
	}

	if tc.TCType == "permanent" {
		return "active", false
	}

	daysUntilExpiry := tc.GetDaysUntilExpiry()
	if daysUntilExpiry <= 30 && daysUntilExpiry > 0 {
		return "active", true
	}

	return "active", false
}
