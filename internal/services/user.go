package services

import (
	"errors"
	"fmt"

	"github.com/tarun-pratap-singh-123/myapi/internal/models"
	"github.com/tarun-pratap-singh-123/myapi/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// Sentinel errors from the service layer.
// Handlers check these to decide which HTTP status code to return.
var (
	ErrNotFound        = errors.New("user not found")
	ErrEmailTaken      = errors.New("email already in use")
	ErrInvalidPassword = errors.New("invalid email or password")
	ErrUnauthorized    = errors.New("unauthorized")
)

// UserService defines all bussines operations on users.
// The handler layer depends only on this interface, not the concrete struct.
type UserService interface {
	Create(req *models.CreateUserRequest) (*models.User, error)
	GetByID(id uint)(*models.User,error)
}

type userService struct {
	repo      repository.UserRepository
	jwtSecret string
	jwtExpiry int // hours
}

// NewUserService creates a new service. Called once at startup.
// jwtSecret and jwtExpiry come from config so they're never hardcoded.

func NewUserService(repo repository.UserRepository, jwtSecret string, jwtExpiry int) UserService {
	return &userService{
		repo:      repo,
		jwtSecret: jwtSecret,
		jwtExpiry: jwtExpiry,
	}
}

// Create validates the request, hashes the password, then saves to DB.
// This is where business rules live - the handler just calls this.
func (s *userService) Create(req *models.CreateUserRequest) (*models.User, error) {
	// Hash the password with bcrypt. Cost 12 is the recommended default -
	// higher = more secure but slower. Never store plain-text passwords.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		Age:      req.Age,
		Role:     "user", //default role - never let clients set this
	}

	if err := s.repo.Create(user); err != nil {
		// Translate repository errors to service errors.
		// This keeps HTTP status logic in the handler, not the DB layer.
		if errors.Is(err, repository.ErrEmailTaken) {
			return nil, ErrEmailTaken
		}
		return nil, fmt.Errorf("Creating user: %w", err)
	}

	return user, nil
}

// GetBYId validates the request and id and then request the DB to get the user info
// GetByID fetches a single user. Translates repo errors to service errors.
func (s *userService) GetByID(id uint) (*models.User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("getting user %d: %w", id, err)
	}
	return user, nil
}

// config -> models -> repo -> service -> handlers
