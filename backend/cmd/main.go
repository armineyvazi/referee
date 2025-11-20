package main

import (
	"flag"
	"log"
	"os"
	"time"

	"referee-backend/internal/database"
	"referee-backend/internal/handlers"
	"referee-backend/internal/middleware"
	"referee-backend/internal/websocket"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Parse command line flags
	resetDB := flag.Bool("reset-db", false, "Reset database schema (WARNING: This will drop all tables)")
	createAdminUser := flag.String("create-admin-username", "", "Create an admin user and exit (username)")
	createAdminPass := flag.String("create-admin-password", "", "Password for the admin user (required when creating admin)")
	flag.Parse()

	// Initialize database
	db, err := database.New(*resetDB)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Initialize WebSocket hub
	hub := websocket.NewHub()
	go hub.Run()

	// If CLI asked to create admin, do it and exit
	if *createAdminUser != "" {
		if *createAdminPass == "" {
			log.Fatal("--create-admin-password is required when creating an admin user")
		}

		if db.AdminExists() {
			log.Fatal("An admin already exists; refusing to create another via CLI")
		}

		pwHash, err := bcrypt.GenerateFromPassword([]byte(*createAdminPass), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("Failed to hash password: %v", err)
		}

		if err := db.CreateAdminWithHash(*createAdminUser, string(pwHash), time.Now()); err != nil {
			log.Fatalf("Failed to create admin: %v", err)
		}

		log.Printf("Admin user '%s' created successfully", *createAdminUser)
		return
	}

	// Initialize handlers
	handler := handlers.NewHandler(db, hub)

	// Set up Gin router
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Configure CORS using the middleware
	r.Use(middleware.ConfigureCORS())

	// Setup routes
	handler.SetupRoutes(r)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("WebSocket endpoint: ws://localhost:%s/ws", port)
	log.Printf("API endpoints: http://localhost:%s/api", port)

	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
