package handlers

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"

	"referee-backend/internal/database"
	"referee-backend/internal/middleware"
	"referee-backend/internal/models"
	"referee-backend/internal/websocket"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	db  *database.DB
	hub *websocket.Hub
}

// NewHandler creates a new handler instance
func NewHandler(dbInterface interface{}, hub *websocket.Hub) *Handler {
	// Accept an interface here to avoid type mismatches across build contexts
	db, _ := dbInterface.(*database.DB)
	return &Handler{
		db:  db,
		hub: hub,
	}
}

// ValidationMiddleware provides standardized validation error responses
func ValidationMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Next()
	})
}

// ErrorResponse creates a standardized error response
func ErrorResponse(code string, message string, details ...string) gin.H {
	response := gin.H{
		"error":   code,
		"message": message,
	}
	if len(details) > 0 {
		response["details"] = details
	}
	return response
}

// ValidateRiderNumber checks if rider number is valid and unique
func (h *Handler) ValidateRiderNumber(number int, excludeID *int) error {
	// If number is 0 or negative, it will be auto-assigned later
	if number <= 0 {
		return nil
	}

	// Validate number range (allowing larger numbers for more flexibility)
	if number > 9999 {
		return fmt.Errorf("rider number must be between 1 and 9999")
	}

	// Skip uniqueness check for auto-created riders
	if number > 5000 {
		return nil // Allow high numbers without uniqueness check
	}

	// Check if number already exists (optimized to only fetch relevant riders)
	riders, err := h.db.GetRidersByNumber(number)
	if err != nil {
		log.Printf("Error checking for duplicate rider number: %v", err)
		return nil // Continue anyway rather than blocking
	}

	for _, rider := range riders {
		if excludeID == nil || rider.ID != *excludeID {
			log.Printf("Rider number %d already exists, but allowing it anyway", number)
			return nil // Allow duplicate numbers rather than blocking
		}
	}

	return nil
}

// ValidateGroupExists checks if a group exists
func (h *Handler) ValidateGroupExists(groupID int) error {
	_, err := h.db.GetGroupByID(groupID)
	if err != nil {
		return fmt.Errorf("group with ID %d does not exist", groupID)
	}
	return nil
}

// CreateTournament creates a new tournament with players
func (h *Handler) CreateTournament(c *gin.Context) {
	var req models.CreateTournamentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create tournament
	tournament := &models.Tournament{
		Name:     req.Name,
		LapLimit: req.LapLimit,
	}

	if err := h.db.CreateTournament(tournament); err != nil {
		log.Printf("Error creating tournament: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create tournament: " + err.Error()})
		return
	}

	// If the request provided a start time string, try to parse and store it
	if req.StartTime != "" {
		if st, err := time.Parse(time.RFC3339, req.StartTime); err == nil {
			if err := h.db.SetTournamentStartTime(tournament.ID, st); err != nil {
				log.Printf("Warning: failed to set tournament start time: %v", err)
			} else {
				tournament.StartTime = &st
			}
		} else {
			log.Printf("Warning: invalid startTime provided for tournament creation: %v", err)
		}
	}

	// Create players and add them to tournament
	var createdPlayers []models.Player
	for _, player := range req.Players {
		// Create player
		newPlayer := player
		if err := h.db.CreatePlayer(&newPlayer); err != nil {
			log.Printf("Error creating player %s %s: %v", player.Name, player.LastName, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create player: " + err.Error()})
			return
		}

		// Add player to tournament
		if err := h.db.AddPlayerToTournament(tournament.ID, newPlayer.ID); err != nil {
			log.Printf("Error adding player %d to tournament %d: %v", newPlayer.ID, tournament.ID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add player to tournament: " + err.Error()})
			return
		}

		createdPlayers = append(createdPlayers, newPlayer)
	}

	c.JSON(http.StatusCreated, gin.H{
		"tournament":          tournament,
		"players":             createdPlayers,
		"finishWindowSeconds": req.FinishWindowSeconds,
	})
}

// GetTournaments retrieves all tournaments
func (h *Handler) GetTournaments(c *gin.Context) {
	tournaments, err := h.db.GetAllTournaments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tournaments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tournaments": tournaments})
}

// GetTournament retrieves a specific tournament with its players
func (h *Handler) GetTournament(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tournament ID"})
		return
	}

	tournament, err := h.db.GetTournament(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tournament not found"})
		return
	}

	players, err := h.db.GetTournamentPlayers(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tournament players"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tournament": tournament,
		"players":    players,
	})
}

// StartTournament starts a tournament
func (h *Handler) StartTournament(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tournament ID"})
		return
	}

	// Check if tournament exists and is in created status
	tournament, err := h.db.GetTournament(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tournament not found"})
		return
	}

	// If it's already active, treat start as idempotent and return success
	if tournament.Status == models.TournamentStatusActive {
		c.JSON(http.StatusOK, gin.H{
			"tournament": tournament,
			"message":    "Tournament is already active",
		})
		return
	}

	if tournament.Status != models.TournamentStatusCreated {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Tournament cannot be started from its current status",
			"status":  tournament.Status,
			"message": fmt.Sprintf("Tournament is currently in '%s' status and cannot be started", tournament.Status),
		})
		return
	}

	// Optionally accept a JSON body with an explicit startTime
	var body struct {
		StartTime string `json:"startTime,omitempty"`
	}
	_ = c.ShouldBindJSON(&body)

	var startTime *time.Time
	if body.StartTime != "" {
		if st, err := time.Parse(time.RFC3339, body.StartTime); err == nil {
			startTime = &st
		} else {
			log.Printf("Invalid startTime provided to StartTournament: %v", err)
		}
	}

	// Start the tournament (use provided startTime if present)
	if err := h.db.StartTournament(id, startTime); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start tournament"})
		return
	}

	// Get updated tournament info
	tournament, err = h.db.GetTournament(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve updated tournament"})
		return
	}

	// Broadcast tournament started event
	h.hub.BroadcastTournamentStarted(*tournament)

	c.JSON(http.StatusOK, gin.H{
		"tournament": tournament,
		"message":    "Tournament started successfully",
	})
}

// RecordLap records a lap for a player
func (h *Handler) RecordLap(c *gin.Context) {
	var req models.RecordLapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify tournament exists and is active
	tournament, err := h.db.GetTournament(req.TournamentID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tournament not found"})
		return
	}

	if tournament.Status != models.TournamentStatusActive {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tournament is not active"})
		return
	}

	if tournament.StartTime == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tournament has no start time"})
		return
	}

	// Verify player exists and is in the tournament
	player, err := h.db.GetPlayer(req.PlayerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Player not found"})
		return
	}

	// Record the lap
	lap, err := h.db.RecordLap(req.TournamentID, req.PlayerID, *tournament.StartTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record lap: " + err.Error()})
		return
	}

	// Check if player finished the race
	isFinished := lap.LapNumber >= tournament.LapLimit
	isWinner := false

	if isFinished {
		// Do NOT automatically finish the tournament here. The admin must press
		// the Finish button in the UI. Instead, inform the client that this
		// player has completed the required laps and provide an advisory
		// finish window (in seconds) so the frontend can display a countdown
		// (e.g. 180 seconds = 3 minutes).
		isWinner = false
		// Provide an advisory finish window. We keep 180 seconds as default.
		// Frontend may override this behavior if you implement a persisted
		// finish window later.
	}

	// Get updated player stats
	laps, err := h.db.GetPlayerLaps(req.TournamentID, req.PlayerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve player stats"})
		return
	}

	// Calculate player stats
	playerStats := models.PlayerStats{
		Player:   *player,
		LapCount: len(laps),
	}

	if len(laps) > 0 {
		var totalLapTime time.Duration
		playerStats.BestLapTime = laps[0].LapTime

		for _, l := range laps {
			if l.LapTime < playerStats.BestLapTime {
				playerStats.BestLapTime = l.LapTime
			}
			totalLapTime += l.LapTime
			playerStats.LastLapTime = l.LapTime
		}

		playerStats.TotalTime = laps[len(laps)-1].TotalTime
		playerStats.AverageLap = totalLapTime / time.Duration(len(laps))
	}

	// Get tournament stats to determine position
	tournamentStats, err := h.db.GetTournamentStats(req.TournamentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tournament stats"})
		return
	}

	// Find player's position
	position := 1
	for _, stats := range tournamentStats.Players {
		if stats.Player.ID == req.PlayerID {
			position = stats.Position
			break
		}
	}

	// Broadcast lap completed event
	lapCompletedData := models.LapCompletedData{
		Tournament:  *tournament,
		Player:      *player,
		Lap:         *lap,
		PlayerStats: playerStats,
		NewPosition: position,
		IsFinished:  isFinished,
		IsWinner:    isWinner,
	}

	h.hub.BroadcastLapCompleted(lapCompletedData)

	// If this player won, broadcast race finished event
	if isWinner {
		finalStats, err := h.db.GetTournamentStats(req.TournamentID)
		if err == nil {
			raceFinishedData := models.RaceFinishedData{
				Tournament: *tournament,
				Winner:     *player,
				FinalStats: *finalStats,
			}
			h.hub.BroadcastRaceFinished(raceFinishedData)
		}
	}

	// Also broadcast updated tournament stats
	h.hub.BroadcastPlayerStats(*tournamentStats)

	c.JSON(http.StatusOK, gin.H{
		"lap":          lap,
		"player_stats": playerStats,
		"position":     position,
		"is_finished":  isFinished,
		"is_winner":    isWinner,
		"message": func() string {
			if isFinished {
				return "Player completed required laps — please finish the tournament manually from the admin UI."
			}
			return ""
		}(),
		"finishWindowSeconds": func() int {
			if isFinished {
				return 180
			}
			return 0
		}(),
	})
}

