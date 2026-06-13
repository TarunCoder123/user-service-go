package models

import (
	"time"
)

// User is the core domain model.
// GORM reads the struct tags to map fields to DB columns.
// JSON tags control what the API sends/receives.
type User struct {
	// gorm.Model gives you: ID (uint, primary key, auto-increment),
	// CreatedAt, UpdatedAt, DeletedAt (soft delete — rows are never truly deleted,
	// just have DeletedAt set. GORM automatically filters them out on queries.)
	ID        uint           `gorm:"primaryKey;autoIncrement"  json:"id"`
	CreatedAt time.Time      `                                  json:"created_at"`
	UpdatedAt time.Time      `                                  json:"updated_at"`
	DeletedAt *time.Time     `gorm:"index"                      json:"deleted_at,omitempty"`

	// uniqueIndex creates a UNIQUE constraint in PostgreSQL.
	// not null enforced by the binding:"required" tag in the request structs.
	Name     string `gorm:"not null"               json:"name"`
	Email    string `gorm:"uniqueIndex;not null"   json:"email"`

	// json:"-" means this field is NEVER included in JSON output.
	// Critical for passwords — you never want to send the hash to clients.
	Password string `gorm:"not null"               json:"-"`

	Age  int    `gorm:"default:0"              json:"age"`
	Role string `gorm:"default:'user'"         json:"role"`
}

// TableName tells GORM to use "users" instead of the default "users" (it would
// already guess this, but explicit is better than implicit in production).
func (User) TableName() string {
	return "users"
}

// ─── Request / Response shapes ───────────────────────────────────────────────
// These are separate from the User model so you control exactly what
// each endpoint accepts and returns. Never bind directly to your DB model —
// clients could inject fields like "role":"admin".

// CreateUserRequest is the body expected by POST /users.
// binding tags are validated by Gin's ShouldBindJSON automatically.
type CreateUserRequest struct {
	Name     string `json:"name"     binding:"required,min=2,max=100"`
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Age      int    `json:"age"      binding:"min=0,max=150"`
}

// UpdateUserRequest is the body expected by PUT /users/:id.
// All fields optional (no "required" tag) so clients can do partial updates.
type UpdateUserRequest struct {
	Name  string `json:"name"  binding:"omitempty,min=2,max=100"`
	Email string `json:"email" binding:"omitempty,email"`
	Age   int    `json:"age"   binding:"omitempty,min=0,max=150"`
}

// LoginRequest is the body expected by POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse is what POST /auth/login returns on success.
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// UserListResponse wraps a list of users with pagination metadata.
type UserListResponse struct {
	Data       []User `json:"data"`
	Total      int64  `json:"total"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	TotalPages int    `json:"total_pages"`
}
