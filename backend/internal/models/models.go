package models

import "time"

// Admin represents an admin user for authentication
type Admin struct {
	ID           int       `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
}

// Group represents a racing category (e.g., "۲۵۰ جوانان", "۴۵۰ متوسط")
type Group struct {
	ID         int       `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	RiderCount int       `json:"riderCount" db:"rider_count"`
	CreatedAt  time.Time `json:"createdAt" db:"created_at"`
}

// Player represents a tournament participant (motorcycle rider) - legacy model
type Player struct {
	ID             int       `json:"id" db:"id"`
	Name           string    `json:"name" db:"name"`
	LastName       string    `json:"last_name" db:"last_name"`
	MobileNumber   string    `json:"mobile_number" db:"mobile_number"`
	Number         int       `json:"number" db:"number"`
	MotorcycleType string    `json:"motorcycle_type" db:"motorcycle"`
	GroupID        *int      `json:"group_id" db:"group_id"`
	NationalID     string    `json:"national_id" db:"national_id"`
	Sponsor        string    `json:"sponsor" db:"sponsor"`
	TeamName       string    `json:"team_name" db:"team_name"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// Rider represents a rider in the new API structure
type Rider struct {
	ID          int       `json:"id" db:"id"`
	Number      int       `json:"number" db:"number"`
	FirstName   string    `json:"firstName" db:"first_name"`
	LastName    string    `json:"lastName" db:"last_name"`
	GroupID     int       `json:"groupId" db:"group_id"`
	GroupName   string    `json:"groupName,omitempty" db:"-"`
	Motorcycle  string    `json:"motorcycle" db:"motorcycle"`
	TeamName    string    `json:"teamName" db:"team_name"`
	PhoneNumber string    `json:"phoneNumber" db:"mobile_number"`
	NationalID  string    `json:"nationalId" db:"national_id"`
	Sponsor     string    `json:"sponsor" db:"sponsor"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}