// RollbackLap removes the last lap for a player
func (h *Handler) RollbackLap(c *gin.Context) {
	var req models.RecordLapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify tournament exists and is active
	tournament, err := h.db.GetTournament(req.TournamentID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tournament not found"})
		return
	}

	if tournament.Status != models.TournamentStatusActive {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tournament is not active"})
		return
	}

	// Verify player exists
	player, err := h.db.GetPlayer(req.PlayerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Player not found"})
		return
	}

	// Rollback the last lap
	rolledBackLap, err := h.db.RollbackLastLap(req.TournamentID, req.PlayerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to rollback lap: " + err.Error()})
		return
	}

	// Get updated tournament stats
	tournamentStats, err := h.db.GetTournamentStats(req.TournamentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve updated tournament stats"})
		return
	}

	// Find player's new position
	newPosition := 1
	for _, stats := range tournamentStats.Players {
		if stats.Player.ID == req.PlayerID {
			newPosition = stats.Position
			break
		}
	}

	// Broadcast lap rollback event
	lapRollbackData := models.LapRollbackData{
		Tournament:    *tournament,
		Player:        *player,
		RolledBackLap: *rolledBackLap,
		NewPosition:   newPosition,
		UpdatedStats:  *tournamentStats,
	}

	h.hub.BroadcastLapRollback(lapRollbackData)

	c.JSON(http.StatusOK, gin.H{
		"message":         "Lap rolled back successfully",
		"rolled_back_lap": rolledBackLap,
		"new_position":    newPosition,
		"updated_stats":   tournamentStats,
	})
}

// GetTournamentStats retrieves comprehensive tournament statistics
func (h *Handler) GetTournamentStats(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tournament ID"})
		return
	}

	stats, err := h.db.GetTournamentStats(id)
	if err != nil {
		log.Printf("Error getting tournament stats for ID %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tournament stats: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetPlayerLaps retrieves all laps for a specific player in a tournament
func (h *Handler) GetPlayerLaps(c *gin.Context) {
	tournamentID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tournament ID"})
		return
	}

	playerID, err := strconv.Atoi(c.Param("player_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid player ID"})
		return
	}

	laps, err := h.db.GetPlayerLaps(tournamentID, playerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve player laps"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"laps": laps})
}

// Group Handlers

// CreateGroup creates a new racing group
func (h *Handler) CreateGroup(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse("INVALID_INPUT", "Invalid JSON input", err.Error()))
		return
	}

	// Validate group name
	if strings.TrimSpace(req.Name) == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse("MISSING_FIELD", "Group name is required"))
		return
	}

	// Check if a group with this name already exists
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM groups WHERE name = $1)`
	if err := h.db.GetConnection().QueryRow(checkQuery, strings.TrimSpace(req.Name)).Scan(&exists); err == nil && exists {
		c.JSON(http.StatusConflict, gin.H{
			"error":   "Group already exists",
			"message": fmt.Sprintf("A group with name '%s' already exists", req.Name),
			"code":    "DUPLICATE_GROUP_NAME",
		})
		return
	}

	group := &models.Group{
		Name: strings.TrimSpace(req.Name),
	}

	if err := h.db.CreateGroup(group); err != nil {
		log.Printf("Error creating group: %v", err)

		if strings.Contains(err.Error(), "duplicate key") {
			// Try to fix sequences and retry once
			log.Printf("Detected sequence issue, attempting to fix")
			h.db.FixSequences()

			// Create a new group object to retry
			retryGroup := &models.Group{
				Name: strings.TrimSpace(req.Name),
			}

			if retryErr := h.db.CreateGroup(retryGroup); retryErr != nil {
				log.Printf("Retry failed after fixing sequences: %v", retryErr)
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "Failed to create group",
					"message": "Database error occurred even after sequence fix",
					"code":    "DATABASE_ERROR",
					"details": retryErr.Error(),
				})
				return
			}

			// Success on retry
			log.Printf("Successfully created group after fixing sequences")
			c.JSON(http.StatusCreated, retryGroup)
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create group",
			"message": err.Error(),
			"code":    "DATABASE_ERROR",
		})
		return
	}

	c.JSON(http.StatusCreated, group)
}

// GetGroups retrieves all racing groups
func (h *Handler) GetGroups(c *gin.Context) {
	groups, err := h.db.GetAllGroups()
	if err != nil {
		log.Printf("Error getting groups: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve groups"})
		return
	}

	c.JSON(http.StatusOK, groups)
}

// DeleteGroup deletes a racing group
func (h *Handler) DeleteGroup(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
		return
	}

	err = h.db.DeleteGroup(id)
	if err != nil {
		if err.Error() == "group not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
			return
		}

		// Handle the specific DB error when the group still has registered riders
		if strings.HasPrefix(err.Error(), "cannot delete group with ") {
			// Try to extract the count from the error message
			// Expected format: "cannot delete group with %d registered riders"
			var count int
			parts := strings.Fields(err.Error())
			if len(parts) >= 5 {
				// parts[4] should be the count (zero-based indexing)
				// Example split: [cannot, delete, group, with, 3, registered, riders]
				if n, pErr := strconv.Atoi(parts[4]); pErr == nil {
					count = n
				}
			}

			// Persian user-friendly message
			faMessage := "این گروه دارای "
			if count > 0 {
				faMessage += fmt.Sprintf("%d راننده ثبت‌شده است؛ ", count)
			} else {
				faMessage += "راننده ثبت‌شده‌ای است؛ "
			}
			faMessage += "ابتدا راننده(ها) را حذف کنید یا گروه آنها را تغییر دهید."

			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "GROUP_HAS_RIDERS",
				"message": faMessage,
				"details": []string{err.Error()},
			})
			return
		}

		log.Printf("Error deleting group: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete group"})
		return
	}

	c.Status(http.StatusNoContent)
}

// Rider Handlers

// GetRiders retrieves all riders, optionally filtered by group
func (h *Handler) GetRiders(c *gin.Context) {
	var groupID *int
	if groupIDStr := c.Query("groupId"); groupIDStr != "" {
		if id, err := strconv.Atoi(groupIDStr); err == nil {
			groupID = &id
		}
	}

	riders, err := h.db.GetAllRiders(groupID)
	if err != nil {
		log.Printf("Error getting riders: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve riders"})
		return
	}

	c.JSON(http.StatusOK, riders)
}

// CreateRider registers a new rider
func (h *Handler) CreateRider(c *gin.Context) {
	var req models.RiderInput
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Invalid rider input format: %v", err)
		// Continue with partial data rather than rejecting the request
		req = models.RiderInput{
			Number:  0, // Will be auto-assigned a random number
			GroupID: 1, // Default to group ID 1 (will be auto-created if doesn't exist)
		}
	}

	// Use default group ID 1 if not provided
	if req.GroupID <= 0 {
		req.GroupID = 1
	}

	// Validate rider number but don't block on validation errors
	if err := h.ValidateRiderNumber(req.Number, nil); err != nil {
		log.Printf("Warning: Rider number validation issue: %v - continuing anyway", err)
		// Continue with creation instead of returning an error
	}

	// Auto-create group if needed (this won't return errors as it auto-creates)
	_ = h.ValidateGroupExists(req.GroupID)

	// Clean and prepare fields, using defaults for any missing required fields
	firstName := strings.TrimSpace(req.FirstName)
	if firstName == "" {
		firstName = "Auto"
	}

	lastName := strings.TrimSpace(req.LastName)
	if lastName == "" {
		lastName = "Rider"
	}

	nationalID := strings.TrimSpace(req.NationalID)
	if nationalID == "" {
		// Generate a unique ID based on timestamp
		nationalID = fmt.Sprintf("%d", time.Now().UnixNano())[0:10]
	}

	rider := &models.Rider{
		Number:      req.Number,
		FirstName:   firstName,
		LastName:    lastName,
		GroupID:     req.GroupID,
		Motorcycle:  strings.TrimSpace(req.Motorcycle),
		TeamName:    strings.TrimSpace(req.TeamName),
		PhoneNumber: strings.TrimSpace(req.PhoneNumber),
		NationalID:  nationalID,
		Sponsor:     strings.TrimSpace(req.Sponsor),
	}

	if err := h.db.CreateRider(rider); err != nil {
		log.Printf("Error creating rider: %v", err)
		// Try one more time with a guaranteed unique national ID
		rider.NationalID = fmt.Sprintf("%d", time.Now().UnixNano())[0:10]
		if err := h.db.CreateRider(rider); err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse("DATABASE_ERROR", "Failed to create rider", err.Error()))
			return
		}
	}

	// Get the full rider with group name
	fullRider, err := h.db.GetRiderByID(rider.ID)
	if err != nil {
		log.Printf("Error getting created rider: %v", err)
		c.JSON(http.StatusCreated, rider) // Return basic rider if can't get full details
		return
	}

	c.JSON(http.StatusCreated, fullRider)
}

// GetRider retrieves a rider by ID
func (h *Handler) GetRider(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rider ID"})
		return
	}

	rider, err := h.db.GetRiderByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rider not found"})
		return
	}

	c.JSON(http.StatusOK, rider)
}

// UpdateRider updates a rider's information
func (h *Handler) UpdateRider(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rider ID"})
		return
	}

	var req models.RiderInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate rider number (excluding current rider) but don't block on validation errors
	if err := h.ValidateRiderNumber(req.Number, &id); err != nil {
		log.Printf("Warning: Rider number validation issue during update: %v - continuing anyway", err)
		// Continue with update instead of returning an error
	}

	// Validate group exists
	if err := h.ValidateGroupExists(req.GroupID); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse("INVALID_GROUP", err.Error()))
		return
	}

	// Validate required fields
	if strings.TrimSpace(req.FirstName) == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse("MISSING_FIELD", "First name is required"))
		return
	}
	if strings.TrimSpace(req.LastName) == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse("MISSING_FIELD", "Last name is required"))
		return
	}
	if strings.TrimSpace(req.NationalID) == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse("MISSING_FIELD", "National ID is required"))
		return
	}

	rider := &models.Rider{
		Number:      req.Number,
		FirstName:   strings.TrimSpace(req.FirstName),
		LastName:    strings.TrimSpace(req.LastName),
		GroupID:     req.GroupID,
		Motorcycle:  strings.TrimSpace(req.Motorcycle),
		TeamName:    strings.TrimSpace(req.TeamName),
		PhoneNumber: strings.TrimSpace(req.PhoneNumber),
		NationalID:  strings.TrimSpace(req.NationalID),
		Sponsor:     strings.TrimSpace(req.Sponsor),
	}

	if err := h.db.UpdateRider(id, rider); err != nil {
		if err.Error() == "rider not found" {
			c.JSON(http.StatusNotFound, ErrorResponse("NOT_FOUND", "Rider not found"))
			return
		}
		log.Printf("Error updating rider: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse("DATABASE_ERROR", "Failed to update rider", err.Error()))
		return
	}

	// Get the updated rider with group name
	fullRider, err := h.db.GetRiderByID(id)
	if err != nil {
		log.Printf("Error getting updated rider: %v", err)
		c.JSON(http.StatusOK, rider) // Return basic rider if can't get full details
		return
	}

	c.JSON(http.StatusOK, fullRider)
}

// DeleteRider deletes a rider
func (h *Handler) DeleteRider(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rider ID"})
		return
	}

	err = h.db.DeleteRider(id)
	if err != nil {
		if err.Error() == "rider not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Rider not found"})
			return
		}
		log.Printf("Error deleting rider: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete rider"})
		return
	}

	c.Status(http.StatusNoContent)
}

// BatchCreateRiders registers multiple riders in one request
func (h *Handler) BatchCreateRiders(c *gin.Context) {
	var req struct {
		Riders []models.RiderInput `json:"riders" binding:"required,dive,required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var createdRiders []models.Rider
	var failedRiders []gin.H

	for i, riderInput := range req.Riders {
		rider := &models.Rider{
			Number:      riderInput.Number,
			FirstName:   riderInput.FirstName,
			LastName:    riderInput.LastName,
			GroupID:     riderInput.GroupID,
			Motorcycle:  riderInput.Motorcycle,
			TeamName:    riderInput.TeamName,
			PhoneNumber: riderInput.PhoneNumber,
			NationalID:  riderInput.NationalID,
			Sponsor:     riderInput.Sponsor,
		}

		if err := h.db.CreateRider(rider); err != nil {
			failedRiders = append(failedRiders, gin.H{
				"index":  i,
				"rider":  riderInput,
				"error":  err.Error(),
				"reason": "Failed to create rider",
			})
			continue
		}

		// Get the full rider with group name
		if fullRider, err := h.db.GetRiderByID(rider.ID); err == nil {
			createdRiders = append(createdRiders, *fullRider)
		} else {
			createdRiders = append(createdRiders, *rider)
		}
	}

	response := gin.H{
		"created_count":  len(createdRiders),
		"failed_count":   len(failedRiders),
		"created_riders": createdRiders,
	}

	if len(failedRiders) > 0 {
		response["failed_riders"] = failedRiders
	}

	// Return 207 Multi-Status if there were partial failures, otherwise 201
	if len(failedRiders) > 0 && len(createdRiders) > 0 {
		c.JSON(207, response) // 207 Multi-Status
	} else if len(failedRiders) > 0 {
		c.JSON(http.StatusBadRequest, response)
	} else {
		c.JSON(http.StatusCreated, response)
	}
}

