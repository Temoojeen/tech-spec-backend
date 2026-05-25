package models

import "time"

type Object struct {
	ID                    int     `json:"id"`
	Name                  string  `json:"name"`
	Type                  string  `json:"type"` // "substation", "tp", "kru", "vl", "kl"
	ParentID              *int    `json:"parent_id,omitempty"`
	MaxPowerElectricityMW float64 `json:"max_power_electricity_mw,omitempty"`
	MaxPowerElectricityKW float64 `json:"max_power_electricity_kw,omitempty"`
	// ТП: высокая сторона
	VoltageHigh *float64 `json:"voltage_high,omitempty"` // кВ
	PowerHigh   *float64 `json:"power_high,omitempty"`   // МВт
	// ТП: низкая сторона
	VoltageLow *float64 `json:"voltage_low,omitempty"` // кВ
	PowerLow   *float64 `json:"power_low,omitempty"`   // МВт
	// Ячейки (загружаются отдельно)
	Cells       []Cell    `json:"cells,omitempty"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ObjectWithStats struct {
	Object
	AvailableCells int     `json:"available_cells"`
	OccupiedCells  int     `json:"occupied_cells"`
	OccupiedPower  float64 `json:"occupied_power"`
	FreePower      float64 `json:"free_power"`
	FreePowerUnit  string  `json:"free_power_unit"`
}

type ObjectWithPower struct {
	Object
	OccupiedPower float64 `json:"occupied_power"`
	FreePower     float64 `json:"free_power"`
}

type CreateObjectRequest struct {
	Name       string  `json:"name" binding:"required"`
	Type       string  `json:"type" binding:"required,oneof=substation tp kru vl kl"`
	ParentID   *int    `json:"parent_id,omitempty"`
	PowerValue float64 `json:"power_value" binding:"required,min=0.01"`
	PowerUnit  string  `json:"power_unit" binding:"required,oneof=mw kw"`
	// ТП
	VoltageHigh *float64 `json:"voltage_high,omitempty"`
	PowerHigh   *float64 `json:"power_high,omitempty"`
	VoltageLow  *float64 `json:"voltage_low,omitempty"`
	PowerLow    *float64 `json:"power_low,omitempty"`
	// Ячейки
	Cells       []CreateCellRequest `json:"cells,omitempty"`
	Description string              `json:"description,omitempty"`
}

type AddCellsRequest struct {
	Cells []CreateCellRequest `json:"cells" binding:"required,min=1"`
}

type ObjectStats struct {
	ObjectID       int     `json:"object_id"`
	ObjectName     string  `json:"object_name"`
	TotalPower     float64 `json:"total_power"`
	IssuedPower    float64 `json:"issued_power"`
	FreePower      float64 `json:"free_power"`
	UsagePercent   float64 `json:"usage_percent"`
	TotalTC        int     `json:"total_tc"`
	ActiveTC       int     `json:"active_tc"`
	TotalCells     int     `json:"total_cells"`
	OccupiedCells  int     `json:"occupied_cells"`
	AvailableCells int     `json:"available_cells"`
	DisplayUnit    string  `json:"display_unit"`
}

func (o *Object) GetDisplayPower() (float64, string) {
	if o.MaxPowerElectricityMW >= 1 {
		return o.MaxPowerElectricityMW, "МВт"
	}
	return o.MaxPowerElectricityKW, "кВт"
}

func (o *Object) GetPowerInUnit(unit string) float64 {
	switch unit {
	case "mw":
		return o.MaxPowerElectricityMW
	case "kw":
		return o.MaxPowerElectricityKW
	default:
		return 0
	}
}

func (o *Object) GetTotalPowerKW() float64 {
	return o.MaxPowerElectricityKW
}

func (r *CreateObjectRequest) NormalizePower() (mw, kw float64) {
	switch r.PowerUnit {
	case "mw":
		mw = r.PowerValue
		kw = r.PowerValue * 1000
	case "kw":
		mw = r.PowerValue / 1000
		kw = r.PowerValue
	}
	return
}

func ValidatePowerUnit(powerUnit string) bool {
	return powerUnit == "mw" || powerUnit == "kw"
}

func GetAvailableUnits() []string {
	return []string{"mw", "kw"}
}

func ConvertPower(value float64, fromUnit, toUnit string) float64 {
	var baseValue float64

	switch fromUnit {
	case "mw":
		baseValue = value * 1000
	case "kw":
		baseValue = value
	}

	switch toUnit {
	case "mw":
		return baseValue / 1000
	case "kw":
		return baseValue
	default:
		return value
	}
}
