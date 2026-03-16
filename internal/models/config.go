package models

import "time"

// SystemConfig - глобальные настройки системы
type SystemConfig struct {
	ID              int       `json:"id"`
	TotalPowerMW    float64   `json:"total_power_mw"`    // Общая мощность компании в МВт
	TotalPowerKW    float64   `json:"total_power_kw"`    // Общая мощность компании в кВт
	ReservedPowerMW float64   `json:"reserved_power_mw"` // Зарезервированная мощность
	ReservedPowerKW float64   `json:"reserved_power_kw"` // Зарезервированная мощность в кВт
	UpdatedAt       time.Time `json:"updated_at"`
}

// UpdatePowerRequest - запрос на обновление мощности подстанции
type UpdateSubstationPowerRequest struct {
	SubstationID int     `json:"substation_id" binding:"required"`
	NewPowerMW   float64 `json:"new_power_mw" binding:"required,min=0"`
}

// SystemStats - статистика по системе
type SystemStats struct {
	TotalPowerMW     float64 `json:"total_power_mw"`     // Общая мощность компании
	AllocatedPowerMW float64 `json:"allocated_power_mw"` // Распределенная по подстанциям мощность
	FreePowerMW      float64 `json:"free_power_mw"`      // Свободная мощность
	Substations      int     `json:"substations"`        // Количество подстанций
	TotalObjects     int     `json:"total_objects"`      // Всего объектов
	TotalActiveTC    int     `json:"total_active_tc"`    // Всего активных ТУ
}