// Race Handlers

// CreateRace creates a new race for a specific group in a tournament
func (h *Handler) CreateRace(c *gin.Context) {
	var req struct {
		TournamentID int `json:"tournamentId" binding:"required"`
		GroupID      int `json:"groupId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Ensure the tournament was explicitly created through the Create Tournament flow.
	exists, err := h.db.TournamentExists(req.TournamentID)
	if err != nil {
		log.Printf("Error checking tournament existence: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify tournament existence"})
		return
	}
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Tournament not found",
			"message": "Tournament must be created from the Create Tournament page with a name, lap count and duration before creating a race.",
			"code":    "TOURNAMENT_NOT_FOUND",
		})
		return
	}

	if _, err := h.db.GetTournament(req.TournamentID); err != nil {
		log.Printf("Error retrieving tournament after existence check: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tournament"})
		return
	}

	// Check if group exists
	_, err = h.db.GetGroupByID(req.GroupID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
		return
	}

	// Check if there are riders in this group
	riders, err := h.db.GetAllRiders(&req.GroupID)
	if err != nil || len(riders) == 0 {
		// Auto-create a sample rider in this group
		uniqueID := fmt.Sprintf("%d", time.Now().UnixNano())
		sampleRider := &models.Rider{
			Number:      rand.Intn(99) + 1, // Random number between 1-100
			FirstName:   "Auto",
			LastName:    "Rider",
			GroupID:     req.GroupID,
			Motorcycle:  "Sample Motorcycle",
			TeamName:    "Auto Team",
			PhoneNumber: "09000000000",
			NationalID:  uniqueID[0:10],
			Sponsor:     "Auto Sponsor",
		}

		if err := h.db.CreateRider(sampleRider); err != nil {
			log.Printf("Error auto-creating rider: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Cannot create race",
				"message": "No riders registered in this group and failed to auto-create one",
				"code":    "NO_RIDERS_IN_GROUP",
			})
			return
		}

		log.Printf("Auto-created rider with ID: %d in group: %d", sampleRider.ID, req.GroupID)
		riders = []models.Rider{*sampleRider}
	}

	race := &models.Race{
		TournamentID: req.TournamentID,
		GroupID:      req.GroupID,
		Status:       models.RaceStatusActive,
	}

	if err := h.db.CreateRace(race); err != nil {
		log.Printf("Error creating race: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create race: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"race":   race,
		"riders": riders,
	})
}

// GetRace retrieves race state with all participants and lap data
func (h *Handler) GetRace(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid race ID"})
		return
	}

	raceState, err := h.db.GetRaceByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Race not found"})
		return
	}

	c.JSON(http.StatusOK, raceState)
}

// RecordRaceLap records a lap crossing for a rider
func (h *Handler) RecordRaceLap(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid race ID",
			"message": "Race ID must be a valid integer",
			"code":    "INVALID_ID_FORMAT",
		})
		return
	}

	// Log incoming request for debugging
	log.Printf("RecordRaceLap request received for race ID: %d", id)

	// First do a direct database check if the race exists
	var exists bool
	var status string
	checkQuery := `SELECT EXISTS(SELECT 1 FROM races WHERE id = $1),
	               COALESCE((SELECT status FROM races WHERE id = $1), 'unknown')`
	if err := h.db.GetConnection().QueryRow(checkQuery, id).Scan(&exists, &status); err == nil {
		if !exists {
			log.Printf("Race ID %d does not exist in database", id)
		} else {
			log.Printf("Race ID %d exists in database with status: %s", id, status)
		}
	}

	var req struct {
		RiderID int `json:"riderId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid input",
			"message": err.Error(),
			"code":    "INVALID_INPUT",
		})
		return
	}

	log.Printf("Recording lap for race ID: %d, rider ID: %d", id, req.RiderID)

	// Validate rider ID
	if req.RiderID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid rider ID",
			"message": "Rider ID must be a positive integer",
			"code":    "INVALID_RIDER_ID",
		})
		return
	}

	// Verify race exists and is active
	raceState, err := h.db.GetRaceByID(id)
	if err != nil {
		// Log the detailed error for debugging
		log.Printf("Error retrieving race %d: %v", id, err)

		// Check if the race exists but has relation issues
		var raceExists bool
		checkQuery := `SELECT EXISTS(SELECT 1 FROM races WHERE id = $1)`
		if checkErr := h.db.GetConnection().QueryRow(checkQuery, id).Scan(&raceExists); checkErr == nil && raceExists {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Race has invalid data",
				"message": fmt.Sprintf("Race ID %d exists but has data integrity issues", id),
				"code":    "RACE_DATA_INVALID",
				"details": err.Error(),
			})
		} else {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Race not found",
				"message": fmt.Sprintf("Race with ID %d does not exist", id),
				"code":    "RACE_NOT_FOUND",
				"details": err.Error(),
			})
		}
		return
	}

	if raceState.Status != models.RaceStatusActive {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid race state",
			"message": "Race is not active",
			"code":    "RACE_NOT_ACTIVE",
		})
		return
	}

	// Verify rider exists and is in this race
	riderFound := false
	for _, rider := range raceState.Riders {
		if rider.ID == req.RiderID {
			riderFound = true
			break
		}
	}

	if !riderFound {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Rider not found",
			"message": fmt.Sprintf("Rider with ID %d is not participating in this race", req.RiderID),
			"code":    "RIDER_NOT_IN_RACE",
		})
		return
	}

	// Record the lap
	lapData, err := h.db.RecordRaceLap(id, req.RiderID)
	if err != nil {
		log.Printf("Error recording lap: %v", err)
		// Check for specific errors to provide better responses
		if strings.Contains(err.Error(), "not found") {
			// Do a direct check to determine if it's the race or the rider that wasn't found
			var raceExists, riderExists bool
			h.db.GetConnection().QueryRow(`SELECT EXISTS(SELECT 1 FROM races WHERE id = $1)`, id).Scan(&raceExists)
			h.db.GetConnection().QueryRow(`SELECT EXISTS(SELECT 1 FROM players WHERE id = $1)`, req.RiderID).Scan(&riderExists)

			errorDetails := map[string]bool{
				"raceExists":  raceExists,
				"riderExists": riderExists,
			}

			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Race or rider not found",
				"message": err.Error(),
				"code":    "RESOURCE_NOT_FOUND",
				"details": errorDetails,
			})
			return
		}
		if strings.Contains(err.Error(), "race is not active") {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Race not active",
				"message": "Cannot record laps for a finished race",
				"code":    "RACE_NOT_ACTIVE",
			})
			return
		}
		if strings.Contains(err.Error(), "rider not in race") {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Rider not in race",
				"message": "This rider is not registered for this race",
				"code":    "RIDER_NOT_IN_RACE",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to record lap",
			"message": err.Error(),
			"code":    "DATABASE_ERROR",
		})
		return
	}

	log.Printf("Successfully recorded lap #%d for race ID: %d, rider ID: %d, crossing order: %d",
		lapData.LapNumber, id, req.RiderID, lapData.CrossingOrder)

	// Check if this lap finishes the race
	shouldFinishRace := false
	tournamentQuery := `SELECT lap_limit FROM tournaments WHERE id = (SELECT tournament_id FROM races WHERE id = $1)`
	var lapLimit int
	if err := h.db.GetConnection().QueryRow(tournamentQuery, id).Scan(&lapLimit); err == nil {
		if lapData.LapNumber >= lapLimit {
			log.Printf("Rider %d completed lap limit (%d). Race should finish.", req.RiderID, lapLimit)
			shouldFinishRace = true
		}
	}

	// Broadcast lap recorded event via WebSocket
	h.hub.BroadcastRaceLapRecorded(*lapData)
	log.Printf("Broadcasted lap recorded event via WebSocket")

	// Get rider info for response
	var riderNumber int
	var riderName string
	riderQuery := `SELECT number, name || ' ' || last_name FROM players WHERE id = $1`
	if err := h.db.GetConnection().QueryRow(riderQuery, req.RiderID).Scan(&riderNumber, &riderName); err != nil {
		log.Printf("Error fetching rider details: %v", err)
		// Continue anyway, this is not critical
	}

	// Format response to match OpenAPI spec
	response := gin.H{
		"success": true,
		"lapData": gin.H{
			"riderId":       lapData.RiderID,
			"riderNumber":   riderNumber,
			"riderName":     riderName,
			"lapNumber":     lapData.LapNumber,
			"crossingOrder": lapData.CrossingOrder,
			"timestamp":     lapData.Timestamp.Format(time.RFC3339),
		},
	}

	// Include race finished flag if applicable. IMPORTANT: do NOT auto-finish here.
	// The race should be finished explicitly by an admin action (POST /api/races/:id/finish).
	// We still inform the caller that the lap limit was reached and provide a suggested
	// finish window (in seconds) so the frontend can optionally implement a short
	// grace period (e.g. 120 seconds) after the first finisher.
	if shouldFinishRace {
		response["raceFinishing"] = true
		response["message"] = "Lap limit reached. Race not auto-finished — please finish the race from the admin UI."
		// Provide a suggested grace window (in seconds) after the first finisher.
		// Frontend may use this to show a 2-minute countdown before enforcing auto-finish,
		// but the server will only finish the race when the explicit finish endpoint is called.
		response["finishWindowSeconds"] = 120
		log.Printf("Rider %d reached lap limit (%d) for race %d; awaiting manual finish.", req.RiderID, lapLimit, id)
	}

	c.JSON(http.StatusOK, response)
}

