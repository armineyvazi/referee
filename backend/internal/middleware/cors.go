package middleware

import (
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// ConfigureCORS sets up CORS middleware with appropriate origins
func ConfigureCORS() gin.HandlerFunc {
	// Get allowed origins from environment or use defaults
	allowedOriginsEnv := os.Getenv("ALLOWED_ORIGINS")

	// Default development origins
	allowedOrigins := []string{
		"http://localhost:3000", // React default
		"http://127.0.0.1:3000", // React IP access
		"http://localhost:5173", // Vite default
		"http://127.0.0.1:5173", // Vite IP access
		"http://localhost:8000", // Another common dev port
		"http://127.0.0.1:8000", // Another common dev port IP
	}

	// If environment variable is set, use those origins instead
	if allowedOriginsEnv != "" {
		// Allow comma-separated list of origins
		allowedOrigins = strings.Split(allowedOriginsEnv, ",")
		for i, origin := range allowedOrigins {
			allowedOrigins[i] = strings.TrimSpace(origin)
		}
	}

	// Configure CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = allowedOrigins
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"}
	config.AllowHeaders = []string{
		"Origin",
		"Content-Type",
		"Accept",
		"Authorization",
		"X-Requested-With",
		"X-CSRF-Token",
		"Cache-Control",
		"Access-Control-Allow-Origin",
	}
	config.AllowCredentials = true
	config.ExposeHeaders = []string{"Content-Length"}

	// Get environment mode
	if gin.Mode() == gin.ReleaseMode {
		// In production, we might want to be more restrictive
		// by removing localhost origins
		var productionOrigins []string
		for _, origin := range allowedOrigins {
			if !strings.Contains(origin, "localhost") && !strings.Contains(origin, "127.0.0.1") {
				productionOrigins = append(productionOrigins, origin)
			}
		}

		// Only override if we have at least one production origin
		if len(productionOrigins) > 0 {
			config.AllowOrigins = productionOrigins
		}
	}

	// If we're in debug mode and no specific origins are set via env,
	// we can also allow all origins as a fallback for development
	if gin.Mode() == gin.DebugMode && allowedOriginsEnv == "" {
		config.AllowAllOrigins = true
		// When allowing all origins, credentials won't work with '*'
		// so we need to dynamically set the allowed origin in a custom middleware
		return func(c *gin.Context) {
			c.Writer.Header().Set("Access-Control-Allow-Origin", c.Request.Header.Get("Origin"))
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Access-Control-Allow-Methods", strings.Join(config.AllowMethods, ", "))
			c.Writer.Header().Set("Access-Control-Allow-Headers", strings.Join(config.AllowHeaders, ", "))

			if c.Request.Method == "OPTIONS" {
				c.AbortWithStatus(204)
				return
			}

			c.Next()
		}
	}

	return cors.New(config)
}
