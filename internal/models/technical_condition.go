package models

import (
	"mime/multipart"
	"time"
)

type TechnicalCondition struct {
	ID             int        `json:"id"`
	OrganizationID int        `json:"organization_id"`
	Organization   string     `json:"organization_name,omitempty"`
	ObjectID       int        `json:"object_id"`
	ObjectName     string     `json:"object_name,omitempty"`
	ObjectType     string     `json:"object_type,omitempty"`
	CellNumber     int        `json:"cell_number"`   // Номер ячейки (1-12)
	ResourceType   string     `json:"resource_type"` // "electricity" или "water"
	TCType         string     `json:"tc_type"`       // "temporary" или "permanent"
	TCNumber       string     `json:"tc_number"`
	PowerAmount    float64    `json:"power_amount"` // Количество в указанных единицах
	PowerUnit      string     `json:"power_unit"`   // "kw", "mw", "m3h", "m3d"
	IssueDate      time.Time  `json:"issue_date"`
	ExpiryDate     *time.Time `json:"expiry_date,omitempty"`
	Status         string     `json:"status"` // "active", "expired", "cancelled"
	DocumentLink   string     `json:"document_link,omitempty"`
	DocumentFile   string     `json:"document_file,omitempty"` // Путь к сохранённому PDF файлу
	Notes          string     `json:"notes,omitempty"`
	CreatedBy      int        `json:"created_by,omitempty"`
	CreatedByName  string     `json:"created_by_name,omitempty"` // Имя пользователя кто создал
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateTCRequest struct {
	OrganizationID int                   `form:"organization_id" binding:"required"`
	ObjectID       int                   `form:"object_id" binding:"required"`
	CellNumber     int                   `form:"cell_number" binding:"min=0"`
	ResourceType   string                `form:"resource_type" binding:"required,oneof=electricity water"`
	TCType         string                `form:"tc_type" binding:"required,oneof=temporary permanent"`
	TCNumber       string                `form:"tc_number" binding:"required"`
	PowerAmount    float64               `form:"power_amount" binding:"required,min=0.01"`
	PowerUnit      string                `form:"power_unit" binding:"required,oneof=kw mw m3h m3d"`
	IssueDate      time.Time             `form:"issue_date" binding:"required" time_format:"2006-01-02"`
	ExpiryDate     *time.Time            `form:"expiry_date" time_format:"2006-01-02"`
	DocumentLink   string                `form:"document_link"`
	DocumentFile   *multipart.FileHeader `form:"document_file"` // PDF файл (обязателен при создании)
	Notes          string                `form:"notes"`
}

// Для обновления через форму (multipart)
type UpdateTCFormRequest struct {
	OrganizationID int                   `form:"organization_id" binding:"required"`
	ObjectID       int                   `form:"object_id" binding:"required"`
	CellNumber     int                   `form:"cell_number" binding:"required,min=1"`
	ResourceType   string                `form:"resource_type" binding:"required,oneof=electricity water"`
	TCType         string                `form:"tc_type" binding:"required,oneof=temporary permanent"`
	TCNumber       string                `form:"tc_number" binding:"required"`
	PowerAmount    float64               `form:"power_amount" binding:"required,min=0.01"`
	PowerUnit      string                `form:"power_unit" binding:"required,oneof=kw mw m3h m3d"`
	IssueDate      time.Time             `form:"issue_date" binding:"required" time_format:"2006-01-02"`
	ExpiryDate     *time.Time            `form:"expiry_date" time_format:"2006-01-02"`
	DocumentLink   string                `form:"document_link"`
	DocumentFile   *multipart.FileHeader `form:"document_file"` // PDF файл (опционально при обновлении)
	Notes          string                `form:"notes"`
}

// UpdateTCRequest - для обновления ТУ через JSON (может быть частичное обновление)
type UpdateTCRequest struct {
	OrganizationID *int       `json:"organization_id,omitempty"`
	ObjectID       *int       `json:"object_id,omitempty"`
	CellNumber     *int       `json:"cell_number,omitempty" binding:"omitempty,min=1"`
	ResourceType   *string    `json:"resource_type,omitempty" binding:"omitempty,oneof=electricity water"`
	TCType         *string    `json:"tc_type,omitempty" binding:"omitempty,oneof=temporary permanent"`
	TCNumber       *string    `json:"tc_number,omitempty"`
	PowerAmount    *float64   `json:"power_amount,omitempty" binding:"omitempty,min=0.01"`
	PowerUnit      *string    `json:"power_unit,omitempty" binding:"omitempty,oneof=kw mw m3h m3d"`
	IssueDate      *time.Time `json:"issue_date,omitempty"`
	ExpiryDate     *time.Time `json:"expiry_date,omitempty"`
	DocumentLink   *string    `json:"document_link,omitempty"`
	DocumentFile   string     `json:"document_file,omitempty"` // Путь к файлу
	Notes          *string    `json:"notes,omitempty"`
	Status         *string    `json:"status,omitempty" binding:"omitempty,oneof=active expired cancelled"`
}

// TCDetails - расширенная информация о ТУ для страницы просмотра
type TCDetails struct {
	TechnicalCondition
	OrganizationDetails *Organization `json:"organization_details,omitempty"`
	ObjectDetails       *Object       `json:"object_details,omitempty"`
}

// TCFilter - фильтры для запроса списка ТУ
type TCFilter struct {
	ResourceType   string     `json:"resource_type,omitempty"`
	TCType         string     `json:"tc_type,omitempty"`
	Status         string     `json:"status,omitempty"`
	OrganizationID int        `json:"organization_id,omitempty"`
	ObjectID       int        `json:"object_id,omitempty"`
	DateFrom       *time.Time `json:"date_from,omitempty"`
	DateTo         *time.Time `json:"date_to,omitempty"`
	Search         string     `json:"search,omitempty"`
}

// TCStats - статистика по ТУ
type TCStats struct {
	TotalCount       int     `json:"total_count"`
	ActiveCount      int     `json:"active_count"`
	ExpiredCount     int     `json:"expired_count"`
	ElectricityCount int     `json:"electricity_count"`
	WaterCount       int     `json:"water_count"`
	TotalPowerKW     float64 `json:"total_power_kw"`  // Суммарная мощность в кВт
	TotalPowerM3H    float64 `json:"total_power_m3h"` // Суммарная мощность в м³/ч
}

// GetPowerDisplay - возвращает мощность в удобном для отображения формате
func (tc *TechnicalCondition) GetPowerDisplay() (float64, string) {
	switch tc.ResourceType {
	case "electricity":
		switch tc.PowerUnit {
		case "mw":
			return tc.PowerAmount, "МВт"
		case "kw":
			// Если мощность большая, конвертируем в МВт для отображения
			if tc.PowerAmount >= 1000 {
				return tc.PowerAmount / 1000, "МВт"
			}
			return tc.PowerAmount, "кВт"
		}
	case "water":
		switch tc.PowerUnit {
		case "m3h":
			return tc.PowerAmount, "м³/ч"
		case "m3d":
			// Для воды обычно показываем в м³/ч
			if tc.PowerAmount > 0 {
				return tc.PowerAmount, "м³/сут"
			}
		}
	}
	return tc.PowerAmount, tc.PowerUnit
}

// ValidateTCPowerUnit - проверяет соответствие единицы измерения типу ресурса
func ValidateTCPowerUnit(resourceType, powerUnit string) bool {
	switch resourceType {
	case "electricity":
		return powerUnit == "mw" || powerUnit == "kw"
	case "water":
		return powerUnit == "m3h" || powerUnit == "m3d"
	default:
		return false
	}
}

// GetAvailableUnitsForResource - возвращает доступные единицы измерения для типа ресурса
func GetAvailableUnitsForResource(resourceType string) []string {
	switch resourceType {
	case "electricity":
		return []string{"kw", "mw"}
	case "water":
		return []string{"m3h", "m3d"}
	default:
		return []string{}
	}
}

// GetUnitDisplayName - возвращает отображаемое название единицы измерения
func GetUnitDisplayName(unit string) string {
	switch unit {
	case "mw":
		return "МВт"
	case "kw":
		return "кВт"
	case "m3h":
		return "м³/ч"
	case "m3d":
		return "м³/сут"
	default:
		return unit
	}
}

// ConvertToBaseUnit - конвертирует мощность в базовую единицу (кВт для электричества, м³/ч для воды)
func ConvertToBaseUnit(amount float64, unit string) float64 {
	switch unit {
	case "mw":
		return amount * 1000 // МВт -> кВт
	case "kw":
		return amount // кВт -> кВт
	case "m3h":
		return amount // м³/ч -> м³/ч
	case "m3d":
		return amount / 24 // м³/сут -> м³/ч
	default:
		return amount
	}
}

// ConvertFromBaseUnit - конвертирует из базовой единицы в указанную
func ConvertFromBaseUnit(amount float64, targetUnit string) float64 {
	switch targetUnit {
	case "mw":
		return amount / 1000 // кВт -> МВт
	case "kw":
		return amount // кВт -> кВт
	case "m3h":
		return amount // м³/ч -> м³/ч
	case "m3d":
		return amount * 24 // м³/ч -> м³/сут
	default:
		return amount
	}
}

// IsValidStatus - проверяет валидность статуса
func IsValidStatus(status string) bool {
	switch status {
	case "active", "expired", "cancelled":
		return true
	default:
		return false
	}
}

// GetStatusDisplay - возвращает отображаемое название статуса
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

// GetResourceTypeDisplay - возвращает отображаемое название типа ресурса
func GetResourceTypeDisplay(resourceType string) string {
	switch resourceType {
	case "electricity":
		return "Электроснабжение"
	case "water":
		return "Водоснабжение"
	default:
		return resourceType
	}
}

// IsExpired - проверяет, истекло ли ТУ
func (tc *TechnicalCondition) IsExpired() bool {
	if tc.TCType == "permanent" {
		return false // Постоянные ТУ не истекают
	}
	if tc.ExpiryDate == nil {
		return false
	}
	return tc.ExpiryDate.Before(time.Now())
}

// GetDaysUntilExpiry - возвращает количество дней до истечения
func (tc *TechnicalCondition) GetDaysUntilExpiry() int {
	if tc.TCType == "permanent" || tc.ExpiryDate == nil {
		return -1 // Бессрочное
	}
	days := int(time.Until(*tc.ExpiryDate).Hours() / 24)
	if days < 0 {
		return 0 // Уже истекло
	}
	return days
}

// GetStatusWithWarning - возвращает статус с предупреждением о скором истечении
func (tc *TechnicalCondition) GetStatusWithWarning() (string, bool) {
	if tc.Status != "active" {
		return tc.Status, false
	}

	if tc.TCType == "permanent" {
		return "active", false
	}

	daysUntilExpiry := tc.GetDaysUntilExpiry()
	if daysUntilExpiry <= 30 && daysUntilExpiry > 0 {
		return "active", true // Активное, но скоро истекает
	}

	return "active", false
}
