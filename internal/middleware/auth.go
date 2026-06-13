package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Context keys - typed constants prevent key collisions in gin.Context.
// Use these constants everywhere instead of raw strings like "user_id"
const (
	ContextKeyUserID = "user_id"
	ContextKeyEmail  = "email"
	ContextKeyRole   = "role"
)

// Auth returns a GIn middleware function that validates JWT tokens.
// It reads the token from the Authorization header, verifies the signature,
// and inject the user claims into the request context for handlers to use.
//
// Usage in routes:
//
// protected := r.Group("/api/v1")
// protected.Use(middleware.Auth(jwtSecret))
func Auth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Read the Authorization header.
		// Expected format : "Bearer <token>"
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authorization header is required",
			})
			return
		}

		// Split "Bearer <token> into {"Bearer","<token>"}.
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authorization header format must be: Bearer <token>",
			})
			return
		}

		tokenString := parts[1]

		// Parse and verify the token
		// The key function returns the secret used to verify the signature.
		// We also verify the signing method matches what we expect (HS256),
		// to prevent algorithm confusion attacks (e.g. RS256 with public key as secret)
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"errors": "invalid or expired token",
			})
			return
		}

		// Extract claims from the validated token.
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token claims",
			})
			return
		}

		// Inject claims into the Gin context so handlers can access them
		// via c.GetFloat64("user_id"), c.GetString("role"), etc.
		c.Set(ContextKeyUserID, uint(claims["user_id"].(float64)))
		c.Set(ContextKeyEmail, claims["email"].(string))
		c.Set(ContextKeyRole, claims["role"].(string))

		// c.Next() passes control to the next middleware or handler.
		// Without this, the request stops here.
		c.Next()
	}
}

// RequireRole returns a middleware that checks the user has a specific role.
// Must be used AFTER Auth() middleware (which sets the role in context).
//
// Usage:
//
//	admin := r.Group("/admin")
//	admin.Use(middleware.Auth(secret), middleware.RequireRole("admin"))
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get(ContextKeyRole)
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "no role found in token",
			})
			return
		}

		if userRole.(string) != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "insufficient permissions",
			})
			return
		}

		c.Next()
	}
}
