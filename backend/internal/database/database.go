package database

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"referee-backend/internal/models"

	_ "github.com/lib/pq"
)

// AdminExists returns true if any admin exists
func (db *DB) AdminExists() bool {
	var exists bool
	err := db.conn.QueryRow(`SELECT EXISTS(SELECT 1 FROM admins)`).Scan(&exists)
	return err == nil && exists
}

// CreateAdmin inserts a new admin user
func (db *DB) CreateAdmin(admin models.Admin) error {
	_, err := db.conn.Exec(`INSERT INTO admins (username, password_hash, created_at) VALUES ($1, $2, $3)`, admin.Username, admin.PasswordHash, admin.CreatedAt)
	return err
}

// CreateAdminWithHash inserts a new admin given username and password hash
func (db *DB) CreateAdminWithHash(username, passwordHash string, createdAt time.Time) error {
	_, err := db.conn.Exec(`INSERT INTO admins (username, password_hash, created_at) VALUES ($1, $2, $3)`, username, passwordHash, createdAt)
	return err
}

// GetAdminByUsername fetches an admin by username
func (db *DB) GetAdminByUsername(username string) (*models.Admin, error) {
	var admin models.Admin
	err := db.conn.QueryRow(`SELECT id, username, password_hash, created_at FROM admins WHERE username = $1`, username).Scan(&admin.ID, &admin.Username, &admin.PasswordHash, &admin.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

type DB struct {
	conn *sql.DB
}

// GetConnection returns the database connection for health checks
func (db *DB) GetConnection() *sql.DB {
	return db.conn
}

// New creates a new database connection
func New(resetSchema bool) (*DB, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://referee_user:referee_password@localhost:5432/referee_db?sslmode=disable"
	}

	conn, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}

	// Test the connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Initialize schema
	if err := db.initSchema(resetSchema); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return db, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

// initSchema creates the database tables
func (db *DB) initSchema(resetSchema bool) error {
	// Handle schema reset if requested
	if resetSchema {
		if err := db.resetSchema(); err != nil {
			return fmt.Errorf("failed to reset schema: %w", err)
		}
	} else {
		// Handle migration for existing databases
		if err := db.migrateSchema(); err != nil {
			return fmt.Errorf("failed to migrate schema: %w", err)
		}
	}

	// PostgreSQL schema with proper data types
	schema := `
	CREATE TABLE IF NOT EXISTS groups (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL UNIQUE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	-- Admin users for backend management
	CREATE TABLE IF NOT EXISTS admins (
		id SERIAL PRIMARY KEY,
		username VARCHAR(255) NOT NULL UNIQUE,
		password_hash VARCHAR(255) NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS players (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		last_name VARCHAR(255) NOT NULL,
		mobile_number VARCHAR(20),
		number INTEGER NOT NULL,
		motorcycle VARCHAR(100),
		group_id INTEGER,
		national_id VARCHAR(50) NOT NULL UNIQUE,
		sponsor VARCHAR(255),
		team_name VARCHAR(255),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL
	);

	CREATE TABLE IF NOT EXISTS tournaments (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		status VARCHAR(20) NOT NULL DEFAULT 'created',
		lap_limit INTEGER NOT NULL DEFAULT 10,
		start_time TIMESTAMP WITH TIME ZONE,
		end_time TIMESTAMP WITH TIME ZONE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS tournament_players (
		id SERIAL PRIMARY KEY,
		tournament_id INTEGER NOT NULL,
		player_id INTEGER NOT NULL,
		FOREIGN KEY (tournament_id) REFERENCES tournaments(id) ON DELETE CASCADE,
		FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE,
		UNIQUE(tournament_id, player_id)
	);

	CREATE TABLE IF NOT EXISTS races (
		id SERIAL PRIMARY KEY,
		tournament_id INTEGER NOT NULL,
		group_id INTEGER NOT NULL,
		status VARCHAR(20) NOT NULL DEFAULT 'active',
		start_time TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		end_time TIMESTAMP WITH TIME ZONE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (tournament_id) REFERENCES tournaments(id) ON DELETE CASCADE,
		FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
		CONSTRAINT valid_race_status CHECK (status IN ('active', 'finished'))
	);

	CREATE TABLE IF NOT EXISTS race_participants (
		id SERIAL PRIMARY KEY,
		race_id INTEGER NOT NULL,
		player_id INTEGER NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (race_id) REFERENCES races(id) ON DELETE CASCADE,
		FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE,
		UNIQUE(race_id, player_id)
	);

	CREATE TABLE IF NOT EXISTS race_laps (
		id SERIAL PRIMARY KEY,
		race_id INTEGER NOT NULL,
		player_id INTEGER NOT NULL,
		lap_number INTEGER NOT NULL,
		crossing_order INTEGER NOT NULL,
		timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (race_id) REFERENCES races(id) ON DELETE CASCADE,
		FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS laps (
		id SERIAL PRIMARY KEY,
		tournament_id INTEGER NOT NULL,
		player_id INTEGER NOT NULL,
		lap_number INTEGER NOT NULL,
		lap_time BIGINT NOT NULL, -- Duration in nanoseconds
		total_time BIGINT NOT NULL, -- Duration in nanoseconds
		timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (tournament_id) REFERENCES tournaments(id) ON DELETE CASCADE,
		FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_laps_tournament_player ON laps(tournament_id, player_id);
	CREATE INDEX IF NOT EXISTS idx_laps_timestamp ON laps(timestamp);
	CREATE INDEX IF NOT EXISTS idx_tournament_players_tournament ON tournament_players(tournament_id);
	CREATE INDEX IF NOT EXISTS idx_groups_name ON groups(name);
	CREATE INDEX IF NOT EXISTS idx_players_group ON players(group_id);
	CREATE INDEX IF NOT EXISTS idx_races_tournament ON races(tournament_id);
	CREATE INDEX IF NOT EXISTS idx_races_group ON races(group_id);
	CREATE INDEX IF NOT EXISTS idx_race_participants_race ON race_participants(race_id);
	CREATE INDEX IF NOT EXISTS idx_race_laps_race_player ON race_laps(race_id, player_id);
	CREATE INDEX IF NOT EXISTS idx_race_laps_crossing_order ON race_laps(race_id, crossing_order);
	`

	_, err := db.conn.Exec(schema)
	return err
}

// migrateSchema handles database migrations for existing databases
func (db *DB) migrateSchema() error {
	// First check if the players table exists
	var tableExists bool
	checkTableQuery := `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_name = 'players'
		)
	`
	err := db.conn.QueryRow(checkTableQuery).Scan(&tableExists)
	if err != nil || !tableExists {
		// If table doesn't exist, no migration needed
		return nil
	}

	// Check if we need to migrate the players table
	var columnExists bool
	checkColumnQuery := `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_name = 'players' AND column_name = 'group_id'
		)
	`
	err = db.conn.QueryRow(checkColumnQuery).Scan(&columnExists)
	if err != nil {
		return nil
	}

	if !columnExists {
		// Create groups table first
		_, err = db.conn.Exec(`
			CREATE TABLE IF NOT EXISTS groups (
				id SERIAL PRIMARY KEY,
				name VARCHAR(255) NOT NULL UNIQUE,
				created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
			)
		`)
		if err != nil {
			return fmt.Errorf("failed to create groups table: %w", err)
		}

		// Add group_id column to players table - without IF NOT EXISTS (older PostgreSQL)
		_, err = db.conn.Exec(`ALTER TABLE players ADD COLUMN group_id INTEGER`)
		if err != nil {
			// Column might already exist - continue
			log.Printf("Note: Could not add group_id column, it may already exist: %v", err)
		}

		// Check if foreign key exists
		var fkExists bool
		checkFKQuery := `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.table_constraints
				WHERE constraint_name = 'fk_players_group'
				AND table_name = 'players'
			)
		`
		err = db.conn.QueryRow(checkFKQuery).Scan(&fkExists)
		if err == nil && !fkExists {
			// Add foreign key constraint - without IF NOT EXISTS
			_, err = db.conn.Exec(`
				ALTER TABLE players ADD CONSTRAINT fk_players_group
				FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL
			`)
			if err != nil {
				log.Printf("Note: Could not add foreign key constraint: %v", err)
			}
		}

		// Check if old 'group' column exists
		var oldColumnExists bool
		checkOldColumnQuery := `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'players' AND column_name = 'group'
			)
		`
		err = db.conn.QueryRow(checkOldColumnQuery).Scan(&oldColumnExists)
		if err == nil && oldColumnExists {
			// Remove old group column - without IF EXISTS
			_, err = db.conn.Exec(`ALTER TABLE players DROP COLUMN "group"`)
			if err != nil {
				log.Printf("Note: Could not drop old 'group' column: %v", err)
			}
		}
	}

	return nil
}

// resetSchema drops and recreates all tables (for development)
func (db *DB) resetSchema() error {
	dropSQL := `
		DROP TABLE IF EXISTS race_laps CASCADE;
		DROP TABLE IF EXISTS race_participants CASCADE;
		DROP TABLE IF EXISTS races CASCADE;
		DROP TABLE IF EXISTS laps CASCADE;
		DROP TABLE IF EXISTS tournament_players CASCADE;
		DROP TABLE IF EXISTS tournaments CASCADE;
		DROP TABLE IF EXISTS players CASCADE;
		DROP TABLE IF EXISTS groups CASCADE;
		DROP TABLE IF EXISTS admins CASCADE;
	`
	_, err := db.conn.Exec(dropSQL)
	if err != nil {
		return fmt.Errorf("failed to drop tables: %w", err)
	}

	log.Println("Database schema reset completed")
	return nil
}

// CreatePlayer creates a new player
func (db *DB) CreatePlayer(player *models.Player) error {
	query := `
		INSERT INTO players (name, last_name, mobile_number, number, motorcycle, group_id, national_id, sponsor, team_name)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	log.Printf("Creating player: %s %s, number: %d, national_id: %s", player.Name, player.LastName, player.Number, player.NationalID)
	err := db.conn.QueryRow(query, player.Name, player.LastName, player.MobileNumber, player.Number, player.MotorcycleType, player.GroupID, player.NationalID, player.Sponsor, player.TeamName).Scan(&player.ID)
	if err != nil {
		log.Printf("Error creating player: %v", err)
		return err
	}

	return nil
}

// GetPlayer retrieves a player by ID
func (db *DB) GetPlayer(id int) (*models.Player, error) {
	query := `SELECT id, name, last_name, mobile_number, number, motorcycle, group_id, national_id, sponsor, team_name, created_at FROM players WHERE id = $1`

	player := &models.Player{}
	err := db.conn.QueryRow(query, id).Scan(
		&player.ID, &player.Name, &player.LastName, &player.MobileNumber, &player.Number,
		&player.MotorcycleType, &player.GroupID, &player.NationalID, &player.Sponsor, &player.TeamName, &player.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return player, nil
}

// CreateTournament creates a new tournament
func (db *DB) CreateTournament(tournament *models.Tournament) error {
	query := `
		INSERT INTO tournaments (name, status, lap_limit)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	log.Printf("Creating tournament: %s, lap_limit: %d", tournament.Name, tournament.LapLimit)
	err := db.conn.QueryRow(query, tournament.Name, models.TournamentStatusCreated, tournament.LapLimit).Scan(&tournament.ID)
	if err != nil {
		log.Printf("Error creating tournament: %v", err)
		return err
	}

	tournament.Status = models.TournamentStatusCreated
	return nil
}

// SetTournamentStartTime updates the start_time for an existing tournament
func (db *DB) SetTournamentStartTime(tournamentID int, startTime time.Time) error {
	query := `UPDATE tournaments SET start_time = $1 WHERE id = $2`
	_, err := db.conn.Exec(query, startTime, tournamentID)
	return err
}

// GetTournament retrieves a tournament by ID or creates it if it doesn't exist
func (db *DB) GetTournament(id int) (*models.Tournament, error) {
	query := `SELECT id, name, status, lap_limit, start_time, end_time, created_at FROM tournaments WHERE id = $1`

	tournament := &models.Tournament{}
	var startTime, endTime sql.NullTime

	err := db.conn.QueryRow(query, id).Scan(
		&tournament.ID, &tournament.Name, &tournament.Status, &tournament.LapLimit,
		&startTime, &endTime, &tournament.CreatedAt,
	)
	if err != nil {
		// If tournament doesn't exist, create it automatically
		if err == sql.ErrNoRows {
			log.Printf("Tournament with ID %d not found, auto-creating", id)
			newTournament := &models.Tournament{
				Name:     fmt.Sprintf("Auto-created Tournament %d", id),
				Status:   models.TournamentStatusCreated,
				LapLimit: 10,
			}

			tx, err := db.conn.Begin()
			if err != nil {
				return nil, err
			}
			defer func() {
				if err != nil {
					tx.Rollback()
				}
			}()

			err = tx.QueryRow(`INSERT INTO tournaments (name, status, lap_limit) VALUES ($1, $2, $3) RETURNING id`, newTournament.Name, models.TournamentStatusCreated, newTournament.LapLimit).Scan(&newTournament.ID)
			if err != nil {
				tx.Rollback()
				return nil, err
			}

			if err = tx.Commit(); err != nil {
				return nil, err
			}

			newTournament.CreatedAt = time.Now()
			return newTournament, nil
		}
		return nil, err
	}

	if startTime.Valid {
		tournament.StartTime = &startTime.Time
	}
	if endTime.Valid {
		tournament.EndTime = &endTime.Time
	}

	return tournament, nil
}

// AddPlayerToTournament adds a player to a tournament
func (db *DB) AddPlayerToTournament(tournamentID, playerID int) error {
	query := `INSERT INTO tournament_players (tournament_id, player_id) VALUES ($1, $2)`
	log.Printf("Adding player %d to tournament %d", playerID, tournamentID)
	_, err := db.conn.Exec(query, tournamentID, playerID)
	if err != nil {
		log.Printf("Error adding player to tournament: %v", err)
	}
	return err
}

// GetTournamentPlayers retrieves all players in a tournament
func (db *DB) GetTournamentPlayers(tournamentID int) ([]models.Player, error) {
	query := `
		SELECT p.id, p.name, p.last_name, p.mobile_number, p.number, p.motorcycle, p.group_id, p.national_id, p.sponsor, p.team_name, p.created_at
		FROM players p
		JOIN tournament_players tp ON p.id = tp.player_id
		WHERE tp.tournament_id = $1
		ORDER BY p.number
	`

	rows, err := db.conn.Query(query, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []models.Player
	for rows.Next() {
		var player models.Player
		err := rows.Scan(
			&player.ID, &player.Name, &player.LastName, &player.MobileNumber, &player.Number,
			&player.MotorcycleType, &player.GroupID, &player.NationalID, &player.Sponsor, &player.TeamName, &player.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		players = append(players, player)
	}

	return players, nil
}

// StartTournament updates tournament status to active and sets start time.
// If startTime is nil, the current time will be used.
func (db *DB) StartTournament(tournamentID int, startTime *time.Time) error {
	query := `UPDATE tournaments SET status = $1, start_time = COALESCE($2, now()) WHERE id = $3`
	_, err := db.conn.Exec(query, models.TournamentStatusActive, startTime, tournamentID)
	return err
}

// RecordLap records a new lap for a player
func (db *DB) RecordLap(tournamentID, playerID int, startTime time.Time) (*models.Lap, error) {
	// Get the current lap number for this player
	lapCountQuery := `SELECT COUNT(*) FROM laps WHERE tournament_id = $1 AND player_id = $2`
	var lapCount int
	err := db.conn.QueryRow(lapCountQuery, tournamentID, playerID).Scan(&lapCount)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	totalTime := now.Sub(startTime)

	// Get previous lap time to calculate this lap's duration
	var lapTime time.Duration
	if lapCount == 0 {
		// First lap - time from tournament start
		lapTime = totalTime
	} else {
		// Get the previous lap's total time
		prevLapQuery := `
			SELECT total_time FROM laps
			WHERE tournament_id = $1 AND player_id = $2
			ORDER BY lap_number DESC LIMIT 1
		`
		var prevTotalTimeNs int64
		err := db.conn.QueryRow(prevLapQuery, tournamentID, playerID).Scan(&prevTotalTimeNs)
		if err != nil {
			return nil, err
		}
		prevTotalTime := time.Duration(prevTotalTimeNs)
		lapTime = totalTime - prevTotalTime
	}

	// Insert the new lap
	query := `
		INSERT INTO laps (tournament_id, player_id, lap_number, lap_time, total_time, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	var lapID int
	err = db.conn.QueryRow(query, tournamentID, playerID, lapCount+1, int64(lapTime), int64(totalTime), now).Scan(&lapID)
	if err != nil {
		return nil, err
	}

	lap := &models.Lap{
		ID:           lapID,
		TournamentID: tournamentID,
		PlayerID:     playerID,
		LapNumber:    lapCount + 1,
		LapTime:      lapTime,
		TotalTime:    totalTime,
		Timestamp:    now,
	}

	return lap, nil
}

// GetPlayerLaps retrieves all laps for a specific player in a tournament
func (db *DB) GetPlayerLaps(tournamentID, playerID int) ([]models.Lap, error) {
	query := `
		SELECT id, tournament_id, player_id, lap_number, lap_time, total_time, timestamp
		FROM laps
		WHERE tournament_id = $1 AND player_id = $2
		ORDER BY lap_number
	`

	rows, err := db.conn.Query(query, tournamentID, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var laps []models.Lap
	for rows.Next() {
		var lap models.Lap
		var lapTimeNs, totalTimeNs int64

		err := rows.Scan(
			&lap.ID, &lap.TournamentID, &lap.PlayerID, &lap.LapNumber,
			&lapTimeNs, &totalTimeNs, &lap.Timestamp,
		)
		if err != nil {
			return nil, err
		}

		lap.LapTime = time.Duration(lapTimeNs)
		lap.TotalTime = time.Duration(totalTimeNs)
		laps = append(laps, lap)
	}

	return laps, nil
}

// GetTournamentStats retrieves comprehensive statistics for a tournament
func (db *DB) GetTournamentStats(tournamentID int) (*models.TournamentStats, error) {
	log.Printf("Getting tournament stats for tournament %d", tournamentID)
	// Get tournament info
	tournament, err := db.GetTournament(tournamentID)
	if err != nil {
		log.Printf("Error getting tournament %d: %v", tournamentID, err)
		return nil, err
	}

	// Get all players in tournament
	players, err := db.GetTournamentPlayers(tournamentID)
	if err != nil {
		log.Printf("Error getting players for tournament %d: %v", tournamentID, err)
		return nil, err
	}

	stats := &models.TournamentStats{
		Tournament: *tournament,
		Players:    make([]models.PlayerStats, 0, len(players)),
	}

	// Calculate stats for each player
	for _, player := range players {
		laps, err := db.GetPlayerLaps(tournamentID, player.ID)
		if err != nil {
			continue
		}

		playerStats := models.PlayerStats{
			Player:   player,
			LapCount: len(laps),
		}

		if len(laps) > 0 {
			// Calculate best lap time and average
			var totalLapTime time.Duration
			playerStats.BestLapTime = laps[0].LapTime

			for _, lap := range laps {
				if lap.LapTime < playerStats.BestLapTime {
					playerStats.BestLapTime = lap.LapTime
				}
				totalLapTime += lap.LapTime
				playerStats.LastLapTime = lap.LapTime
			}

			playerStats.TotalTime = laps[len(laps)-1].TotalTime
			playerStats.AverageLap = totalLapTime / time.Duration(len(laps))

			// Update tournament fastest lap
			if stats.FastestLap == 0 || playerStats.BestLapTime < stats.FastestLap {
				stats.FastestLap = playerStats.BestLapTime
				stats.FastestPlayer = player.Name + " " + player.LastName
			}
		}

		stats.Players = append(stats.Players, playerStats)
		stats.TotalLaps += playerStats.LapCount
	}

	// Sort players by lap count (descending) then by total time (ascending)
	for i := 0; i < len(stats.Players); i++ {
		for j := i + 1; j < len(stats.Players); j++ {
			if stats.Players[i].LapCount < stats.Players[j].LapCount ||
				(stats.Players[i].LapCount == stats.Players[j].LapCount &&
					stats.Players[i].TotalTime > stats.Players[j].TotalTime) {
				stats.Players[i], stats.Players[j] = stats.Players[j], stats.Players[i]
			}
		}
	}

	// Assign positions
	for i := range stats.Players {
		stats.Players[i].Position = i + 1
	}

	if len(stats.Players) > 0 {
		stats.LeaderLaps = stats.Players[0].LapCount
	}

	return stats, nil
}

// GetActiveTournaments retrieves all active tournaments
func (db *DB) GetActiveTournaments() ([]models.Tournament, error) {
	query := `SELECT id, name, status, lap_limit, start_time, end_time, created_at FROM tournaments WHERE status = $1`

	rows, err := db.conn.Query(query, models.TournamentStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tournaments []models.Tournament
	for rows.Next() {
		var tournament models.Tournament
		var startTime, endTime sql.NullTime

		err := rows.Scan(
			&tournament.ID, &tournament.Name, &tournament.Status, &tournament.LapLimit,
			&startTime, &endTime, &tournament.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if startTime.Valid {
			tournament.StartTime = &startTime.Time
		}
		if endTime.Valid {
			tournament.EndTime = &endTime.Time
		}

		tournaments = append(tournaments, tournament)
	}

	return tournaments, nil
}

// GetAllTournaments retrieves all tournaments
func (db *DB) GetAllTournaments() ([]models.Tournament, error) {
	query := `
		SELECT t.id, t.name, t.status, t.lap_limit, t.start_time, t.end_time, t.created_at,
		       COUNT(tp.player_id) as player_count
		FROM tournaments t
		LEFT JOIN tournament_players tp ON t.id = tp.tournament_id
		GROUP BY t.id, t.name, t.status, t.lap_limit, t.start_time, t.end_time, t.created_at
		ORDER BY t.created_at DESC
	`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tournaments []models.Tournament
	for rows.Next() {
		var tournament models.Tournament
		var startTime, endTime sql.NullTime

		err := rows.Scan(
			&tournament.ID, &tournament.Name, &tournament.Status, &tournament.LapLimit,
			&startTime, &endTime, &tournament.CreatedAt, &tournament.PlayerCount,
		)
		if err != nil {
			return nil, err
		}

		if startTime.Valid {
			tournament.StartTime = &startTime.Time
		}
		if endTime.Valid {
			tournament.EndTime = &endTime.Time
		}

		tournaments = append(tournaments, tournament)
	}

	return tournaments, nil
}

// RollbackLastLap removes the most recent lap for a player in a tournament
func (db *DB) RollbackLastLap(tournamentID, playerID int) (*models.Lap, error) {
	// Get the most recent lap for this player
	query := `
		SELECT id, tournament_id, player_id, lap_number, lap_time, total_time, timestamp
		FROM laps
		WHERE tournament_id = $1 AND player_id = $2
		ORDER BY lap_number DESC LIMIT 1
	`

	var lap models.Lap
	var lapTimeNs, totalTimeNs int64

	err := db.conn.QueryRow(query, tournamentID, playerID).Scan(
		&lap.ID, &lap.TournamentID, &lap.PlayerID, &lap.LapNumber,
		&lapTimeNs, &totalTimeNs, &lap.Timestamp,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no laps found for player")
		}
		return nil, err
	}

	lap.LapTime = time.Duration(lapTimeNs)
	lap.TotalTime = time.Duration(totalTimeNs)

	// Delete the lap
	deleteQuery := `DELETE FROM laps WHERE id = $1`
	_, err = db.conn.Exec(deleteQuery, lap.ID)
	if err != nil {
		return nil, err
	}

	return &lap, nil
}

// FinishTournament updates tournament status to finished
func (db *DB) FinishTournament(tournamentID int) error {
	// Start transaction
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Check if tournament exists and is active
	var status string
	statusQuery := `SELECT status FROM tournaments WHERE id = $1`
	err = tx.QueryRow(statusQuery, tournamentID).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("tournament with ID %d does not exist", tournamentID)
		}
		return fmt.Errorf("error checking tournament status: %w", err)
	}

	if status == models.TournamentStatusFinished {
		return fmt.Errorf("tournament is already finished")
	}

	// Mark all active races in this tournament as finished
	raceQuery := `UPDATE races SET status = $1, end_time = $2 WHERE tournament_id = $3 AND status = $4`
	_, err = tx.Exec(raceQuery, models.RaceStatusFinished, time.Now(), tournamentID, models.RaceStatusActive)
	if err != nil {
		return fmt.Errorf("failed to finish races: %w", err)
	}

	// Update tournament status
	now := time.Now()
	tournamentQuery := `UPDATE tournaments SET status = $1, end_time = $2 WHERE id = $3`
	_, err = tx.Exec(tournamentQuery, models.TournamentStatusFinished, now, tournamentID)
	if err != nil {
		return fmt.Errorf("failed to update tournament status: %w", err)
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// Group management methods

// CreateGroup creates a new group
func (db *DB) CreateGroup(group *models.Group) error {
	// First make sure the sequence is properly set
	var maxID int
	db.conn.QueryRow("SELECT COALESCE(MAX(id), 0) FROM groups").Scan(&maxID)
	db.conn.QueryRow("SELECT setval('groups_id_seq', $1)", maxID)

	// Now perform the insert with the adjusted sequence
	query := `
		INSERT INTO groups (name)
		VALUES ($1)
		RETURNING id, created_at
	`
	err := db.conn.QueryRow(query, group.Name).Scan(&group.ID, &group.CreatedAt)

	// If we get a duplicate key error, try a direct approach with explicit ID
	if err != nil && strings.Contains(err.Error(), "duplicate key") {
		log.Printf("Duplicate key error in CreateGroup. Trying with explicit ID: %v", err)

		// Get the current max ID and add 1
		db.conn.QueryRow("SELECT COALESCE(MAX(id), 0) + 1 FROM groups").Scan(&maxID)

		// Try insert with explicit ID
		query = `
			INSERT INTO groups (id, name)
			VALUES ($1, $2)
			RETURNING created_at
		`
		err = db.conn.QueryRow(query, maxID, group.Name).Scan(&group.CreatedAt)
		if err == nil {
			group.ID = maxID
		}
	}

	return err
}

// GetAllGroups retrieves all groups with rider counts
func (db *DB) GetAllGroups() ([]models.Group, error) {
	query := `
		SELECT g.id, g.name, g.created_at, COUNT(p.id) as rider_count
		FROM groups g
		LEFT JOIN players p ON g.id = p.group_id
		GROUP BY g.id, g.name, g.created_at
		ORDER BY g.created_at
	`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []models.Group
	for rows.Next() {
		var group models.Group
		err := rows.Scan(&group.ID, &group.Name, &group.CreatedAt, &group.RiderCount)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}

	return groups, nil
}

// GetGroupByID retrieves a group by ID, auto-creating it if missing
func (db *DB) GetGroupByID(id int) (*models.Group, error) {
	query := `SELECT id, name, created_at FROM groups WHERE id = $1`
	var group models.Group
	var createdAt sql.NullTime
	err := db.conn.QueryRow(query, id).Scan(&group.ID, &group.Name, &createdAt)
	if err != nil {
		if err == sql.ErrNoRows {
			// Auto-create group
			newGroup := &models.Group{Name: fmt.Sprintf("Auto-created Group %d", id)}
			tx, err := db.conn.Begin()
			if err != nil {
				return nil, err
			}
			defer func() {
				if err != nil {
					tx.Rollback()
				}
			}()
			// Insert without specifying ID to let sequence choose it
			insert := `INSERT INTO groups (name) VALUES ($1) RETURNING id, name, created_at`
			if err := tx.QueryRow(insert, newGroup.Name).Scan(&newGroup.ID, &newGroup.Name, &createdAt); err != nil {
				tx.Rollback()
				return nil, err
			}
			if err := tx.Commit(); err != nil {
				return nil, err
			}
			if createdAt.Valid {
				newGroup.CreatedAt = createdAt.Time
			}
			newGroup.RiderCount = 0
			return newGroup, nil
		}
		return nil, err
	}
	if createdAt.Valid {
		group.CreatedAt = createdAt.Time
	}
	// Get rider count
	var count int
	if err := db.conn.QueryRow(`SELECT COUNT(*) FROM players WHERE group_id = $1`, id).Scan(&count); err == nil {
		group.RiderCount = count
	}
	return &group, nil
}

// DeleteGroup deletes a group if no riders are registered in it
func (db *DB) DeleteGroup(id int) error {
	// First check if any riders are in this group
	var count int
	if err := db.conn.QueryRow(`SELECT COUNT(*) FROM players WHERE group_id = $1`, id).Scan(&count); err != nil {
		return err
	}

	if count > 0 {
		return fmt.Errorf("cannot delete group with %d registered riders", count)
	}

	// No riders, safe to delete
	res, err := db.conn.Exec(`DELETE FROM groups WHERE id = $1`, id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("group not found")
	}
	return nil
}

// Rider management methods

// GetAllRiders retrieves all riders, optionally filtered by group
func (db *DB) GetAllRiders(groupID *int) ([]models.Rider, error) {
	query := `
		SELECT p.id, p.number, p.name as first_name, p.last_name, p.group_id,
		       p.motorcycle, p.team_name, p.mobile_number, p.national_id,
		       p.sponsor, p.created_at, g.name as group_name
		FROM players p
		LEFT JOIN groups g ON p.group_id = g.id
	`

	var args []interface{}
	if groupID != nil {
		query += " WHERE p.group_id = $1"
		args = append(args, *groupID)
	}

	query += " ORDER BY p.number"

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var riders []models.Rider
	for rows.Next() {
		var rider models.Rider
		var groupName sql.NullString

		err := rows.Scan(
			&rider.ID, &rider.Number, &rider.FirstName, &rider.LastName, &rider.GroupID,
			&rider.Motorcycle, &rider.TeamName, &rider.PhoneNumber, &rider.NationalID,
			&rider.Sponsor, &rider.CreatedAt, &groupName,
		)
		if err != nil {
			return nil, err
		}

		if groupName.Valid {
			rider.GroupName = groupName.String
		}

		riders = append(riders, rider)
	}

	return riders, nil
}

// GetRidersByNumber retrieves riders with the specified number
func (db *DB) GetRidersByNumber(number int) ([]models.Rider, error) {
	query := `
		SELECT p.id, p.number, p.name as first_name, p.last_name, p.group_id,
		       p.motorcycle, p.team_name, p.mobile_number, p.national_id,
		       p.sponsor, p.created_at, g.name as group_name
		FROM players p
		LEFT JOIN groups g ON p.group_id = g.id
		WHERE p.number = $1
		ORDER BY p.id
	`

	rows, err := db.conn.Query(query, number)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var riders []models.Rider
	for rows.Next() {
		var rider models.Rider
		var groupName sql.NullString

		err := rows.Scan(
			&rider.ID, &rider.Number, &rider.FirstName, &rider.LastName, &rider.GroupID,
			&rider.Motorcycle, &rider.TeamName, &rider.PhoneNumber, &rider.NationalID,
			&rider.Sponsor, &rider.CreatedAt, &groupName,
		)
		if err != nil {
			return nil, err
		}

		if groupName.Valid {
			rider.GroupName = groupName.String
		}

		riders = append(riders, rider)
	}

	return riders, nil
}

// CreateRider creates a new rider
func (db *DB) CreateRider(rider *models.Rider) error {
	// First, make sure the group exists
	_, err := db.GetGroupByID(rider.GroupID)
	if err != nil {
		log.Printf("Group %d not found when creating rider, error: %v", rider.GroupID, err)
		// Continue anyway since GetGroupByID will auto-create the group
	}

	// Add default values for missing fields
	if rider.FirstName == "" {
		rider.FirstName = "Auto"
	}
	if rider.LastName == "" {
		rider.LastName = "Rider"
	}
	if rider.NationalID == "" {
		rider.NationalID = fmt.Sprintf("%d", time.Now().UnixNano())[0:10]
	}
	if rider.Motorcycle == "" {
		rider.Motorcycle = "Default Motorcycle"
	}
	if rider.Number <= 0 {
		// Generate a random number between 1-999
		rider.Number = rand.Intn(999) + 1
	}

	// Try to insert the rider
	query := `
		INSERT INTO players (number, name, last_name, group_id, motorcycle, team_name, mobile_number, national_id, sponsor)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	err = db.conn.QueryRow(query, rider.Number, rider.FirstName, rider.LastName, rider.GroupID,
		rider.Motorcycle, rider.TeamName, rider.PhoneNumber, rider.NationalID, rider.Sponsor).Scan(&rider.ID)
	// Handle specific errors
	if err != nil {
		// If it's a duplicate national ID error, generate a new one and try again
		if strings.Contains(err.Error(), "duplicate key") && strings.Contains(err.Error(), "national_id") {
			log.Printf("Duplicate national ID, generating a new one and retrying")
			rider.NationalID = fmt.Sprintf("%d", time.Now().UnixNano())[0:10]
			return db.CreateRider(rider) // Recursive call with new national ID
		}

		// For other errors, log but don't retry
		log.Printf("Error creating rider: %v", err)
	}

	return err
}

// GetRiderByID retrieves a rider by ID
func (db *DB) GetRiderByID(id int) (*models.Rider, error) {
	query := `
		SELECT p.id, p.number, p.name as first_name, p.last_name, p.group_id,
		       p.motorcycle, p.team_name, p.mobile_number, p.national_id,
		       p.sponsor, p.created_at, g.name as group_name
		FROM players p
		LEFT JOIN groups g ON p.group_id = g.id
		WHERE p.id = $1
	`

	var rider models.Rider
	var groupName sql.NullString

	err := db.conn.QueryRow(query, id).Scan(
		&rider.ID, &rider.Number, &rider.FirstName, &rider.LastName, &rider.GroupID,
		&rider.Motorcycle, &rider.TeamName, &rider.PhoneNumber, &rider.NationalID,
		&rider.Sponsor, &rider.CreatedAt, &groupName,
	)
	if err != nil {
		return nil, err
	}

	if groupName.Valid {
		rider.GroupName = groupName.String
	}

	return &rider, nil
}

// UpdateRider updates a rider's information
func (db *DB) UpdateRider(id int, rider *models.Rider) error {
	query := `
		UPDATE players
		SET number = $2, name = $3, last_name = $4, group_id = $5,
		    motorcycle = $6, team_name = $7, mobile_number = $8,
		    national_id = $9, sponsor = $10
		WHERE id = $1
	`
	result, err := db.conn.Exec(query, id, rider.Number, rider.FirstName, rider.LastName,
		rider.GroupID, rider.Motorcycle, rider.TeamName, rider.PhoneNumber, rider.NationalID, rider.Sponsor)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("rider not found")
	}

	rider.ID = id
	return nil
}

// DeleteRider deletes a rider
func (db *DB) DeleteRider(id int) error {
	query := `DELETE FROM players WHERE id = $1`
	result, err := db.conn.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("rider not found")
	}

	return nil
}

// Race management methods

// CreateRace creates a new race for a specific group in a tournament
func (db *DB) CreateRace(race *models.Race) error {
	// First, ensure tournament exists
	tournament, err := db.GetTournament(race.TournamentID)
	if err != nil {
		log.Printf("Warning: Tournament %d not found when creating race, it will be auto-created", race.TournamentID)
		// Continue anyway since GetTournament will auto-create the tournament
	} else {
		log.Printf("Using tournament: %s (ID: %d) for race creation", tournament.Name, tournament.ID)
	}

	// Then ensure group exists
	group, err := db.GetGroupByID(race.GroupID)
	if err != nil {
		log.Printf("Warning: Group %d not found when creating race, it will be auto-created", race.GroupID)
		// Continue anyway since GetGroupByID will auto-create the group
	} else {
		log.Printf("Using group: %s (ID: %d) for race creation", group.Name, group.ID)
	}

	query := `
		INSERT INTO races (tournament_id, group_id, status)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	err = db.conn.QueryRow(query, race.TournamentID, race.GroupID, race.Status).Scan(&race.ID)
	if err != nil {
		return err
	}

	// Add all riders from the group to the race
	participantsQuery := `
		INSERT INTO race_participants (race_id, player_id)
		SELECT $1, p.id FROM players p WHERE p.group_id = $2
	`
	_, err = db.conn.Exec(participantsQuery, race.ID, race.GroupID)
	if err != nil {
		return fmt.Errorf("failed to add riders to race: %w", err)
	}

	// Check if any riders were added
	var count int
	countQuery := `SELECT COUNT(*) FROM race_participants WHERE race_id = $1`
	err = db.conn.QueryRow(countQuery, race.ID).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check race participants count: %w", err)
	}

	// If no riders were added, create a sample rider
	if count == 0 {
		log.Printf("No riders found in group %d for race %d, attempting to create a sample rider", race.GroupID, race.ID)

		// Create a sample rider in the group
		uniqueID := fmt.Sprintf("%d", time.Now().UnixNano())
		sampleRiderID := 0
		createRiderQuery := `
			INSERT INTO players (name, last_name, number, group_id, motorcycle, mobile_number, national_id, sponsor, team_name)
			VALUES ('Auto', 'Rider', floor(random() * 100) + 1, $1, 'Sample Motorcycle', '09000000000', $2, 'Auto Sponsor', 'Auto Team')
			RETURNING id
		`
		err = db.conn.QueryRow(createRiderQuery, race.GroupID, uniqueID[0:10]).Scan(&sampleRiderID)
		if err != nil {
			log.Printf("Warning: Failed to create sample rider: %v", err)
			return nil // Continue without a rider rather than failing
		}

		// Add the new rider to the race
		_, err = db.conn.Exec(`INSERT INTO race_participants (race_id, player_id) VALUES ($1, $2)`, race.ID, sampleRiderID)
		if err != nil {
			log.Printf("Warning: Failed to add sample rider to race: %v", err)
			return nil // Continue without adding the rider rather than failing
		}

		log.Printf("Created and added sample rider (ID: %d) to race %d", sampleRiderID, race.ID)
	}

	return nil
}

// TournamentExists returns true if a tournament with the given ID exists
func (db *DB) TournamentExists(id int) (bool, error) {
	var exists bool
	err := db.conn.QueryRow(`SELECT EXISTS(SELECT 1 FROM tournaments WHERE id = $1)`, id).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// GetRaceByID retrieves race details with participants
func (db *DB) GetRaceByID(id int) (*models.RaceState, error) {
	// First get basic race info without joins
	basicRaceQuery := `
		SELECT id, tournament_id, group_id, status, start_time, end_time
		FROM races
		WHERE id = $1
	`

	var race models.RaceState
	var endTime sql.NullTime

	err := db.conn.QueryRow(basicRaceQuery, id).Scan(
		&race.ID, &race.TournamentID, &race.GroupID, &race.Status, &race.StartTime, &endTime,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("race with ID %d does not exist", id)
		}
		return nil, fmt.Errorf("error retrieving race data: %w", err)
	}

	if endTime.Valid {
		race.EndTime = &endTime.Time
	}

	// Default values in case tournament or group info can't be retrieved
	race.LapLimit = 10 // Default lap limit
	race.TournamentName = "Unknown Tournament"
	race.GroupName = "Unknown Group"

	// Try to get tournament info
	tournamentQuery := `
		SELECT name, lap_limit
		FROM tournaments
		WHERE id = $1
	`
	err = db.conn.QueryRow(tournamentQuery, race.TournamentID).Scan(
		&race.TournamentName, &race.LapLimit,
	)
	if err != nil {
		log.Printf("Warning: Could not retrieve tournament info for race %d: %v", id, err)
		// Continue anyway with default values
	}

	// Try to get group info
	groupQuery := `
		SELECT name
		FROM groups
		WHERE id = $1
	`
	err = db.conn.QueryRow(groupQuery, race.GroupID).Scan(&race.GroupName)
	if err != nil {
		log.Printf("Warning: Could not retrieve group info for race %d: %v", id, err)
		// Continue anyway with default values
	}

	if endTime.Valid {
		race.EndTime = &endTime.Time
	}

	// Get participants
	participantsQuery := `
		SELECT p.id, p.number, p.name as first_name, p.last_name, p.motorcycle, p.team_name
		FROM players p
		JOIN race_participants rp ON p.id = rp.player_id
		WHERE rp.race_id = $1
		ORDER BY p.number
	`

	rows, err := db.conn.Query(participantsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("error retrieving race participants: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var rider models.Rider
		err := rows.Scan(&rider.ID, &rider.Number, &rider.FirstName, &rider.LastName,
			&rider.Motorcycle, &rider.TeamName)
		if err != nil {
			return nil, fmt.Errorf("error scanning rider data: %w", err)
		}
		race.Riders = append(race.Riders, rider)
	}

	// Get lap data for each rider
	race.LapData = make(map[int][]models.RaceLap)
	for _, rider := range race.Riders {
		lapsQuery := `
			SELECT lap_number, crossing_order, timestamp
			FROM race_laps
			WHERE race_id = $1 AND player_id = $2
			ORDER BY crossing_order
		`

		lapRows, err := db.conn.Query(lapsQuery, id, rider.ID)
		if err != nil {
			log.Printf("Error retrieving lap data for rider %d in race %d: %v", rider.ID, id, err)
			continue // We don't want to fail the entire request if just one rider's laps can't be fetched
		}

		var laps []models.RaceLap
		for lapRows.Next() {
			var lap models.RaceLap
			err := lapRows.Scan(&lap.LapNumber, &lap.CrossingOrder, &lap.Timestamp)
			if err != nil {
				log.Printf("Error scanning lap data for rider %d in race %d: %v", rider.ID, id, err)
				continue
			}
			laps = append(laps, lap)
		}
		lapRows.Close()

		race.LapData[rider.ID] = laps
	}

	return &race, nil
}

// RecordRaceLap records a lap crossing for a rider in a race
func (db *DB) RecordRaceLap(raceID, riderID int) (*models.RaceLapData, error) {
	// First check if race exists and get its status
	var raceStatus string
	basicRaceQuery := `SELECT status FROM races WHERE id = $1`
	err := db.conn.QueryRow(basicRaceQuery, raceID).Scan(&raceStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("race with ID %d does not exist", raceID)
		}
		return nil, fmt.Errorf("error retrieving race status: %w", err)
	}

	if raceStatus != models.RaceStatusActive {
		return nil, fmt.Errorf("race is not active")
	}

	// Get tournament ID and lap limit
	var tournamentID int
	var lapLimit int = 10 // Default value in case query fails

	tournamentQuery := `
		SELECT r.tournament_id, COALESCE(t.lap_limit, 10)
		FROM races r
		LEFT JOIN tournaments t ON r.tournament_id = t.id
		WHERE r.id = $1
	`
	err = db.conn.QueryRow(tournamentQuery, raceID).Scan(&tournamentID, &lapLimit)
	if err != nil {
		log.Printf("Warning: Could not retrieve tournament info for race %d: %v", raceID, err)
		// Continue anyway with default lap limit
	}

	// Check if rider is in this race
	var riderExists bool
	riderQuery := `
		SELECT EXISTS (
			SELECT 1 FROM race_participants
			WHERE race_id = $1 AND player_id = $2
		)
	`
	err = db.conn.QueryRow(riderQuery, raceID, riderID).Scan(&riderExists)
	if err != nil {
		return nil, fmt.Errorf("error checking if rider is in race: %w", err)
	}

	if !riderExists {
		return nil, fmt.Errorf("rider not in race")
	}

	// Get next crossing order
	var crossingOrder int
	countQuery := `SELECT COUNT(*) + 1 FROM race_laps WHERE race_id = $1`
	err = db.conn.QueryRow(countQuery, raceID).Scan(&crossingOrder)
	if err != nil {
		return nil, err
	}

	// Get current lap number for this rider
	var lapNumber int
	lapCountQuery := `SELECT COUNT(*) + 1 FROM race_laps WHERE race_id = $1 AND player_id = $2`
	err = db.conn.QueryRow(lapCountQuery, raceID, riderID).Scan(&lapNumber)
	if err != nil {
		return nil, err
	}

	// Start a transaction
	tx, err := db.conn.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Record the lap
	now := time.Now()
	insertQuery := `
		INSERT INTO race_laps (race_id, player_id, lap_number, crossing_order, timestamp)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	var lapID int
	err = tx.QueryRow(insertQuery, raceID, riderID, lapNumber, crossingOrder, now).Scan(&lapID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert lap record: %w", err)
	}

	// Check if we should auto-finish the race
	if lapNumber >= lapLimit {
		log.Printf("Rider %d completed lap limit (%d). Auto-finishing race %d.", riderID, lapLimit, raceID)

		// No need to auto-finish here as we'll handle it in the handler
		// Just log for information
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &models.RaceLapData{
		RiderID:       riderID,
		LapNumber:     lapNumber,
		CrossingOrder: crossingOrder,
		Timestamp:     now,
	}, nil
}

// UndoLastRaceLap removes the last lap entry for a rider
func (db *DB) UndoLastRaceLap(raceID, riderID int) (*models.RaceLap, error) {
	// First get info about the lap we're going to remove
	findQuery := `
		SELECT lap_number, crossing_order, timestamp
		FROM race_laps
		WHERE race_id = $1 AND player_id = $2
		ORDER BY crossing_order DESC
		LIMIT 1
	`

	var lapNumber, crossingOrder int
	var timestamp time.Time

	err := db.conn.QueryRow(findQuery, raceID, riderID).Scan(&lapNumber, &crossingOrder, &timestamp)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no laps to undo for this rider")
		}
		return nil, err
	}

	// Now delete the lap
	deleteQuery := `
		DELETE FROM race_laps
		WHERE race_id = $1 AND player_id = $2
		AND crossing_order = (
			SELECT MAX(crossing_order) FROM race_laps
			WHERE race_id = $1 AND player_id = $2
		)
	`

	result, err := db.conn.Exec(deleteQuery, raceID, riderID)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, fmt.Errorf("no laps to undo for this rider")
	}

	// Return information about the removed lap
	return &models.RaceLap{
		LapNumber:     lapNumber,
		CrossingOrder: crossingOrder,
		Timestamp:     timestamp,
	}, nil
}

