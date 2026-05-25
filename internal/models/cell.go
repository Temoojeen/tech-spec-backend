package models

import "time"

type Cell struct {
	ID        int       `json:"id"`
	ObjectID  int       `json:"object_id"`
	Name      string    `json:"name"`
	Side      *string   `json:"side,omitempty"` // "high", "low", null для КРУ
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateCellRequest struct {
	Name string  `json:"name" binding:"required"`
	Side *string `json:"side,omitempty" binding:"omitempty,oneof=high low"`
}

type UpdateCellRequest struct {
	Name string  `json:"name" binding:"required"`
	Side *string `json:"side,omitempty" binding:"omitempty,oneof=high low"`
}
