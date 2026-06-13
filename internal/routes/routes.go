package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/tarun-pratap-singh-123/myapi/internal/handlers"
	"github.com/tarun-pratap-singh-123/myapi/internal/middleware"
)

// Setup registers all routes on the Gin engine.
// It receives the hander (which already has the service injected)
// and JWT secret (for the auth middleware)
//
// Having all routes in one file means you can see the full API surface
// at a glance without digging through handler files.
func Setup(r *gin.Engine, userHandler *handlers.UserHandler, jwtSecret string) {
	// ------- Health check -----------------
	// No auth, no versionging - just a qucik liveness probe.
	// Used by Docker,Kubernetes, and load balancers to check if the app is up.
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1 group ----------------------------------
	// All roputes are versioned under /api/v1.
	// When you need breaking changes, add /api/v2  without touching v1.
	v1 := r.Group("/api/v1")

	// --Public routes (no auth required) ----------------------------
	auth := v1.Group("/auth")
	{
		// POST  /api/v1/auth/login  -  return a JWT token

		// POST /api/v1/auth/register - creates account + returns token
		// (We reuse CreateUser here - it's the same logic)
		auth.POST("/register", userHandler.CreateUser)
	}

	// Protected routes (JWT required) ---------------------------
	// middleware.Auth(jwtSecret) runs before every handler in this group.
	// If the token is missing or invalid, it returns 401 and the handler never runs.
	protected := v1.Group("")
	protected.Use(middleware.Auth(jwtSecret))
	{
		// GET /api/v1/me - get your own profile
		// protected.GET("/me",userHandler.GetMe)

		// ----User CRUD ----------------------------------
		users := protected.Group("/users")
		{
			// GET    /api/v1/users/:id   - get single user
			users.GET("/:id", userHandler.GetUser)
		}
	}
}
