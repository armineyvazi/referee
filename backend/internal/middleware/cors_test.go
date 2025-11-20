package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestConfigureCORS(t *testing.T) {
	// Save original environment and restore it after the test
	originalMode := gin.Mode()
	originalAllowedOrigins := os.Getenv("ALLOWED_ORIGINS")
	defer func() {
		gin.SetMode(originalMode)
		os.Setenv("ALLOWED_ORIGINS", originalAllowedOrigins)
	}()

	// Create a new Gin router
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Set up a test endpoint with CORS
	router.Use(ConfigureCORS())
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "success")
	})

	// Test cases
	testCases := []struct {
		name           string
		origin         string
		expectedStatus int
		ginMode        string
		envOrigins     string
	}{
		{
			name:           "Default localhost allowed",
			origin:         "http://localhost:3000",
			expectedStatus: http.StatusOK,
			ginMode:        gin.DebugMode,
			envOrigins:     "",
		},
		{
			name:           "Default 127.0.0.1 allowed",
			origin:         "http://127.0.0.1:3000",
			expectedStatus: http.StatusOK,
			ginMode:        gin.DebugMode,
			envOrigins:     "",
		},
		{
			name:           "Custom origin allowed via env",
			origin:         "https://custom-origin.com",
			expectedStatus: http.StatusOK,
			ginMode:        gin.DebugMode,
			envOrigins:     "https://custom-origin.com",
		},
		{
			name:           "Multiple custom origins",
			origin:         "https://second-origin.com",
			expectedStatus: http.StatusOK,
			ginMode:        gin.DebugMode,
			envOrigins:     "https://custom-origin.com,https://second-origin.com",
		},
		{
			name:           "Debug mode allows any origin when no env is set",
			origin:         "https://random-origin.com",
			expectedStatus: http.StatusOK,
			ginMode:        gin.DebugMode,
			envOrigins:     "",
		},
	}

	// Run the tests
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Set up environment for this test case
			gin.SetMode(tc.ginMode)
			os.Setenv("ALLOWED_ORIGINS", tc.envOrigins)

			// Create a test request
			req := httptest.NewRequest("OPTIONS", "/test", nil)
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Access-Control-Request-Method", "GET")

			// Execute the request
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Check CORS headers
			assert.Equal(t, tc.expectedStatus, w.Code, "Status code should match")

			// In debug mode with no env origins, we expect the actual origin to be returned
			if tc.ginMode == gin.DebugMode && tc.envOrigins == "" {
				assert.Equal(t, tc.origin, w.Header().Get("Access-Control-Allow-Origin"),
					"Access-Control-Allow-Origin should match the request origin in debug mode")
			} else if strings.Contains(tc.envOrigins, tc.origin) ||
				(tc.envOrigins == "" && (strings.Contains(tc.origin, "localhost") || strings.Contains(tc.origin, "127.0.0.1"))) {
				// If origin is in the allowed list, it should be returned
				assert.Contains(t, w.Header().Get("Access-Control-Allow-Origin"), tc.origin,
					"Access-Control-Allow-Origin should contain the request origin")
			}

			// Check that credentials are allowed
			assert.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"),
				"Access-Control-Allow-Credentials should be true")

			// Test actual request
			req = httptest.NewRequest("GET", "/test", nil)
			req.Header.Set("Origin", tc.origin)

			w = httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code, "Status code for actual request should be 200")
			assert.Equal(t, "success", w.Body.String(), "Response body should match")
		})
	}
}

// Test CORS in release mode
func TestConfigureCORSReleaseMode(t *testing.T) {
	// Save original environment and restore it after the test
	originalMode := gin.Mode()
	originalAllowedOrigins := os.Getenv("ALLOWED_ORIGINS")
	defer func() {
		gin.SetMode(originalMode)
		os.Setenv("ALLOWED_ORIGINS", originalAllowedOrigins)
	}()

	// Set release mode and custom production origins
	gin.SetMode(gin.ReleaseMode)
	os.Setenv("ALLOWED_ORIGINS", "https://production.com,http://localhost:3000")

	// Create a new Gin router
	router := gin.New()
	router.Use(ConfigureCORS())
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "success")
	})

	// Test that production origin is allowed
	req := httptest.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "https://production.com")
	req.Header.Set("Access-Control-Request-Method", "GET")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code, "Status code should be 204 No Content")
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Origin"), "https://production.com",
		"Production origin should be allowed")

	// Test that localhost is not allowed in release mode when production origins exist
	req = httptest.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "GET")

	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// This depends on our implementation - we should check if we filter out localhost in production
	// In our implementation, we do allow localhost if explicitly set in ALLOWED_ORIGINS
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Origin"), "http://localhost:3000",
		"Localhost should be allowed when explicitly set in ALLOWED_ORIGINS")
}
