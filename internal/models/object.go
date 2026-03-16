package models

import "time"

type Object struct {
	ID                    int       `json:"id"`
	Name                  string    `json:"name"`
	Type                  string    `json:"type"`                // "substation", "tp", "kru"
	ResourceType          string    `json:"resource_type"`       // "electricity" или "water"
	ParentID              *int      `json:"parent_id,omitempty"` // ID подстанции для ТП/КРУ
	MaxPowerElectricityMW float64   `json:"max_power_electricity_mw,omitempty"`
	MaxPowerElectricityKW float64   `json:"max_power_electricity_kw,omitempty"`
	MaxPowerWaterM3H      float64   `json:"max_power_water_m3h,omitempty"`
	MaxPowerWaterM3D      float64   `json:"max_power_water_m3d,omitempty"`
	TotalCells            int       `json:"total_cells"` // Общее количество ячеек (для ТП/КРУ)
	Description           string    `json:"description,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

// ObjectWithStats - объект со статистикой (для отображения в списке)
type ObjectWithStats struct {
	Object
	AvailableCells int     `json:"available_cells"` // Свободные ячейки
	OccupiedCells  int     `json:"occupied_cells"`  // Занятые ячейки
	OccupiedPower  float64 `json:"occupied_power"`  // Занятая мощность в кВт
	FreePower      float64 `json:"free_power"`      // Свободная мощность в кВт
	FreePowerUnit  string  `json:"free_power_unit"` // Единица измерения свободной мощности
}

// ObjectWithPower - объект с информацией о занятой мощности
type ObjectWithPower struct {
	Object
	OccupiedPower float64 `json:"occupied_power"` // Занятая мощность в кВт
	FreePower     float64 `json:"free_power"`     // Свободная мощность в кВт
}

type CreateObjectRequest struct {
	Name         string  `json:"name" binding:"required"`
	Type         string  `json:"type" binding:"required,oneof=substation tp kru"`
	ResourceType string  `json:"resource_type" binding:"required,oneof=electricity water"`
	ParentID     *int    `json:"parent_id,omitempty"` // Для ТП/КРУ указываем ID подстанции
	PowerValue   float64 `json:"power_value" binding:"required,min=0.01"`
	PowerUnit    string  `json:"power_unit" binding:"required,oneof=mw kw m3h m3d"`
	TotalCells   int     `json:"total_cells" binding:"min=0"` // Для ТП/КРУ указываем количество ячеек
	Description  string  `json:"description,omitempty"`
}

// AddCellsRequest - запрос на добавление ячеек
type AddCellsRequest struct {
	AdditionalCells int `json:"additional_cells" binding:"required,min=1"`
}

// ObjectStats - статистика по объекту (загруженность)
type ObjectStats struct {
	ObjectID       int     `json:"object_id"`
	ObjectName     string  `json:"object_name"`
	ResourceType   string  `json:"resource_type"`
	TotalPower     float64 `json:"total_power"`     // Общая мощность объекта в кВт
	IssuedPower    float64 `json:"issued_power"`    // Выданная мощность в кВт
	FreePower      float64 `json:"free_power"`      // Свободная мощность в кВт
	UsagePercent   float64 `json:"usage_percent"`   // Процент загрузки
	TotalTC        int     `json:"total_tc"`        // Всего ТУ
	ActiveTC       int     `json:"active_tc"`       // Активных ТУ
	TotalCells     int     `json:"total_cells"`     // Всего ячеек (для ТП/КРУ)
	OccupiedCells  int     `json:"occupied_cells"`  // Занятых ячеек
	AvailableCells int     `json:"available_cells"` // Свободных ячеек
	DisplayUnit    string  `json:"display_unit"`    // Единица для отображения
}

// GetDisplayPower - возвращает мощность в удобном для отображения формате
func (o *Object) GetDisplayPower() (float64, string) {
	switch o.ResourceType {
	case "electricity":
		// Если мощность больше или равна 1 МВт, показываем в МВт, иначе в кВт
		if o.MaxPowerElectricityMW >= 1 {
			return o.MaxPowerElectricityMW, "МВт"
		}
		return o.MaxPowerElectricityKW, "кВт"
	case "water":
		// Для воды показываем в м³/ч (более привычная единица)
		if o.MaxPowerWaterM3H > 0 {
			return o.MaxPowerWaterM3H, "м³/ч"
		}
		return o.MaxPowerWaterM3D, "м³/сут"
	default:
		return 0, ""
	}
}

// GetPowerInUnit - возвращает мощность в указанной единице измерения
func (o *Object) GetPowerInUnit(unit string) float64 {
	switch unit {
	case "mw":
		return o.MaxPowerElectricityMW
	case "kw":
		return o.MaxPowerElectricityKW
	case "m3h":
		return o.MaxPowerWaterM3H
	case "m3d":
		return o.MaxPowerWaterM3D
	default:
		return 0
	}
}

// NormalizePower - преобразует мощность в соответствии с выбранным типом ресурса
func (r *CreateObjectRequest) NormalizePower() (mw, kw, m3h, m3d float64) {
	switch r.ResourceType {
	case "electricity":
		switch r.PowerUnit {
		case "mw":
			mw = r.PowerValue
			kw = r.PowerValue * 1000
		case "kw":
			mw = r.PowerValue / 1000
			kw = r.PowerValue
		}
	case "water":
		switch r.PowerUnit {
		case "m3h":
			m3h = r.PowerValue
			m3d = r.PowerValue * 24
		case "m3d":
			m3h = r.PowerValue / 24
			m3d = r.PowerValue
		}
	}
	return
}

// ValidatePowerUnit - проверяет соответствие единицы измерения типу ресурса
func ValidatePowerUnit(resourceType, powerUnit string) bool {
	switch resourceType {
	case "electricity":
		return powerUnit == "mw" || powerUnit == "kw"
	case "water":
		return powerUnit == "m3h" || powerUnit == "m3d"
	default:
		return false
	}
}

// GetAvailableUnits - возвращает доступные единицы измерения для типа ресурса
func GetAvailableUnits(resourceType string) []string {
	switch resourceType {
	case "electricity":
		return []string{"mw", "kw"}
	case "water":
		return []string{"m3h", "m3d"}
	default:
		return []string{}
	}
}

// ConvertPower - конвертирует мощность из одной единицы в другую
func ConvertPower(value float64, fromUnit, toUnit string) float64 {
	// Сначала конвертируем в базовую единицу (кВт для электричества, м³/ч для воды)
	var baseValue float64

	switch fromUnit {
	case "mw":
		baseValue = value * 1000 // МВт -> кВт
	case "kw":
		baseValue = value // кВт -> кВт
	case "m3h":
		baseValue = value // м³/ч -> м³/ч
	case "m3d":
		baseValue = value / 24 // м³/сут -> м³/ч
	}

	// Конвертируем из базовой в целевую единицу
	switch toUnit {
	case "mw":
		return baseValue / 1000
	case "kw":
		return baseValue
	case "m3h":
		return baseValue
	case "m3d":
		return baseValue * 24
	default:
		return value
	}
}