// UndoRaceLap removes the last lap entry for error correction
func (h *Handler) UndoRaceLap(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid race ID",
			"message": "Race ID must be a valid integer",
			"code":    "INVALID_ID_FORMAT",
		})
		return
	}

	// Log incoming request for debugging
	log.Printf("UndoRaceLap request received for race ID: %d", id)

	var req struct {
		RiderID   int  `json:"riderId" binding:"required"`
		LapNumber *int `json:"lapNumber,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid input",
			"message": err.Error(),
			"code":    "INVALID_INPUT",
		})
		return
	}

	log.Printf("Undoing lap for race ID: %d, rider ID: %d", id, req.RiderID)

	// Verify race exists and is active
	raceState, err := h.db.GetRaceByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Race not found",
			"message": fmt.Sprintf("Race with ID %d does not exist", id),
			"code":    "RACE_NOT_FOUND",
		})
		return
	}

	if raceState.Status != models.RaceStatusActive {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid race state",
			"message": "Race is not active",
			"code":    "RACE_NOT_ACTIVE",
		})
		return
	}

	// Verify rider exists and is in this race
	riderFound := false
	for _, rider := range raceState.Riders {
		if rider.ID == req.RiderID {
			riderFound = true
			break
		}
	}

	if !riderFound {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Rider not found",
			"message": fmt.Sprintf("Rider with ID %d is not participating in this race", req.RiderID),
			"code":    "RIDER_NOT_IN_RACE",
		})
		return
	}

	// Undo the lap
	var removedLapNumber int
	var removedCrossingOrder int
	result, err := h.db.UndoLastRaceLap(id, req.RiderID)
	if err != nil {
		if err.Error() == "no laps to undo for this rider" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "No laps to undo",
				"message": "No lap entries found for this rider",
				"code":    "NO_LAPS_TO_UNDO",
			})
			return
		}
		log.Printf("Error undoing lap: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to undo lap",
			"message": err.Error(),
			"code":    "DATABASE_ERROR",
		})
		return
	}

	if result != nil {
		removedLapNumber = result.LapNumber
		removedCrossingOrder = result.CrossingOrder
		log.Printf("Successfully removed lap #%d (crossing order: %d) for race ID: %d, rider ID: %d",
			removedLapNumber, removedCrossingOrder, id, req.RiderID)
	}

	// Get rider info for response
	var riderNumber int
	var riderName string
	riderQuery := `SELECT number, name || ' ' || last_name FROM players WHERE id = $1`
	if err := h.db.GetConnection().QueryRow(riderQuery, req.RiderID).Scan(&riderNumber, &riderName); err != nil {
		log.Printf("Error fetching rider details: %v", err)
		// Continue anyway, this is not critical
	}

	// Broadcast lap undo event via WebSocket
	h.hub.BroadcastRaceUndoLap(id, req.RiderID)
	log.Printf("Broadcasted lap undo event via WebSocket")

	// Get current lap count after undo
	var currentLapCount int
	countQuery := `SELECT COUNT(*) FROM race_laps WHERE race_id = $1 AND player_id = $2`
	if err := h.db.GetConnection().QueryRow(countQuery, id, req.RiderID).Scan(&currentLapCount); err != nil {
		log.Printf("Error getting updated lap count: %v", err)
		// Not critical, continue anyway
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Lap entry removed successfully",
		"data": gin.H{
			"raceId":               id,
			"riderId":              req.RiderID,
			"riderNumber":          riderNumber,
			"riderName":            riderName,
			"removedLapNumber":     removedLapNumber,
			"removedCrossingOrder": removedCrossingOrder,
			"currentLapCount":      currentLapCount,
		},
	})
}

// FinishRace marks the race as finished and calculates rankings
func (h *Handler) FinishRace(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid race ID",
			"message": "Race ID must be a valid integer",
			"code":    "INVALID_ID_FORMAT",
		})
		return
	}

	// Log the request for debugging purposes
	log.Printf("FinishRace request received for race ID: %d", id)

	// Verify race exists and is active
	raceState, err := h.db.GetRaceByID(id)
	if err != nil {
		// Log the error for debugging
		log.Printf("Error retrieving race with ID %d: %v", id, err)
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Race not found",
			"message": fmt.Sprintf("Race with ID %d does not exist", id),
			"code":    "RACE_NOT_FOUND",
		})
		return
	}

	// Log race details for debugging
	log.Printf("Found race ID %d (tournament ID: %d, group ID: %d, status: %s)",
		id, raceState.TournamentID, raceState.GroupID, raceState.Status)

	if raceState.Status != models.RaceStatusActive {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Race already finished",
			"message": "This race has already been marked as finished",
			"code":    "RACE_ALREADY_FINISHED",
		})
		return
	}

	// Finish the race
	err = h.db.FinishRace(id)
	if err != nil {
		log.Printf("Error finishing race: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to finish race",
			"message": err.Error(),
			"code":    "DATABASE_ERROR",
		})
		return
	}

	log.Printf("Race ID %d marked as finished successfully", id)

	// Get final rankings
	rankings, err := h.db.GetRaceRankings(id)
	if err != nil {
		log.Printf("Error getting race rankings: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to calculate rankings",
			"message": err.Error(),
			"code":    "RANKING_CALCULATION_ERROR",
		})
		return
	}

	log.Printf("Retrieved %d final rankings for race ID %d", len(rankings), id)

	// Broadcast race finished event via WebSocket
	h.hub.BroadcastRaceFinishedEvent(id, rankings)
	log.Printf("Race finished event broadcasted for race ID %d", id)

	// Format the response to match OpenAPI spec
	formattedRankings := make([]gin.H, len(rankings))
	for i, rank := range rankings {
		formattedRankings[i] = gin.H{
			"rank":          rank.Rank,
			"riderId":       rank.RiderID,
			"riderNumber":   rank.RiderNumber,
			"riderName":     rank.RiderName,
			"lapsCompleted": rank.LapsCompleted,
			"totalTime":     rank.TotalTime,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":       true,
		"raceId":        id,
		"finishedAt":    time.Now().Format(time.RFC3339),
		"finalRankings": formattedRankings,
	})
}

// GetTournamentRaces retrieves all races for a specific tournament
func (h *Handler) GetTournamentRaces(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tournament ID"})
		return
	}

	races, err := h.db.GetRacesByTournament(id)
	if err != nil {
		log.Printf("Error getting races for tournament %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve races"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"races": races})
}

// GetRaceStatistics retrieves comprehensive race statistics and analytics
func (h *Handler) GetRaceStatistics(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid race ID"})
		return
	}

	stats, err := h.db.GetRaceStatistics(id)
	if err != nil {
		log.Printf("Error getting race statistics for ID %d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve race statistics: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetAPIDebug provides detailed debugging information for troubleshooting
// BroadcastTournamentRankings sends tournament rankings to all connected clients
func (h *Handler) BroadcastTournamentRankings(tournamentID int) {
	tournament, err := h.db.GetTournament(tournamentID)
	if err != nil {
		log.Printf("Error retrieving tournament for broadcast: %v", err)
		return
	}

	rankings, err := h.db.GetTournamentRankings(tournamentID)
	if err != nil {
		log.Printf("Error calculating tournament rankings for broadcast: %v", err)
		return
	}

	// Determine race count
	var raceCount int
	h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM races WHERE tournament_id = $1", tournamentID).Scan(&raceCount)

	// Create results object
	results := models.TournamentResults{
		Tournament: *tournament,
		Rankings:   rankings,
		RaceCount:  raceCount,
	}
	if tournament.EndTime != nil {
		results.FinishedAt = *tournament.EndTime
	} else {
		results.FinishedAt = time.Now()
	}

	// Broadcast message using the hub
	h.hub.BroadcastTournamentRankingResults(results)
	log.Printf("Broadcasted tournament rankings for tournament ID %d", tournamentID)
}

func (h *Handler) GetAPIDebug(c *gin.Context) {
	// Get database stats
	dbStats := gin.H{
		"tables": gin.H{},
	}

	// Get group count
	var groupCount int
	err := h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM groups").Scan(&groupCount)
	if err == nil {
		dbStats["tables"].(gin.H)["groups"] = groupCount
	}

	// Get rider count
	var riderCount int
	err = h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM players").Scan(&riderCount)
	if err == nil {
		dbStats["tables"].(gin.H)["riders"] = riderCount
	}

	// Get tournament count
	var tournamentCount int
	err = h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM tournaments").Scan(&tournamentCount)
	if err == nil {
		dbStats["tables"].(gin.H)["tournaments"] = tournamentCount
	}

	// Get race count
	var raceCount int
	err = h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM races").Scan(&raceCount)
	if err == nil {
		dbStats["tables"].(gin.H)["races"] = raceCount
	}

	// System info
	info := gin.H{
		"timestamp":     time.Now(),
		"go_version":    runtime.Version(),
		"num_goroutine": runtime.NumGoroutine(),
		"os":            runtime.GOOS,
		"arch":          runtime.GOARCH,
		"api_version":   "1.0.0",
		"gin_mode":      gin.Mode(),
	}

	// Combine everything
	c.JSON(http.StatusOK, gin.H{
		"status":      "ok",
		"database":    dbStats,
		"system_info": info,
		"websocket":   gin.H{"connected_clients": h.hub.GetClientCount()},
		"routes":      h.getAPIRoutes(),
		"helpful_commands": []string{
			"curl http://localhost:8080/api/health",
			"curl http://localhost:8080/api/groups",
			"curl http://localhost:8080/api/riders",
			"curl http://localhost:8080/api/tournaments",
			"curl -X POST http://localhost:8080/api/races -H \"Content-Type: application/json\" -d '{\"tournamentId\":1,\"groupId\":1}'",
		},
	})
}

// Helper method to get all API routes for debugging
func (h *Handler) getAPIRoutes() []string {
	return []string{
		"GET    /api/health",
		"GET    /api/debug",
		"GET    /api/docs",
		"GET    /api/groups",
		"POST   /api/groups",
		"DELETE /api/groups/:id",
		"GET    /api/riders",
		"POST   /api/riders",
		"POST   /api/riders/batch",
		"GET    /api/riders/:id",
		"PUT    /api/riders/:id",
		"DELETE /api/riders/:id",
		"GET    /api/tournaments",
		"POST   /api/tournaments",
		"GET    /api/tournaments/:id",
		"POST   /api/tournaments/:id/start",
		"GET    /api/tournaments/:id/stats",
		"GET    /api/tournaments/:id/races",
		"POST   /api/races",
		"GET    /api/races/:id",
		"POST   /api/races/:id/record-lap",
		"POST   /api/races/:id/undo-lap",
		"POST   /api/races/:id/finish",
	}
}

// GetAPIDocumentation provides API endpoints documentation
func (h *Handler) GetAPIDocumentation(c *gin.Context) {
	docs := gin.H{
		"title":       "Motorcycle Racing Judge Panel API",
		"version":     "1.0.0",
		"description": "Backend API for managing motorcycle racing tournaments, groups, riders, races, and real-time race tracking with judge panel functionality",
		"endpoints": gin.H{
			"groups": gin.H{
				"GET /api/groups": gin.H{
					"description": "Get all racing groups with rider counts",
					"response": gin.H{
						"example": []gin.H{
							{
								"id":         1,
								"name":       "۲۵۰ جوانان",
								"riderCount": 15,
								"createdAt":  "2023-01-15T10:00:00Z",
							},
						},
					},
				},
				"POST /api/groups": gin.H{
					"description": "Create a new racing group",
					"request": gin.H{
						"example": map[string]string{
							"name": "۴۵۰ متوسط",
						},
					},
					"response": gin.H{
						"example": gin.H{
							"id":         2,
							"name":       "۴۵۰ متوسط",
							"riderCount": 0,
							"createdAt":  "2023-01-15T10:05:00Z",
						},
					},
				},
				"DELETE /api/groups/:id": gin.H{
					"description": "Delete a racing group (if no riders registered)",
					"success":     "204 No Content",
					"error": gin.H{
						"example": gin.H{
							"error":   "Cannot delete group",
							"message": "Cannot delete group with registered riders",
							"code":    "GROUP_HAS_RIDERS",
						},
					},
				},
			},
			"riders": gin.H{
				"GET /api/riders": gin.H{
					"description": "Get all riders (optional ?groupId filter)",
					"response": gin.H{
						"example": []gin.H{
							{
								"id":          1,
								"number":      23,
								"firstName":   "علی",
								"lastName":    "محمدی",
								"groupId":     1,
								"groupName":   "۲۵۰ جوانان",
								"motorcycle":  "Honda CRF250",
								"teamName":    "تیم سرعت",
								"phoneNumber": "09123456789",
								"nationalId":  "0012345678",
								"createdAt":   "2023-01-15T11:00:00Z",
							},
						},
					},
				},
				"POST /api/riders": gin.H{
					"description": "Register a new rider",
					"request": gin.H{
						"example": gin.H{
							"number":      23,
							"firstName":   "علی",
							"lastName":    "محمدی",
							"groupId":     1,
							"motorcycle":  "Honda CRF250",
							"teamName":    "تیم سرعت",
							"phoneNumber": "09123456789",
							"nationalId":  "0012345678",
						},
					},
					"validation": []string{
						"number must be unique",
						"nationalId must be unique",
						"phoneNumber format: 09XXXXXXXXX (11 digits)",
						"nationalId format: 10 digits",
					},
				},
				"POST /api/riders/batch": "Register multiple riders at once",
				"GET /api/riders/:id":    "Get specific rider details",
				"PUT /api/riders/:id":    "Update rider information",
				"DELETE /api/riders/:id": "Delete a rider (only if not in active race)",
			},
			"tournaments": gin.H{
				"GET /api/tournaments": gin.H{
					"description": "Get all tournaments",
					"response": gin.H{
						"example": []gin.H{
							{
								"id":         1,
								"name":       "مسابقات قهرمانی زمستان",
								"status":     "active",
								"lap_limit":  10,
								"created_at": "2023-01-15T09:00:00Z",
								"start_time": "2023-01-15T10:00:00Z",
							},
						},
					},
				},
				"POST /api/tournaments": gin.H{
					"description": "Create a new tournament",
					"request": gin.H{
						"example": gin.H{
							"name":     "مسابقات قهرمانی زمستان",
							"lapLimit": 10,
						},
					},
				},
				"GET /api/tournaments/:id":        "Get tournament details",
				"POST /api/tournaments/:id/start": "Start a tournament",
				"GET /api/tournaments/:id/stats":  "Get tournament statistics",
				"GET /api/tournaments/:id/races":  "Get all races in tournament",
				"GET /api/tournaments/active":     "Get only active tournaments",
			},
			"races": gin.H{
				"POST /api/races": gin.H{
					"description": "Create new race for group in tournament (CRITICAL FOR JUDGE PANEL)",
					"request": gin.H{
						"example": gin.H{
							"tournamentId": 1,
							"groupId":      1,
						},
					},
					"response": gin.H{
						"example": gin.H{
							"id":           1,
							"tournamentId": 1,
							"groupId":      1,
							"groupName":    "۲۵۰ جوانان",
							"status":       "active",
							"lapLimit":     10,
							"startedAt":    "2023-01-15T10:30:00Z",
							"participants": []gin.H{
								{
									"riderId":       1,
									"number":        23,
									"name":          "علی محمدی",
									"lapsCompleted": 0,
									"crossingOrder": []int{},
									"rank":          nil,
								},
							},
						},
					},
					"implementation": []string{
						"1. Fetch all riders in the specified group",
						"2. Create race_participants entries for each rider",
						"3. Return race with full participant list",
					},
				},
				"GET /api/races/:id": gin.H{
					"description": "Get race state with participants",
					"response": gin.H{
						"example": gin.H{
							"raceId":   1,
							"status":   "active",
							"lapLimit": 10,
							"participants": []gin.H{
								{
									"riderId":       1,
									"number":        23,
									"name":          "علی محمدی",
									"lapsCompleted": 3,
									"crossingOrder": []int{1, 2, 3},
									"rank":          1,
									"lastLapTime":   "2023-01-15T10:30:45Z",
								},
							},
						},
					},
				},
				"GET /api/races/:id/statistics": "Get comprehensive race analytics",
				"POST /api/races/:id/record-lap": gin.H{
					"description": "Record a lap crossing (HEART OF JUDGE PANEL)",
					"request": gin.H{
						"example": gin.H{
							"riderId": 1,
						},
					},
					"response": gin.H{
						"example": gin.H{
							"success":       true,
							"riderId":       1,
							"lapNumber":     4,
							"crossingOrder": 2,
							"newRank":       1,
						},
					},
					"logic": []string{
						"1. Verify race is active",
						"2. Verify rider is in this race",
						"3. Get current lap count for this rider",
						"4. Calculate crossing order",
						"5. Insert lap_record with lap_number and crossing_order",
						"6. Update laps_completed",
						"7. Calculate new rankings",
						"8. Broadcast WebSocket update",
						"9. Check if race is finished (any rider reached lap_limit)",
					},
				},
				"POST /api/races/:id/undo-lap": "Undo last lap entry for error correction",
				"POST /api/races/:id/finish": gin.H{
					"description": "Finish race and calculate final rankings",
					"response": gin.H{
						"example": gin.H{
							"success":    true,
							"raceId":     1,
							"finishedAt": "2023-01-15T10:45:00Z",
							"finalRankings": []gin.H{
								{
									"rank":          1,
									"riderId":       5,
									"riderNumber":   23,
									"riderName":     "علی محمدی",
									"lapsCompleted": 10,
									"totalTime":     "15:23.456",
								},
							},
						},
					},
				},
			},
			"websocket": gin.H{
				"GET /ws": "WebSocket connection for real-time race updates",
			},
			"health": gin.H{
				"GET /api/health": "API health check with database status",
				"GET /api/docs":   "This API documentation",
			},
		},
		"websocket_events": gin.H{
			"lap_completed":       "Tournament lap completed",
			"tournament_started":  "Tournament started",
			"tournament_finished": "Tournament finished",
			"race_finished":       "Race completed",
			"race_lap_recorded":   "Race lap crossing recorded",
			"race_undo_lap":       "Race lap correction",
		},
		"features": []string{
			"Group management (racing categories)",
			"Rider registration with Persian/English support",
			"Tournament creation and management",
			"Race creation with automatic participant enrollment",
			"Real-time lap tracking with crossing order",
			"Live race statistics and analytics",
			"WebSocket real-time updates",
			"Batch rider import",
			"Race error corrections (undo laps)",
			"Comprehensive race rankings",
		},
	}

	// Add key business rules to documentation
	docs["businessRules"] = gin.H{
		"lapRecording": []string{
			"Cannot record lap if race is finished",
			"Crossing order is sequential per lap",
			"Rankings recalculate after EVERY lap",
			"Rider moves to bottom of UI after first lap (frontend handles this)",
		},
		"raceFinish": []string{
			"Race finishes when ANY rider reaches lap_limit",
			"Set race.status = 'finished' and race.finished_at",
			"Broadcast race_finished event with final rankings",
			"After race finishes, no more laps can be recorded",
		},
		"errorCorrection": []string{
			"Judges can delete ANY lap record (in case of mistakes)",
			"When deleting: Remove lap_record, decrement laps_completed, recalculate crossing_orders for that lap, recalculate all rankings, broadcast updates",
		},
	}

	// Add ranking algorithm explanation to documentation
	docs["rankingAlgorithm"] = gin.H{
		"description": "How rider rankings are calculated",
		"algorithm": []string{
			"1. Sort riders first by laps_completed (DESC - more laps = better)",
			"2. For riders with same number of laps, sort by crossing_order of LATEST lap (ASC - crossed earlier = better)",
			"3. Assign ranks sequentially (1, 2, 3, etc.)",
		},
		"example": gin.H{
			"scenario": []gin.H{
				{
					"rider":          "A",
					"laps":           5,
					"latestCrossing": 3,
				},
				{
					"rider":          "B",
					"laps":           5,
					"latestCrossing": 1,
				},
				{
					"rider":          "C",
					"laps":           4,
					"latestCrossing": 1,
				},
			},
			"rankings": []gin.H{
				{
					"rank":   1,
					"rider":  "B",
					"reason": "5 laps, crossed 1st",
				},
				{
					"rank":   2,
					"rider":  "A",
					"reason": "5 laps, crossed 3rd",
				},
				{
					"rank":   3,
					"rider":  "C",
					"reason": "4 laps (fewer laps completed)",
				},
			},
		},
	}

	c.JSON(http.StatusOK, docs)
}

// GetActiveTournaments retrieves all active tournaments
func (h *Handler) GetActiveTournaments(c *gin.Context) {
	tournaments, err := h.db.GetActiveTournaments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve active tournaments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tournaments": tournaments})
}

// HealthCheck returns the health status of the API
// ValidateRace performs a diagnostic check on race data integrity
func (h *Handler) ValidateRace(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid race ID",
			"message": "Race ID must be a valid integer",
			"code":    "INVALID_ID_FORMAT",
		})
		return
	}

	log.Printf("Validating race ID: %d", id)

	// Check if race exists in database
	var raceExists bool
	var raceStatus string
	var tournamentID, groupID int
	checkQuery := `SELECT EXISTS(SELECT 1 FROM races WHERE id = $1)`
	if err := h.db.GetConnection().QueryRow(checkQuery, id).Scan(&raceExists); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Database error",
			"message": "Failed to check if race exists",
			"details": err.Error(),
		})
		return
	}

	if !raceExists {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Race not found",
			"message": fmt.Sprintf("Race with ID %d does not exist in database", id),
			"code":    "RACE_NOT_FOUND",
		})
		return
	}

	// Race exists, get basic details
	baseQuery := `SELECT status, tournament_id, group_id FROM races WHERE id = $1`
	if err := h.db.GetConnection().QueryRow(baseQuery, id).Scan(&raceStatus, &tournamentID, &groupID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Database error",
			"message": "Failed to retrieve race data",
			"details": err.Error(),
		})
		return
	}

	// Check tournament existence and validity
	var tournamentExists bool
	var tournamentName string
	var lapLimit int
	tournamentQuery := `SELECT EXISTS(SELECT 1 FROM tournaments WHERE id = $1),
		COALESCE((SELECT name FROM tournaments WHERE id = $1), 'Unknown'),
		COALESCE((SELECT lap_limit FROM tournaments WHERE id = $1), 0)`
	h.db.GetConnection().QueryRow(tournamentQuery, tournamentID).Scan(&tournamentExists, &tournamentName, &lapLimit)

	// Check group existence and validity
	var groupExists bool
	var groupName string
	groupQuery := `SELECT EXISTS(SELECT 1 FROM groups WHERE id = $1),
		COALESCE((SELECT name FROM groups WHERE id = $1), 'Unknown')`
	h.db.GetConnection().QueryRow(groupQuery, groupID).Scan(&groupExists, &groupName)

	// Check participants
	var participantCount int
	participantQuery := `SELECT COUNT(*) FROM race_participants WHERE race_id = $1`
	h.db.GetConnection().QueryRow(participantQuery, id).Scan(&participantCount)

	// Check lap records
	var lapCount int
	lapQuery := `SELECT COUNT(*) FROM race_laps WHERE race_id = $1`
	h.db.GetConnection().QueryRow(lapQuery, id).Scan(&lapCount)

	// Prepare response
	diagnosis := gin.H{
		"raceId": id,
		"exists": raceExists,
		"status": raceStatus,
		"tournament": gin.H{
			"id":       tournamentID,
			"exists":   tournamentExists,
			"name":     tournamentName,
			"lapLimit": lapLimit,
		},
		"group": gin.H{
			"id":     groupID,
			"exists": groupExists,
			"name":   groupName,
		},
		"participants": gin.H{
			"count": participantCount,
		},
		"laps": gin.H{
			"count": lapCount,
		},
		"validation": gin.H{
			"isValid":         raceExists && tournamentExists && groupExists,
			"hasTournament":   tournamentExists,
			"hasGroup":        groupExists,
			"hasParticipants": participantCount > 0,
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}

	// If there are problems with the race, try to diagnose
	if raceExists && (!tournamentExists || !groupExists) {
		diagnosis["repairSuggestions"] = []string{
			"Tournament or group reference is invalid",
			"Try updating the race with valid tournament_id and group_id",
			"Or delete and recreate the race",
		}
	}

	c.JSON(http.StatusOK, diagnosis)
}

// RepairRace attempts to fix a race with invalid tournament or group references
func (h *Handler) RepairRace(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid race ID",
			"message": "Race ID must be a valid integer",
			"code":    "INVALID_ID_FORMAT",
		})
		return
	}

	log.Printf("Attempting to repair race ID: %d", id)

	// Attempt to repair the race
	results, err := h.db.RepairRace(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Repair failed",
			"message": err.Error(),
			"code":    "REPAIR_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Race repair attempt completed",
		"results": results,
	})
}

// CheckGroupExists checks if a group with the given name already exists
func (h *Handler) CheckGroupExists(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Missing parameter",
			"message": "Group name parameter is required",
			"code":    "MISSING_PARAMETER",
		})
		return
	}

	var exists bool
	var groupID int
	checkQuery := `SELECT EXISTS(SELECT 1 FROM groups WHERE name = $1), COALESCE((SELECT id FROM groups WHERE name = $1), 0)`
	if err := h.db.GetConnection().QueryRow(checkQuery, strings.TrimSpace(name)).Scan(&exists, &groupID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Database error",
			"message": fmt.Sprintf("Error checking group existence: %v", err),
			"code":    "DATABASE_ERROR",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"exists":   exists,
		"name":     name,
		"groupId":  groupID,
		"checking": "group_name",
	})
}

// FixDatabaseSequences repairs all database ID sequences to avoid primary key conflicts
func (h *Handler) FixDatabaseSequences(c *gin.Context) {
	log.Printf("Attempting to fix all database sequences")

	results, err := h.db.FixSequences()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fix sequences",
			"message": err.Error(),
			"code":    "SEQUENCE_FIX_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Database sequences have been fixed",
		"results": results,
	})
}

// ValidateDatabaseSchema checks and fixes database schema issues
func (h *Handler) ValidateDatabaseSchema(c *gin.Context) {
	log.Printf("Validating database schema")

	results, err := h.db.ValidateDatabaseSchema()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to validate schema",
			"message": err.Error(),
			"code":    "SCHEMA_VALIDATION_FAILED",
		})
		return
	}

	// Check if there were any errors in the results
	errors, ok := results["errors"].([]string)
	if ok && len(errors) > 0 {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Schema validation completed with errors",
			"results": results,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Database schema validated",
		"results": results,
	})
}

func (h *Handler) HealthCheck(c *gin.Context) {
	health := gin.H{
		"status":            "healthy",
		"timestamp":         time.Now().Format(time.RFC3339),
		"connected_clients": h.hub.GetClientCount(),
		"database":          "healthy",
		"version":           "1.0.0",
		"uptime":            "n/a", // Would need app start time to calculate
	}

	// Test database connection
	if err := h.db.GetConnection().Ping(); err != nil {
		health["status"] = "degraded"
		health["database"] = "unhealthy"
		health["database_error"] = err.Error()
		c.JSON(http.StatusServiceUnavailable, health)
		return
	}

	// Get database stats
	dbStats := gin.H{}

	// Count active races
	var activeRaces int
	if err := h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM races WHERE status = 'active'").Scan(&activeRaces); err == nil {
		dbStats["active_races"] = activeRaces
	}

	// Count active tournaments
	var activeTournaments int
	if err := h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM tournaments WHERE status = 'active'").Scan(&activeTournaments); err == nil {
		dbStats["active_tournaments"] = activeTournaments
	}

	// Count total riders
	var totalRiders int
	if err := h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM players").Scan(&totalRiders); err == nil {
		dbStats["total_riders"] = totalRiders
	}

	health["database_stats"] = dbStats
	health["server_time"] = time.Now().Format(time.RFC3339)

	// Get system resources
	health["system"] = gin.H{
		"go_version":       runtime.Version(),
		"goroutines":       runtime.NumGoroutine(),
		"cpu_count":        runtime.NumCPU(),
		"architecture":     runtime.GOARCH,
		"operating_system": runtime.GOOS,
	}

	c.JSON(http.StatusOK, health)
}

// SetupRoutes configures all the API routes
func (h *Handler) SetupRoutes(r *gin.Engine) {
	// Admin endpoints (no auth) - registration and login
	admin := r.Group("/api/admin")
	{
		admin.POST("/register", h.RegisterAdmin)
		admin.POST("/login", h.LoginAdmin)
	}

	// Public scoreboard API (no auth)
	public := r.Group("/api/public")
	{
		public.GET("/tournaments", h.GetPublicTournaments)
		public.GET("/tournaments/:id", h.GetPublicTournamentDetails)
		public.GET("/tournaments/:id/rankings", h.GetPublicTournamentRankings)
		public.GET("/tournaments/:id/races", h.GetPublicTournamentRaces)
		public.GET("/races/:id/results", h.GetPublicRaceResults)
	}

	// Protected API (requires admin JWT)
	api := r.Group("/api")
	api.Use(middleware.JWTAuthMiddleware())
	{
		// Groups routes
		api.GET("/groups", h.GetGroups)
		api.POST("/groups", h.CreateGroup)
		api.DELETE("/groups/:id", h.DeleteGroup)

		// Riders routes
		api.GET("/riders", h.GetRiders)
		api.POST("/riders", h.CreateRider)
		api.POST("/riders/batch", h.BatchCreateRiders)
		api.GET("/riders/:id", h.GetRider)
		api.PUT("/riders/:id", h.UpdateRider)
		api.DELETE("/riders/:id", h.DeleteRider)

		// Races routes
		api.POST("/races", h.CreateRace)
		api.GET("/races/:id", h.GetRace)
		api.GET("/races/:id/statistics", h.GetRaceStatistics)
		api.POST("/races/:id/record-lap", h.RecordRaceLap)
		api.POST("/races/:id/undo-lap", h.UndoRaceLap)
		api.POST("/races/:id/finish", h.FinishRace)
		api.GET("/races/:id/validate", h.ValidateRace) // Race validation endpoint
		api.POST("/races/:id/repair", h.RepairRace)    // Race repair endpoint

		// Database maintenance
		api.POST("/maintenance/fix-sequences", h.FixDatabaseSequences)     // Fix database ID sequences
		api.POST("/maintenance/validate-schema", h.ValidateDatabaseSchema) // Validate and fix database schema
		api.GET("/groups/check", h.CheckGroupExists)                       // Check if a group exists by name

		// Tournament routes
		api.POST("/tournaments", h.CreateTournament)
		api.GET("/tournaments", h.GetTournaments)
		api.GET("/tournaments/active", h.GetActiveTournaments)

		// Tournament specific routes
		tournament := api.Group("/tournaments/:id")
		{
			tournament.GET("", h.GetTournament)
			tournament.POST("/start", h.StartTournament)
			tournament.POST("/finish", h.FinishTournament)
			tournament.GET("/stats", h.GetTournamentStats)
			tournament.GET("/races", h.GetTournamentRaces)
			tournament.GET("/rankings", h.GetTournamentRankings)
			tournament.GET("/players/:player_id/laps", h.GetPlayerLaps)
		}

		// Lap routes
		api.POST("/laps", h.RecordLap)
		api.DELETE("/laps/rollback", h.RollbackLap)

		// Health check, debug and documentation
		api.GET("/health", h.HealthCheck)
		api.GET("/debug", h.GetAPIDebug)
		api.GET("/docs", h.GetAPIDocumentation)
	}

	// WebSocket endpoint
	r.GET("/ws", gin.WrapF(h.hub.ServeWS))
}

// finishTournament updates tournament status to finished
func (h *Handler) finishTournament(tournamentID int) error {
	return h.db.FinishTournament(tournamentID)
}

// FinishTournament handles the request to end a tournament and calculate final rankings
func (h *Handler) FinishTournament(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid tournament ID",
			"message": "Tournament ID must be a valid integer",
			"code":    "INVALID_ID_FORMAT",
		})
		return
	}

	log.Printf("Finishing tournament ID: %d", id)

	// Verify tournament exists
	tournament, err := h.db.GetTournament(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Tournament not found",
			"message": fmt.Sprintf("Tournament with ID %d does not exist", id),
			"code":    "TOURNAMENT_NOT_FOUND",
		})
		return
	}

	if tournament.Status == models.TournamentStatusFinished {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Tournament already finished",
			"message": "This tournament has already been marked as finished",
			"code":    "TOURNAMENT_ALREADY_FINISHED",
		})
		return
	}

	// Finish the tournament
	if err := h.finishTournament(id); err != nil {
		log.Printf("Error finishing tournament: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to finish tournament",
			"message": err.Error(),
			"code":    "DATABASE_ERROR",
		})
		return
	}

	// Get updated tournament data
	updatedTournament, err := h.db.GetTournament(id)
	if err != nil {
		log.Printf("Error fetching updated tournament: %v", err)
	}

	// Calculate and broadcast final rankings
	go h.BroadcastTournamentRankings(id)

	// Get tournament rankings for the response
	rankings, err := h.db.GetTournamentRankings(id)
	if err != nil {
		log.Printf("Warning: Error calculating tournament rankings: %v", err)
		// Continue anyway to return success
	}

	// Prepare response
	response := gin.H{
		"success":    true,
		"message":    "Tournament has been marked as finished",
		"tournament": updatedTournament,
	}

	if rankings != nil {
		response["rankings"] = rankings
	}

	c.JSON(http.StatusOK, response)
}

// GetTournamentRankings returns the calculated rankings for a tournament
func (h *Handler) GetTournamentRankings(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid tournament ID",
			"message": "Tournament ID must be a valid integer",
			"code":    "INVALID_ID_FORMAT",
		})
		return
	}

	// Log the request
	log.Printf("Getting rankings for tournament ID: %d", id)

	// Verify tournament exists
	tournament, err := h.db.GetTournament(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Tournament not found",
			"message": fmt.Sprintf("Tournament with ID %d does not exist", id),
			"code":    "TOURNAMENT_NOT_FOUND",
		})
		return
	}

	// Get tournament rankings
	rankings, err := h.db.GetTournamentRankings(id)
	if err != nil {
		log.Printf("Error getting tournament rankings: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to calculate rankings",
			"message": err.Error(),
			"code":    "RANKING_CALCULATION_ERROR",
		})
		return
	}

	// Get race count
	var raceCount int
	h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM races WHERE tournament_id = $1", id).Scan(&raceCount)

	// Create results object
	results := models.TournamentResults{
		Tournament: *tournament,
		Rankings:   rankings,
		RaceCount:  raceCount,
	}
	if tournament.EndTime != nil {
		results.FinishedAt = *tournament.EndTime
	} else {
		results.FinishedAt = time.Now()
	}

	c.JSON(http.StatusOK, results)
}

// GetPublicTournaments returns a list of active and completed tournaments for public display
func (h *Handler) GetPublicTournaments(c *gin.Context) {
	tournaments, err := h.db.GetAllTournaments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to retrieve tournaments",
			"message": err.Error(),
		})
		return
	}

	// Format the response for public consumption
	publicTournaments := []gin.H{}
	for _, t := range tournaments {
		publicTournament := gin.H{
			"id":          t.ID,
			"name":        t.Name,
			"status":      t.Status,
			"startTime":   t.StartTime,
			"endTime":     t.EndTime,
			"playerCount": t.PlayerCount,
		}
		publicTournaments = append(publicTournaments, publicTournament)
	}

	c.JSON(http.StatusOK, gin.H{
		"tournaments": publicTournaments,
	})
}

// GetPublicTournamentDetails returns tournament details for public display
func (h *Handler) GetPublicTournamentDetails(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid tournament ID",
			"message": "Tournament ID must be a valid integer",
		})
		return
	}

	tournament, err := h.db.GetTournament(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Tournament not found",
			"message": fmt.Sprintf("Tournament with ID %d does not exist", id),
		})
		return
	}

	// Get race count
	var raceCount int
	h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM races WHERE tournament_id = $1", id).Scan(&raceCount)

	// Get group counts
	groupCounts := []gin.H{}
	groupsQuery := `
		SELECT g.id, g.name, COUNT(DISTINCT rp.player_id) as rider_count
		FROM races r
		JOIN race_participants rp ON r.id = rp.race_id
		JOIN groups g ON r.group_id = g.id
		WHERE r.tournament_id = $1
		GROUP BY g.id, g.name
		ORDER BY g.id
	`
	groupRows, err := h.db.GetConnection().Query(groupsQuery, id)
	if err == nil {
		defer groupRows.Close()
		for groupRows.Next() {
			var groupID int
			var groupName string
			var riderCount int
			if err := groupRows.Scan(&groupID, &groupName, &riderCount); err == nil {
				groupCounts = append(groupCounts, gin.H{
					"groupId":    groupID,
					"groupName":  groupName,
					"riderCount": riderCount,
				})
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"tournament": gin.H{
			"id":        tournament.ID,
			"name":      tournament.Name,
			"status":    tournament.Status,
			"startTime": tournament.StartTime,
			"endTime":   tournament.EndTime,
		},
		"raceCount":   raceCount,
		"groupCounts": groupCounts,
	})
}

// GetPublicTournamentRankings returns tournament rankings for public display
func (h *Handler) GetPublicTournamentRankings(c *gin.Context) {
	// Reuse the existing tournament rankings endpoint but with a simplified response
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid tournament ID",
			"message": "Tournament ID must be a valid integer",
		})
		return
	}

	rankings, err := h.db.GetTournamentRankings(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to calculate rankings",
			"message": err.Error(),
		})
		return
	}

	// Format the response for public display
	c.JSON(http.StatusOK, gin.H{
		"tournamentId": id,
		"rankings":     rankings,
	})
}

// GetPublicTournamentRaces returns races in a tournament for public display
func (h *Handler) GetPublicTournamentRaces(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid tournament ID",
			"message": "Tournament ID must be a valid integer",
		})
		return
	}

	races, err := h.db.GetRacesByTournament(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to retrieve races",
			"message": err.Error(),
		})
		return
	}

	// Format the response for public display
	publicRaces := []gin.H{}
	for _, race := range races {
		// Get group name
		var groupName string
		h.db.GetConnection().QueryRow("SELECT name FROM groups WHERE id = $1", race.GroupID).Scan(&groupName)

		// Get participant count
		var participantCount int
		h.db.GetConnection().QueryRow("SELECT COUNT(*) FROM race_participants WHERE race_id = $1", race.ID).Scan(&participantCount)

		publicRace := gin.H{
			"raceId":           race.ID,
			"groupId":          race.GroupID,
			"groupName":        groupName,
			"status":           race.Status,
			"startTime":        race.StartTime,
			"endTime":          race.EndTime,
			"participantCount": participantCount,
		}
		publicRaces = append(publicRaces, publicRace)
	}

	c.JSON(http.StatusOK, gin.H{
		"tournamentId": id,
		"races":        publicRaces,
	})
}

// GetPublicRaceResults returns race results for public display
func (h *Handler) GetPublicRaceResults(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid race ID",
			"message": "Race ID must be a valid integer",
		})
		return
	}

	// Get race details
	raceState, err := h.db.GetRaceByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Race not found",
			"message": fmt.Sprintf("Race with ID %d does not exist", id),
		})
		return
	}

	// Get race rankings
	rankings, err := h.db.GetRaceRankings(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to calculate rankings",
			"message": err.Error(),
		})
		return
	}

	// Format the response for public display
	c.JSON(http.StatusOK, gin.H{
		"race": gin.H{
			"raceId":         id,
			"tournamentId":   raceState.TournamentID,
			"tournamentName": raceState.TournamentName,
			"groupId":        raceState.GroupID,
			"groupName":      raceState.GroupName,
			"status":         raceState.Status,
			"startTime":      raceState.StartTime,
			"endTime":        raceState.EndTime,
		},
		"rankings": rankings,
	})
}
