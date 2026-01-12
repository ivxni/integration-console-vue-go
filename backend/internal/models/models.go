package models

import "time"

type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"` // never expose password in json
	CreatedAt time.Time `json:"created_at"`
}

type Integration struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"` // webhook, api_key, oauth
	Endpoint    string    `json:"endpoint"`
	APIKey      string    `json:"api_key,omitempty"`
	Status      string    `json:"status"` // active, inactive, error
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Stats struct {
	TotalIntegrations  int `json:"total_integrations"`
	ActiveIntegrations int `json:"active_integrations"`
	ErrorIntegrations  int `json:"error_integrations"`
	TotalRequests      int `json:"total_requests"`
}

// request/response types

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CreateIntegrationRequest struct {
	Name        string `json:"name" binding:"required"`
	Type        string `json:"type" binding:"required"`
	Endpoint    string `json:"endpoint" binding:"required"`
	APIKey      string `json:"api_key"`
	Description string `json:"description"`
}

type UpdateIntegrationRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Endpoint    string `json:"endpoint"`
	APIKey      string `json:"api_key"`
	Status      string `json:"status"`
	Description string `json:"description"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
