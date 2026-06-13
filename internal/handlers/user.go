package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tarun-pratap-singh-123/myapi/internal/models"
	"github.com/tarun-pratap-singh-123/myapi/internal/services"
)

// UserHandler holds the service dependency.
// Handlers such touch the DB directly - they call the service.
type UserHandler struct {
	service services.UserService
}

// NewUserHandler creates a handler. Called once at startup.
func NewUserHandler(service services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	user, err := h.service.GetByID(id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"errror": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// CreateUser handles POST /api/v1/users
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req models.CreateUserRequest

	// ShouldBindJSON parses the JSON body AND runs validation tags.
	// If required fields are missing or invalid, it returns an error
	// with a descriptive message - no manual validation code needed.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.Create(&req)
	if err != nil {
		if errors.Is(err, services.ErrEmailTaken) {
			// 409 Conflict = resource already exists with the unique field.
			c.JSON(http.StatusConflict, gin.H{"error": "email already in use"})
			return
		}
	}

	// 201 Created = resource was successfully created.
	c.JSON(http.StatusCreated, user)
}

// ─── helpers ─────────────────────────────────────────────────────────────────

// parseID extracts the :id route param and converts it from string to uint.
// Centralized here to avoid repeating the same 4 lines in every handler.
func parseID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
