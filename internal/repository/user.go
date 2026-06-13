package repository

import (
	"errors"

	"github.com/tarun-pratap-singh-123/myapi/internal/models"
	"gorm.io/gorm"
)

// Sentinel errors — returned by the repository and checked by the service layer.
// Using sentinel errors lets the service decide the HTTP status code,
// keeping HTTP concerns out of the database layer.
var (
	ErrNotFound      = errors.New("record not found")
	ErrEmailTaken    = errors.New("email already in use")
	ErrInvalidID     = errors.New("invalid id")
)

// UserRepository defines the interface for all user DB operations.
// Using an interface means you can swap the real DB for a mock in tests
// without changing any service or handler code.
type UserRepository interface {
	Create(user *models.User) error
	GetByID(id uint) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	GetAll(page, pageSize int) ([]models.User, int64, error)
	Update(user *models.User) error
	Delete(id uint) error
}

// userRepository is the concrete implementation backed by PostgreSQL via GORM.
// It is unexported — callers only see the UserRepository interface.
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new repository. Called once at startup and
// the result is passed down to the service layer (dependency injection).
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// Create inserts a new user row into the "users" table.
// GORM fills in user.ID, user.CreatedAt, user.UpdatedAt after the insert.
func (r *userRepository) Create(user *models.User) error {
	result := r.db.Create(user)
	if result.Error != nil {
		// Check for PostgreSQL unique constraint violation (error code 23505).
		// This happens when another user with the same email already exists.
		if isUniqueConstraintError(result.Error) {
			return ErrEmailTaken
		}
		return result.Error
	}
	return nil
}

// GetByID fetches a single user by primary key.
// GORM automatically adds "WHERE id = ? AND deleted_at IS NULL" because of soft deletes.
func (r *userRepository) GetByID(id uint) (*models.User, error) {
	var user models.User

	// .First() fetches one record ordered by primary key.
	// If no row is found, GORM returns gorm.ErrRecordNotFound.
	result := r.db.First(&user, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, result.Error
	}

	return &user, nil
}

// GetByEmail fetches a user by their email address.
// Used during login to find the account to verify the password against.
func (r *userRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User

	// .Where() adds a WHERE clause. ? is a placeholder — GORM uses
	// parameterized queries automatically, preventing SQL injection.
	result := r.db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, result.Error
	}

	return &user, nil
}

// GetAll returns a paginated list of all users (not soft-deleted).
// page starts at 1. pageSize is how many rows per page.
// Also returns the total count (for frontend pagination controls).
func (r *userRepository) GetAll(page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	// Count total matching rows first (without pagination).
	// This runs: SELECT COUNT(*) FROM users WHERE deleted_at IS NULL
	if err := r.db.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Calculate offset: page 1 = offset 0, page 2 = offset pageSize, etc.
	offset := (page - 1) * pageSize

	// Fetch the actual page of rows.
	// .Order() ensures consistent results — without ORDER BY, the DB can
	// return rows in any order, making pagination unreliable.
	result := r.db.
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&users)

	if result.Error != nil {
		return nil, 0, result.Error
	}

	return users, total, nil
}

// Update saves changes to an existing user.
// .Save() updates ALL fields (including zero values).
// Use .Updates() with a map if you only want to update non-zero fields.
func (r *userRepository) Update(user *models.User) error {
	result := r.db.Save(user)
	if result.Error != nil {
		if isUniqueConstraintError(result.Error) {
			return ErrEmailTaken
		}
		return result.Error
	}
	return nil
}

// Delete performs a soft delete — sets deleted_at to the current timestamp.
// The row stays in the DB but GORM filters it out of all future queries.
// Use r.db.Unscoped().Delete() if you want a hard (permanent) delete.
func (r *userRepository) Delete(id uint) error {
	result := r.db.Delete(&models.User{}, id)
	if result.Error != nil {
		return result.Error
	}
	// RowsAffected = 0 means no row with that ID existed.
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// isUniqueConstraintError checks if a GORM error is a PostgreSQL
// unique constraint violation (SQLSTATE 23505).
func isUniqueConstraintError(err error) bool {
	return err != nil && len(err.Error()) > 0 &&
		contains(err.Error(), "23505") || contains(err.Error(), "unique constraint")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr || len(substr) == 0 ||
			(len(s) > 0 && len(substr) > 0 &&
				func() bool {
					for i := 0; i <= len(s)-len(substr); i++ {
						if s[i:i+len(substr)] == substr {
							return true
						}
					}
					return false
				}()))
}