// FinishRace marks a race as finished
func (db *DB) FinishRace(id int) error {
	// Start transaction
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// First check if race is active
	var status string
	statusQuery := `SELECT status FROM races WHERE id = $1`
	err = tx.QueryRow(statusQuery, id).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("race not found")
		}
		return fmt.Errorf("error checking race status: %w", err)
	}

	// Only finish races that are active
	if status != models.RaceStatusActive {
		return fmt.Errorf("race is already finished")
	}

	// Update race status
	now := time.Now()
	query := `UPDATE races SET status = 'finished', end_time = $1 WHERE id = $2`
	result, err := tx.Exec(query, now, id)
	if err != nil {
		return fmt.Errorf("failed to update race status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("race not found")
	}

	// Get the tournament ID for this race
	var tournamentID int
	tournamentQuery := `SELECT tournament_id FROM races WHERE id = $1`
	err = tx.QueryRow(tournamentQuery, id).Scan(&tournamentID)
	if err != nil {
		return fmt.Errorf("failed to get tournament ID: %w", err)
	}

	// Check if all races in this tournament are now finished
	var unfinishedCount int
	countQuery := `SELECT COUNT(*) FROM races WHERE tournament_id = $1 AND status = 'active'`
	err = tx.QueryRow(countQuery, tournamentID).Scan(&unfinishedCount)
	if err != nil {
		return fmt.Errorf("failed to count unfinished races: %w", err)
	}

	// If all races are finished, mark the tournament as finished too
	if unfinishedCount == 0 {
		log.Printf("All races in tournament %d are now finished. Marking tournament as finished.", tournamentID)
		_, err = tx.Exec(
			`UPDATE tournaments SET status = 'finished', end_time = $1 WHERE id = $2`,
			now, tournamentID,
		)
		if err != nil {
			return fmt.Errorf("failed to finish tournament: %w", err)
		}
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetRaceRankings calculates final rankings for a race
// FixSequences resets all database sequences to be greater than the maximum ID value in the table
func (db *DB) FixSequences() (map[string]interface{}, error) {
	results := map[string]interface{}{
		"fixed":   map[string]bool{},
		"details": map[string]interface{}{},
	}

	// List of tables and their ID sequences to fix
	tables := []struct {
		name     string
		sequence string
	}{
		{"groups", "groups_id_seq"},
		{"players", "players_id_seq"},
		{"tournaments", "tournaments_id_seq"},
		{"tournament_players", "tournament_players_id_seq"},
		{"races", "races_id_seq"},
		{"race_participants", "race_participants_id_seq"},
		{"race_laps", "race_laps_id_seq"},
		{"laps", "laps_id_seq"},
	}

	for _, table := range tables {
		// Get the current maximum ID
		var maxID int
		maxIDQuery := fmt.Sprintf("SELECT COALESCE(MAX(id), 0) FROM %s", table.name)
		err := db.conn.QueryRow(maxIDQuery).Scan(&maxID)
		if err != nil {
			results["details"].(map[string]interface{})[table.name] = map[string]interface{}{
				"error": fmt.Sprintf("Failed to get max ID: %v", err),
			}
			continue
		}

		// Reset the sequence to be greater than the max ID
		resetQuery := fmt.Sprintf("SELECT setval('%s', %d)", table.sequence, maxID)
		var newVal int
		err = db.conn.QueryRow(resetQuery).Scan(&newVal)
		if err != nil {
			results["details"].(map[string]interface{})[table.name] = map[string]interface{}{
				"error": fmt.Sprintf("Failed to reset sequence: %v", err),
			}
			results["fixed"].(map[string]bool)[table.name] = false
			continue
		}

		// Record the success
		results["details"].(map[string]interface{})[table.name] = map[string]interface{}{
			"maxID":      maxID,
			"newSeqVal":  newVal,
			"resetQuery": resetQuery,
		}
		results["fixed"].(map[string]bool)[table.name] = true
	}

	return results, nil
}

func (db *DB) GetRaceRankings(raceID int) ([]models.RaceRanking, error) {
	query := `
		WITH rider_laps AS (
			SELECT
				p.id,
				p.number,
				p.name || ' ' || p.last_name as rider_name,
				COUNT(rl.id) as laps_completed,
				MAX(rl.timestamp) as finish_time,
				MIN(rl.timestamp) as start_time,
				CASE WHEN COUNT(rl.id) > 0 THEN
					(MAX(rl.timestamp) - MIN(rl.timestamp))::text
				ELSE
					NULL
				END as total_time
			FROM players p
			JOIN race_participants rp ON p.id = rp.player_id
			LEFT JOIN race_laps rl ON p.id = rl.player_id AND rl.race_id = $1
			WHERE rp.race_id = $1
			GROUP BY p.id, p.number, p.name, p.last_name
		),
		latest_laps AS (
			SELECT
				rl.player_id,
				rl.lap_number,
				rl.crossing_order
			FROM race_laps rl
			INNER JOIN (
				SELECT player_id, MAX(lap_number) as max_lap
				FROM race_laps
				WHERE race_id = $1
				GROUP BY player_id
			) ml ON rl.player_id = ml.player_id AND rl.lap_number = ml.max_lap
			WHERE rl.race_id = $1
		)
		SELECT
			ROW_NUMBER() OVER (
				ORDER BY rl.laps_completed DESC,
				ll.crossing_order ASC NULLS LAST
			) as rank,
			rl.id, rl.number, rl.rider_name, rl.laps_completed, rl.total_time
		FROM rider_laps rl
		LEFT JOIN latest_laps ll ON rl.id = ll.player_id
		ORDER BY rank
	`

	rows, err := db.conn.Query(query, raceID)
	if err != nil {
		return nil, fmt.Errorf("failed to query race rankings: %w", err)
	}
	defer rows.Close()

	var rankings []models.RaceRanking
	for rows.Next() {
		var ranking models.RaceRanking
		var totalTime sql.NullString

		err := rows.Scan(
			&ranking.Rank,
			&ranking.RiderID,
			&ranking.RiderNumber,
			&ranking.RiderName,
			&ranking.LapsCompleted,
			&totalTime,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ranking row: %w", err)
		}

		if totalTime.Valid {
			// Format the PostgreSQL interval to a more readable format
			duration, err := time.ParseDuration(totalTime.String)
			if err == nil {
				minutes := int(duration.Minutes())
				seconds := int(duration.Seconds()) % 60
				millis := int(duration.Milliseconds()) % 1000
				ranking.TotalTime = fmt.Sprintf("%02d:%02d.%03d", minutes, seconds, millis)
			} else {
				ranking.TotalTime = totalTime.String
			}
		}

		rankings = append(rankings, ranking)
	}

	return rankings, nil
}

// RepairRace attempts to fix a race with invalid references
func (db *DB) RepairRace(id int) (map[string]interface{}, error) {
	// Start transaction
	tx, err := db.conn.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	results := map[string]interface{}{
		"raceId":      id,
		"repairSteps": []string{},
		"fixed":       false,
	}

	// Check if race exists
	var exists bool
	var tournamentID, groupID int
	var status string
	checkQuery := `SELECT EXISTS(SELECT 1 FROM races WHERE id = $1)`
	if err := tx.QueryRow(checkQuery, id).Scan(&exists); err != nil {
		return results, fmt.Errorf("error checking race existence: %w", err)
	}

	if !exists {
		return results, fmt.Errorf("race with ID %d does not exist", id)
	}

	// Get current race data
	getRaceQuery := `SELECT tournament_id, group_id, status FROM races WHERE id = $1`
	if err := tx.QueryRow(getRaceQuery, id).Scan(&tournamentID, &groupID, &status); err != nil {
		return results, fmt.Errorf("error retrieving race data: %w", err)
	}

	results["originalData"] = map[string]interface{}{
		"tournamentId": tournamentID,
		"groupId":      groupID,
		"status":       status,
	}

	// Check if tournament exists
	var tournamentExists bool
	tournamentQuery := `SELECT EXISTS(SELECT 1 FROM tournaments WHERE id = $1)`
	if err := tx.QueryRow(tournamentQuery, tournamentID).Scan(&tournamentExists); err != nil {
		return results, fmt.Errorf("error checking tournament: %w", err)
	}

	// Check if group exists
	var groupExists bool
	groupQuery := `SELECT EXISTS(SELECT 1 FROM groups WHERE id = $1)`
	if err := tx.QueryRow(groupQuery, groupID).Scan(&groupExists); err != nil {
		return results, fmt.Errorf("error checking group: %w", err)
	}

	// Both tournament and group exist - nothing to fix
	if tournamentExists && groupExists {
		results["fixed"] = true
		results["repairSteps"] = append(results["repairSteps"].([]string), "Race references are valid - no repair needed")
		if err = tx.Commit(); err != nil {
			return results, fmt.Errorf("failed to commit transaction: %w", err)
		}
		return results, nil
	}

	// Fix tournament reference if needed
	if !tournamentExists {
		// Find a valid tournament
		var newTournamentID int
		findTournamentQuery := `SELECT id FROM tournaments ORDER BY id LIMIT 1`
		err := tx.QueryRow(findTournamentQuery).Scan(&newTournamentID)
		if err != nil {
			results["repairSteps"] = append(results["repairSteps"].([]string), "Could not find any valid tournament")
		} else {
			// Update the race to use a valid tournament
			updateQuery := `UPDATE races SET tournament_id = $1 WHERE id = $2`
			_, err = tx.Exec(updateQuery, newTournamentID, id)
			if err != nil {
				results["repairSteps"] = append(results["repairSteps"].([]string),
					fmt.Sprintf("Failed to update tournament reference: %v", err))
			} else {
				results["repairSteps"] = append(results["repairSteps"].([]string),
					fmt.Sprintf("Updated tournament reference from %d to %d", tournamentID, newTournamentID))
				tournamentExists = true
				tournamentID = newTournamentID
			}
		}
	}

	// Fix group reference if needed
	if !groupExists {
		// Find a valid group
		var newGroupID int
		findGroupQuery := `SELECT id FROM groups ORDER BY id LIMIT 1`
		err := tx.QueryRow(findGroupQuery).Scan(&newGroupID)
		if err != nil {
			results["repairSteps"] = append(results["repairSteps"].([]string), "Could not find any valid group")
		} else {
			// Update the race to use a valid group
			updateQuery := `UPDATE races SET group_id = $1 WHERE id = $2`
			_, err = tx.Exec(updateQuery, newGroupID, id)
			if err != nil {
				results["repairSteps"] = append(results["repairSteps"].([]string),
					fmt.Sprintf("Failed to update group reference: %v", err))
			} else {
				results["repairSteps"] = append(results["repairSteps"].([]string),
					fmt.Sprintf("Updated group reference from %d to %d", groupID, newGroupID))
				groupExists = true
				groupID = newGroupID
			}
		}
	}

	// Check if repair was successful
	if tournamentExists && groupExists {
		results["fixed"] = true
		results["repairSteps"] = append(results["repairSteps"].([]string), "Race successfully repaired")
		results["newData"] = map[string]interface{}{
			"tournamentId": tournamentID,
			"groupId":      groupID,
			"status":       status,
		}
	}

	// Commit the transaction if there are no errors
	if err = tx.Commit(); err != nil {
		return results, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return results, nil
}

// GetRacesByTournament retrieves all races for a specific tournament
func (db *DB) GetRacesByTournament(tournamentID int) ([]models.Race, error) {
	query := `
		SELECT r.id, r.tournament_id, r.group_id, r.status, r.start_time, r.end_time, r.created_at
		FROM races r
		WHERE r.tournament_id = $1
		ORDER BY r.created_at
	`

	rows, err := db.conn.Query(query, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var races []models.Race
	for rows.Next() {
		var race models.Race
		var endTime sql.NullTime

		err := rows.Scan(
			&race.ID, &race.TournamentID, &race.GroupID, &race.Status,
			&race.StartTime, &endTime, &race.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if endTime.Valid {
			race.EndTime = &endTime.Time
		}

		races = append(races, race)
	}

	return races, nil
}

// GetRaceStatistics retrieves comprehensive race statistics and analytics
// GetTournamentRankings calculates final rankings for all players in a tournament
func (db *DB) GetTournamentRankings(tournamentID int) ([]models.TournamentRanking, error) {
	// Check if tournament exists
	var exists bool
	var status string
	checkQuery := `SELECT EXISTS(SELECT 1 FROM tournaments WHERE id = $1),
		COALESCE((SELECT status FROM tournaments WHERE id = $1), 'unknown')`
	err := db.conn.QueryRow(checkQuery, tournamentID).Scan(&exists, &status)
	if err != nil {
		return nil, fmt.Errorf("error checking tournament: %w", err)
	}

	if !exists {
		return nil, fmt.Errorf("tournament with ID %d does not exist", tournamentID)
	}

	// Check if tournament has races
	var raceCount int
	err = db.conn.QueryRow("SELECT COUNT(*) FROM races WHERE tournament_id = $1", tournamentID).Scan(&raceCount)
	if err != nil {
		return nil, fmt.Errorf("error checking tournament races: %w", err)
	}

	if raceCount == 0 {
		return nil, fmt.Errorf("tournament with ID %d has no races", tournamentID)
	}

	// Get players and their combined stats across all races
	query := `
		WITH player_laps AS (
			SELECT
				p.id,
				p.number,
				p.name || ' ' || p.last_name as rider_name,
				p.group_id,
				g.name as group_name,
				COUNT(rl.id) as total_laps,
				MIN(rl.timestamp) as first_lap_time,
				MAX(rl.timestamp) as last_lap_time,
				COUNT(DISTINCT r.id) as races_participated
			FROM players p
			JOIN race_participants rp ON p.id = rp.player_id
			JOIN races r ON rp.race_id = r.id
			LEFT JOIN groups g ON p.group_id = g.id
			LEFT JOIN race_laps rl ON p.id = rl.player_id AND rl.race_id = rp.race_id
			WHERE r.tournament_id = $1
			GROUP BY p.id, p.number, p.name, p.last_name, p.group_id, g.name
		)
		SELECT
			id,
			number,
			rider_name,
			group_id,
			group_name,
			total_laps,
			races_participated,
			CASE WHEN total_laps > 0 THEN
				(last_lap_time - first_lap_time)::text
			ELSE
				NULL
			END as total_time,
			first_lap_time,
			last_lap_time
		FROM player_laps
		ORDER BY total_laps DESC, last_lap_time ASC
	`

	rows, err := db.conn.Query(query, tournamentID)
	if err != nil {
		return nil, fmt.Errorf("error querying tournament rankings: %w", err)
	}
	defer rows.Close()

	// Parse results
	var rankings []models.TournamentRanking
	rank := 1
	for rows.Next() {
		var ranking models.TournamentRanking
		var totalTime sql.NullString
		var firstLapTime, lastLapTime sql.NullTime

		err := rows.Scan(
			&ranking.RiderID,
			&ranking.RiderNumber,
			&ranking.RiderName,
			&ranking.GroupID,
			&ranking.GroupName,
			&ranking.TotalLaps,
			&ranking.RacesParticipated,
			&totalTime,
			&firstLapTime,
			&lastLapTime,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning ranking row: %w", err)
		}

		ranking.Rank = rank

		if firstLapTime.Valid {
			ranking.FirstLapTime = &firstLapTime.Time
		}

		if lastLapTime.Valid {
			ranking.LastLapTime = &lastLapTime.Time
		}

		if totalTime.Valid {
			// Format the PostgreSQL interval to a more readable format
			duration, err := time.ParseDuration(totalTime.String)
			if err == nil {
				minutes := int(duration.Minutes())
				seconds := int(duration.Seconds()) % 60
				millis := int(duration.Milliseconds()) % 1000
				ranking.TotalTime = fmt.Sprintf("%02d:%02d.%03d", minutes, seconds, millis)
			} else {
				ranking.TotalTime = totalTime.String
			}
		}

		// Calculate average lap time if possible
		if ranking.TotalLaps > 0 && firstLapTime.Valid && lastLapTime.Valid {
			totalDuration := lastLapTime.Time.Sub(firstLapTime.Time)
			if ranking.TotalLaps > 1 {
				avgDuration := totalDuration / time.Duration(ranking.TotalLaps)
				millis := int(avgDuration.Milliseconds())
				seconds := millis / 1000
				remainingMillis := millis % 1000
				ranking.AverageLapTime = fmt.Sprintf("%d.%03ds", seconds, remainingMillis)
			}
		}

		rankings = append(rankings, ranking)
		rank++
	}

	return rankings, nil
}

// ValidateDatabaseSchema checks for common database schema issues and attempts to fix them
func (db *DB) ValidateDatabaseSchema() (map[string]interface{}, error) {
	results := map[string]interface{}{
		"checks":   []map[string]interface{}{},
		"fixed":    []string{},
		"warnings": []string{},
		"errors":   []string{},
	}

	// Check players table columns
	var playersColumns []string
	columnsQuery := `
		SELECT column_name
		FROM information_schema.columns
		WHERE table_name = 'players'
		ORDER BY ordinal_position
	`
	rows, err := db.conn.Query(columnsQuery)
	if err != nil {
		return results, fmt.Errorf("error querying columns: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var colName string
		if err := rows.Scan(&colName); err != nil {
			return results, fmt.Errorf("error scanning column: %w", err)
		}
		playersColumns = append(playersColumns, colName)
	}

	// Check for motorcycle_type vs motorcycle column issue
	hasMotorcycle := false
	hasMotorcycleType := false
	for _, col := range playersColumns {
		if col == "motorcycle" {
			hasMotorcycle = true
		}
		if col == "motorcycle_type" {
			hasMotorcycleType = true
		}
	}

	results["checks"] = append(results["checks"].([]map[string]interface{}), map[string]interface{}{
		"table":             "players",
		"hasMotorcycle":     hasMotorcycle,
		"hasMotorcycleType": hasMotorcycleType,
		"allColumns":        playersColumns,
	})

	// Fix motorcycle_type if needed
	if hasMotorcycleType && !hasMotorcycle {
		// Start a transaction
		tx, err := db.conn.Begin()
		if err != nil {
			results["errors"] = append(results["errors"].([]string), fmt.Sprintf("Failed to start transaction: %v", err))
			return results, nil
		}
		defer func() {
			if err != nil {
				tx.Rollback()
			}
		}()

		// Rename column
		_, err = tx.Exec("ALTER TABLE players RENAME COLUMN motorcycle_type TO motorcycle")
		if err != nil {
			tx.Rollback()
			results["errors"] = append(results["errors"].([]string),
				fmt.Sprintf("Failed to rename motorcycle_type to motorcycle: %v", err))
			return results, nil
		}

		if err = tx.Commit(); err != nil {
			results["errors"] = append(results["errors"].([]string),
				fmt.Sprintf("Failed to commit transaction: %v", err))
			return results, nil
		}

		results["fixed"] = append(results["fixed"].([]string),
			"Renamed players.motorcycle_type column to motorcycle")
	}

	if hasMotorcycle && hasMotorcycleType {
		results["warnings"] = append(results["warnings"].([]string),
			"Both motorcycle and motorcycle_type columns exist in players table. Manual fix required.")
	}

	if !hasMotorcycle && !hasMotorcycleType {
		// Add motorcycle column if neither exists
		tx, err := db.conn.Begin()
		if err != nil {
			results["errors"] = append(results["errors"].([]string), fmt.Sprintf("Failed to start transaction: %v", err))
			return results, nil
		}
		defer func() {
			if err != nil {
				tx.Rollback()
			}
		}()

		_, err = tx.Exec("ALTER TABLE players ADD COLUMN motorcycle VARCHAR(100)")
		if err != nil {
			tx.Rollback()
			results["errors"] = append(results["errors"].([]string),
				fmt.Sprintf("Failed to add motorcycle column: %v", err))
			return results, nil
		}

		if err = tx.Commit(); err != nil {
			results["errors"] = append(results["errors"].([]string),
				fmt.Sprintf("Failed to commit transaction: %v", err))
			return results, nil
		}

		results["fixed"] = append(results["fixed"].([]string),
			"Added missing motorcycle column to players table")
	}

	// Check for other schema issues...
	// Add more checks as needed

	return results, nil
}

func (db *DB) GetRaceStatistics(raceID int) (*models.RaceStatistics, error) {
	// Get race state
	raceState, err := db.GetRaceByID(raceID)
	if err != nil {
		return nil, err
	}

	stats := &models.RaceStatistics{
		Race: *raceState,
	}

	// Get total laps count
	totalLapsQuery := `SELECT COUNT(*) FROM race_laps WHERE race_id = $1`
	err = db.conn.QueryRow(totalLapsQuery, raceID).Scan(&stats.TotalLaps)
	if err != nil {
		return nil, err
	}

	// Calculate average laps per rider
	if len(raceState.Riders) > 0 {
		stats.AverageLaps = float64(stats.TotalLaps) / float64(len(raceState.Riders))
	}

	// Get fastest lap
	fastestLapQuery := `
		SELECT
			rl.player_id, p.number, p.name || ' ' || p.last_name as rider_name,
			rl.lap_number, rl.crossing_order, rl.timestamp,
			(rl.timestamp - LAG(rl.timestamp) OVER (PARTITION BY rl.player_id ORDER BY rl.crossing_order)) as lap_duration
		FROM race_laps rl
		JOIN players p ON rl.player_id = p.id
		WHERE rl.race_id = $1 AND rl.lap_number > 1
		ORDER BY lap_duration ASC
		LIMIT 1
	`

	var fastestLap models.FastestLap
	var duration sql.NullTime
	err = db.conn.QueryRow(fastestLapQuery, raceID).Scan(
		&fastestLap.RiderID, &fastestLap.RiderNumber, &fastestLap.RiderName,
		&fastestLap.LapNumber, &fastestLap.CrossingOrder, &fastestLap.Timestamp, &duration)

	if err == nil && duration.Valid {
		fastestLap.Duration = time.Duration(duration.Time.UnixNano())
		stats.FastestLap = &fastestLap
	}

	// Get lap pattern (chronological order of all lap crossings)
	lapPatternQuery := `
		SELECT
			rl.crossing_order, rl.player_id, p.number, rl.lap_number,
			rl.timestamp, (rl.timestamp - r.start_time) as time_since_start
		FROM race_laps rl
		JOIN players p ON rl.player_id = p.id
		JOIN races r ON rl.race_id = r.id
		WHERE rl.race_id = $1
		ORDER BY rl.crossing_order
	`

	rows, err := db.conn.Query(lapPatternQuery, raceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var pattern models.LapPattern
		var timeSinceStart time.Duration

		err := rows.Scan(&pattern.CrossingOrder, &pattern.RiderID, &pattern.RiderNumber,
			&pattern.LapNumber, &pattern.Timestamp, &timeSinceStart)
		if err != nil {
			continue
		}

		pattern.TimeSinceStart = timeSinceStart
		stats.LapPattern = append(stats.LapPattern, pattern)
	}

	// Get current rankings
	rankings, err := db.GetRaceRankings(raceID)
	if err != nil {
		return nil, err
	}
	stats.Rankings = rankings

	return stats, nil
}
