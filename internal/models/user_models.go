package models

import (
	"time"
)

type UserResponse struct {
	ID string `json:"id"`
}

type UsersListResponse struct {
	Users      []User `json:"users"`
	TotalCount int    `json:"total_count"`
}

// User представляет пользователя в системе
type User struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// Conditions для фильтрации списка пользователей
type Conditions struct {
	Limit  int
	Offset int
}

// Для определения количества пользователей
type UsersWithCount struct {
	Users      []User
	TotalCount int
}
