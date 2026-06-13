package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Logger returns a Gin middleware that logs every HTTP request using zerolog.
// Each log line is structured JSON in production — easy to search in log aggregators
// like Datadog, CloudWatch, or Loki.
//
// Example log line (production JSON):
//
//	{"level":"info","method":"GET","path":"/api/v1/users","status":200,
//	 "latency_ms":12,"ip":"1.2.3.4","time":"2024-01-01T00:00:00Z"}
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// c.Next() runs all remaining handlers/middleware.
		// Code before Next = runs before the handler.
		// Code after Next = runs after the handler (response is already written).
		c.Next()

		// Everything below runs AFTER the handler returns.
		duration := time.Since(start)
		statusCode := c.Writer.Status()

		// Choose log level based on HTTP status code:
		// 5xx = error (something broke server-side)
		// 4xx = warn (client made a bad request)
		// everything else = info
		var event *zerolog.Event
		switch {
		case statusCode >= 500:
			event = log.Error()
		case statusCode >= 400:
			event = log.Warn()
		default:
			event = log.Info()
		}

		event.
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Str("query", c.Request.URL.RawQuery).
			Int("status", statusCode).
			Int64("latency_ms", duration.Milliseconds()).
			Str("ip", c.ClientIP()).
			Str("user_agent", c.Request.UserAgent()).
			// c.Errors contains errors set by handlers via c.Error(err).
			// Logging them here centralizes error output.
			Str("errors", c.Errors.ByType(gin.ErrorTypePrivate).String()).
			Msg("request")
	}
}
