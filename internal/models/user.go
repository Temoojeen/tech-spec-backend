package models

import (
	"time"
)

// User - модель пользователя (как interface в TS)
type User struct {
	ID               int       `json:"id"`
	Username         string    `json:"username"`
	PasswordHash     string    `json:"-"` // Не показываем в JSON
	Email            string    `json:"email"`
	Role             string    `json:"role"` // "admin" или "user"
	OrganizationName string    `json:"organization_name,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// LoginRequest - что приходит при логине
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// CreateUserRequest - для создания пользователя
type CreateUserRequest struct {
	Username         string `json:"username" binding:"required"`
	Password         string `json:"password" binding:"required,min=6"`
	Email            string `json:"email" binding:"required,email"`
	Role             string `json:"role" binding:"required,oneof=admin user"`
	OrganizationName string `json:"organization_name"`
}

// UpdateUserRequest - структура для обновления пользователя (пароль опционально)
type UpdateUserRequest struct {
	Username         string `json:"username" binding:"required"`
	Email            string `json:"email" binding:"required,email"`
	Password         string `json:"password,omitempty"` // omitempty - поле может отсутствовать
	Role             string `json:"role" binding:"required,oneof=admin user"`
	OrganizationName string `json:"organization_name"`
}
