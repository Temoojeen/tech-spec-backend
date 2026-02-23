package models

import "time"

type Object struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`         // "substation", "tp", "kru"
	MaxPowerMW  float64   `json:"max_power_mw"` // Максимальная мощность в МВт
	MaxPowerKW  float64   `json:"max_power_kw"` // Максимальная мощность в кВт
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateObjectRequest struct {
	Name        string  `json:"name" binding:"required"`
	Type        string  `json:"type" binding:"required,oneof=substation tp kru"`
	MaxPowerMW  float64 `json:"max_power_mw"`
	MaxPowerKW  float64 `json:"max_power_kw"`
	Description string  `json:"description,omitempty"`
}

// Для конвертации: если указана мощность в МВт, конвертируем в кВт и наоборот
func (r *CreateObjectRequest) NormalizePower() {
	if r.MaxPowerMW > 0 && r.MaxPowerKW == 0 {
		r.MaxPowerKW = r.MaxPowerMW * 1000
	}
	if r.MaxPowerKW > 0 && r.MaxPowerMW == 0 {
		r.MaxPowerMW = r.MaxPowerKW / 1000
	}
}