// RiderInput represents input data for creating/updating riders
type RiderInput struct {
	Number      int    `json:"number"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	GroupID     int    `json:"groupId"`
	Motorcycle  string `json:"motorcycle"`
	TeamName    string `json:"teamName"`
	PhoneNumber string `json:"phoneNumber"`
	NationalID  string `json:"nationalId"`
	Sponsor     string `json:"sponsor"`
}

// Tournament represents a racing tournament
type Tournament struct {
	ID          int        `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Status      string     `json:"status" db:"status"` // "created", "active", "finished"
	LapLimit    int        `json:"lap_limit" db:"lap_limit"`
	StartTime   *time.Time `json:"start_time" db:"start_time"`
	EndTime     *time.Time `json:"end_time" db:"end_time"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	PlayerCount int        `json:"player_count" db:"-"`
	Winner      *Player    `json:"winner,omitempty" db:"-"`
}

// TournamentPlayer represents the many-to-many relationship between tournaments and players
type TournamentPlayer struct {
	ID           int `json:"id" db:"id"`
	TournamentID int `json:"tournament_id" db:"tournament_id"`
	PlayerID     int `json:"player_id" db:"player_id"`
}

// Lap represents a completed lap by a player in a tournament
type Lap struct {
	ID           int           `json:"id" db:"id"`
	TournamentID int           `json:"tournament_id" db:"tournament_id"`
	PlayerID     int           `json:"player_id" db:"player_id"`
	LapNumber    int           `json:"lap_number" db:"lap_number"`
	LapTime      time.Duration `json:"lap_time" db:"lap_time"`     // Time taken for this specific lap
	TotalTime    time.Duration `json:"total_time" db:"total_time"` // Cumulative time from start
	Timestamp    time.Time     `json:"timestamp" db:"timestamp"`
}

// PlayerStats represents aggregated statistics for a player in a tournament
type PlayerStats struct {
	Player      Player        `json:"player"`
	LapCount    int           `json:"lap_count"`
	BestLapTime time.Duration `json:"best_lap_time"`
	TotalTime   time.Duration `json:"total_time"`
	AverageLap  time.Duration `json:"average_lap"`
	Position    int           `json:"position"`
	LastLapTime time.Duration `json:"last_lap_time"`
	IsFinished  bool          `json:"is_finished"`
	FinishTime  *time.Time    `json:"finish_time,omitempty"`
}

// TournamentStats represents overall tournament statistics
type TournamentStats struct {
	Tournament    Tournament    `json:"tournament"`
	Players       []PlayerStats `json:"players"`
	TotalLaps     int           `json:"total_laps"`
	LeaderLaps    int           `json:"leader_laps"`
	FastestLap    time.Duration `json:"fastest_lap"`
	FastestPlayer string        `json:"fastest_player"`
}

// CreateTournamentRequest represents the request to create a new tournament
type CreateTournamentRequest struct {
	Name     string   `json:"name" binding:"required"`
	LapLimit int      `json:"lapLimit" binding:"required,min=1,max=500"`
	Players  []Player `json:"players,omitempty"`
	// Optional start time in RFC3339 format. If provided, it will be recorded
	// on the tournament but the tournament will still be in 'created' status
	// until the admin explicitly starts it via POST /api/tournaments/:id/start
	StartTime string `json:"startTime,omitempty"`
	// Match duration / finish window in seconds (e.g. 180 for 3 minutes).
	// Required: admin must supply this value when creating a tournament.
	FinishWindowSeconds int `json:"finishWindowSeconds" binding:"required,min=0"`
}

// RecordLapRequest represents the request to record a lap
type RecordLapRequest struct {
	TournamentID int `json:"tournament_id" binding:"required"`
	PlayerID     int `json:"player_id" binding:"required"`
}

// WebSocketMessage represents messages sent via WebSocket for real-time updates
type WebSocketMessage struct {
	Type string      `json:"type"` // "lap_completed", "tournament_started", "tournament_finished"
	Data interface{} `json:"data"`
}

// LapCompletedData represents data sent when a lap is completed
type LapCompletedData struct {
	Tournament  Tournament  `json:"tournament"`
	Player      Player      `json:"player"`
	Lap         Lap         `json:"lap"`
	PlayerStats PlayerStats `json:"player_stats"`
	NewPosition int         `json:"new_position"`
	IsFinished  bool        `json:"is_finished"`
	IsWinner    bool        `json:"is_winner"`
}

// TournamentStatus constants
const (
	TournamentStatusCreated  = "created"
	TournamentStatusActive   = "active"
	TournamentStatusFinished = "finished"
)

// RaceFinishedData represents data sent when the race is completed
type RaceFinishedData struct {
	Tournament Tournament      `json:"tournament"`
	Winner     Player          `json:"winner"`
	FinalStats TournamentStats `json:"final_stats"`
}

// LapRollbackData represents data sent when a lap is rolled back
type LapRollbackData struct {
	Tournament    Tournament      `json:"tournament"`
	Player        Player          `json:"player"`
	RolledBackLap Lap             `json:"rolled_back_lap"`
	NewPosition   int             `json:"new_position"`
	UpdatedStats  TournamentStats `json:"updated_stats"`
}

// Race represents a race within a tournament for a specific group
type Race struct {
	ID           int        `json:"id" db:"id"`
	TournamentID int        `json:"tournamentId" db:"tournament_id"`
	GroupID      int        `json:"groupId" db:"group_id"`
	Status       string     `json:"status" db:"status"`
	StartTime    time.Time  `json:"startTime" db:"start_time"`
	EndTime      *time.Time `json:"endTime,omitempty" db:"end_time"`
	CreatedAt    time.Time  `json:"createdAt" db:"created_at"`
}

// RaceState represents the current state of a race with participants and lap data
type RaceState struct {
	ID             int               `json:"id"`
	TournamentID   int               `json:"tournamentId"`
	TournamentName string            `json:"tournamentName"`
	GroupID        int               `json:"groupId"`
	GroupName      string            `json:"groupName"`
	Status         string            `json:"status"`
	LapLimit       int               `json:"lapLimit"`
	StartTime      time.Time         `json:"startTime"`
	EndTime        *time.Time        `json:"endTime,omitempty"`
	Riders         []Rider           `json:"riders"`
	LapData        map[int][]RaceLap `json:"lapData"`
}

// RaceLap represents a single lap crossing in a race
type RaceLap struct {
	LapNumber     int       `json:"lapNumber"`
	CrossingOrder int       `json:"crossingOrder"`
	Timestamp     time.Time `json:"timestamp"`
}

// RaceLapData represents lap data returned when recording a lap
type RaceLapData struct {
	RiderID       int       `json:"riderId"`
	LapNumber     int       `json:"lapNumber"`
	CrossingOrder int       `json:"crossingOrder"`
	Timestamp     time.Time `json:"timestamp"`
}

// RaceRanking represents final race rankings
type RaceRanking struct {
	Rank          int    `json:"rank"`
	RiderID       int    `json:"riderId"`
	RiderNumber   int    `json:"riderNumber"`
	RiderName     string `json:"riderName"`
	LapsCompleted int    `json:"lapsCompleted"`
	TotalTime     string `json:"totalTime,omitempty"`
}

// RaceStatistics represents comprehensive race analytics
type RaceStatistics struct {
	Race        RaceState     `json:"race"`
	TotalLaps   int           `json:"totalLaps"`
	AverageLaps float64       `json:"averageLaps"`
	FastestLap  *FastestLap   `json:"fastestLap,omitempty"`
	LapPattern  []LapPattern  `json:"lapPattern"`
	Rankings    []RaceRanking `json:"rankings"`
}

// FastestLap represents the fastest single lap in the race
type FastestLap struct {
	RiderID       int           `json:"riderId"`
	RiderNumber   int           `json:"riderNumber"`
	RiderName     string        `json:"riderName"`
	LapNumber     int           `json:"lapNumber"`
	Duration      time.Duration `json:"duration"`
	CrossingOrder int           `json:"crossingOrder"`
	Timestamp     time.Time     `json:"timestamp"`
}

// LapPattern represents lap completion pattern over time
type LapPattern struct {
	CrossingOrder  int           `json:"crossingOrder"`
	RiderID        int           `json:"riderId"`
	RiderNumber    int           `json:"riderNumber"`
	LapNumber      int           `json:"lapNumber"`
	Timestamp      time.Time     `json:"timestamp"`
	TimeSinceStart time.Duration `json:"timeSinceStart"`
}

// Race status constants
const (
	RaceStatusActive   = "active"
	RaceStatusFinished = "finished"
)

// TournamentRanking represents the final ranking of a rider in a tournament
type TournamentRanking struct {
	Rank              int        `json:"rank"`
	RiderID           int        `json:"riderId"`
	RiderNumber       int        `json:"riderNumber"`
	RiderName         string     `json:"riderName"`
	GroupID           int        `json:"groupId"`
	GroupName         string     `json:"groupName"`
	TotalLaps         int        `json:"totalLaps"`
	RacesParticipated int        `json:"racesParticipated"`
	TotalTime         string     `json:"totalTime,omitempty"`
	AverageLapTime    string     `json:"averageLapTime,omitempty"`
	FirstLapTime      *time.Time `json:"firstLapTime,omitempty"`
	LastLapTime       *time.Time `json:"lastLapTime,omitempty"`
}

// TournamentResults represents final tournament results with rankings
type TournamentResults struct {
	Tournament Tournament          `json:"tournament"`
	Rankings   []TournamentRanking `json:"rankings"`
	RaceCount  int                 `json:"raceCount"`
	FinishedAt time.Time           `json:"finishedAt"`
}

// WebSocket message types
const (
	WSMessageTypeLapCompleted       = "lap_completed"
	WSMessageTypeTournamentStarted  = "tournament_started"
	WSMessageTypeTournamentFinished = "tournament_finished"
	WSMessageTypePlayerStats        = "player_stats"
	WSMessageTypeRaceFinished       = "race_finished"
	WSMessageTypePlayerFinished     = "player_finished"
	WSMessageTypeLapRollback        = "lap_rollback"
	WSMessageTypeRaceLapRecorded    = "race_lap_recorded"
	WSMessageTypeRaceUndoLap        = "race_undo_lap"
	WSMessageTypeTournamentRankings = "tournament_rankings"
)
