# Motorcycle Racing Judge Panel Backend 🏁

A comprehensive backend system for managing motorcycle racing tournaments with real-time race tracking and judge panel functionality, built with Go, PostgreSQL, and WebSockets.

## Features ⚡

### 🏆 Core Functionality
- **Group Management** - Racing categories (e.g., "۲۵۰ جوانان", "۴۵۰ متوسط")
- **Rider Registration** - Complete rider profiles with Persian/English support
- **Tournament Management** - Create and manage racing tournaments
- **Race Management** - Individual races within tournaments for specific groups
- **Judge Panel System** - Real-time lap recording when riders cross the finish line
- **Automated Rankings** - Instant calculation based on lap count and crossing order
- **Real-time Lap Tracking** - Live lap recording with crossing order
- **WebSocket Updates** - Real-time race updates for judges and spectators
- **Error Correction** - Undo capability for mistakenly recorded laps

### 🔧 Technical Features
- **RESTful API** - Complete CRUD operations for all entities
- **Real-time Communication** - WebSocket support for live updates
- **PostgreSQL Database** - Robust data storage with proper indexing
- **Docker Support** - Easy deployment with Docker containers
- **Comprehensive Validation** - Input validation and error handling
- **API Documentation** - Built-in endpoint documentation
- **Health Monitoring** - Database connection and system health checks

## Quick Start 🚀

### Prerequisites
- Go 1.21+
- PostgreSQL 13+
- Docker (optional)

### 1. Environment Setup

Create `.env` file:
```bash
DATABASE_URL=postgres://referee_user:referee_password@localhost:5432/referee_db?sslmode=disable
PORT=8080
GIN_MODE=release
```

### 2. Database Setup

```bash
# Start PostgreSQL (if using Docker)
docker run --name referee-postgres -e POSTGRES_DB=referee_db -e POSTGRES_USER=referee_user -e POSTGRES_PASSWORD=referee_password -p 5432:5432 -d postgres:13

# Run database initialization
psql -h localhost -U referee_user -d referee_db -f init.sql
```

### 3. Run the Application

```bash
# Install dependencies
go mod tidy

# Start the server
go run cmd/main.go
```

The API will be available at `http://localhost:8080`

## API Endpoints 📚

### Groups Management
```http
GET    /api/groups           # Get all racing groups
POST   /api/groups           # Create new group
DELETE /api/groups/:id       # Delete group (if no riders)
```

### Riders Management
```http
GET    /api/riders           # Get all riders (?groupId filter)
POST   /api/riders           # Register new rider
POST   /api/riders/batch     # Batch register riders
GET    /api/riders/:id       # Get rider details
PUT    /api/riders/:id       # Update rider
DELETE /api/riders/:id       # Delete rider
```

### Tournament Management
```http
GET    /api/tournaments                # Get all tournaments
POST   /api/tournaments                # Create tournament
GET    /api/tournaments/:id            # Get tournament details
POST   /api/tournaments/:id/start      # Start tournament
POST   /api/tournaments/:id/finish     # Finish tournament and calculate final rankings
GET    /api/tournaments/:id/stats      # Get tournament stats
GET    /api/tournaments/:id/races      # Get tournament races
GET    /api/tournaments/:id/rankings   # Get final tournament rankings
```

### Public Scoreboard API
```http
GET    /api/public/tournaments                # List all tournaments
GET    /api/public/tournaments/:id            # Get tournament details
GET    /api/public/tournaments/:id/rankings   # Get tournament rankings
GET    /api/public/tournaments/:id/races      # List races in tournament
GET    /api/public/races/:id/results          # Get race results
```

### Race Management (Judge Panel Core)
```http
POST   /api/races                      # Create race for group
GET    /api/races/:id                  # Get race state with participants
GET    /api/races/:id/statistics       # Get race analytics
POST   /api/races/:id/record-lap       # Record lap crossing (MAIN JUDGE PANEL FUNCTION)
POST   /api/races/:id/undo-lap         # Undo last lap (error correction)
POST   /api/races/:id/finish           # Finish race and finalize rankings
```

### System
```http
GET    /api/health                     # Health check
GET    /api/docs                       # API documentation
GET    /ws                             # WebSocket connection
```

## Usage Examples 💡

### Create Racing Groups
```bash
curl -X POST http://localhost:8080/api/groups \
  -H "Content-Type: application/json" \
  -d '{"name": "۲۵۰ جوانان"}'

curl -X POST http://localhost:8080/api/groups \
  -H "Content-Type: application/json" \
  -d '{"name": "۴۵۰ متوسط"}'
```

### Register a Rider
```bash
curl -X POST http://localhost:8080/api/riders \
  -H "Content-Type: application/json" \
  -d '{
    "number": 23,
    "firstName": "علی",
    "lastName": "محمدی",
    "groupId": 1,
    "motorcycle": "Honda CRF250",
    "teamName": "تیم سرعت",
    "phoneNumber": "09123456789",
    "nationalId": "0012345678"
  }'
```

### Create a Tournament
```bash
curl -X POST http://localhost:8080/api/tournaments \
  -H "Content-Type: application/json" \
  -d '{
    "name": "مسابقات قهرمانی زمستان ۱۴۰۳",
    "lapLimit": 15
  }'
```

### Finish a Tournament and Get Rankings
```bash
# Finish a tournament
curl -X POST http://localhost:8080/api/tournaments/1/finish

# Get tournament rankings
curl http://localhost:8080/api/tournaments/1/rankings
```

### Access Public Scoreboard API
```bash
# Get all tournaments for a public scoreboard
curl http://localhost:8080/api/public/tournaments

# Get tournament rankings for public display
curl http://localhost:8080/api/public/tournaments/1/rankings

# Get race results for public display
curl http://localhost:8080/api/public/races/1/results
```

### Start a Race
```bash
# Create race for group 1 in tournament 1
curl -X POST http://localhost:8080/api/races \
  -H "Content-Type: application/json" \
  -d '{"tournamentId": 1, "groupId": 1}'

# Record a lap crossing (core judge panel functionality)
curl -X POST http://localhost:8080/api/races/1/record-lap \
  -H "Content-Type: application/json" \
  -d '{"riderId": 1}'

# Fix an error - undo a mistaken lap record
curl -X POST http://localhost:8080/api/races/1/undo-lap \
  -H "Content-Type: application/json" \
  -d '{"riderId": 1}'

# Finish a race manually
curl -X POST http://localhost:8080/api/races/1/finish
```

## WebSocket Events 🔄

Connect to `ws://localhost:8080/ws` to receive real-time updates:

### Event Types
- `race_lap_recorded` - Rider crosses finish line
- `race_undo_lap` - Lap correction made
- `race_finished` - Race completed with final rankings
- `tournament_started` - Tournament begins
- `tournament_finished` - Tournament ends
- `tournament_rankings` - Final tournament rankings calculated

### Example WebSocket Messages

#### Lap Recorded Event
```json
{
  "type": "race_lap_recorded",
  "data": {
    "riderId": 1,
    "lapNumber": 3,
    "crossingOrder": 15,
    "timestamp": "2025-01-15T10:30:45Z"
  }
}
```

#### Tournament Rankings Event
```json
{
  "type": "tournament_rankings",
  "data": {
    "tournament": {
      "id": 1,
      "name": "مسابقات قهرمانی زمستان",
      "status": "finished",
      "lap_limit": 10,
      "start_time": "2025-01-15T10:00:00Z",
      "end_time": "2025-01-15T12:30:00Z"
    },
    "rankings": [
      {
        "rank": 1,
        "riderId": 5,
        "riderNumber": 23,
        "riderName": "علی محمدی",
        "groupId": 1,
        "groupName": "۲۵۰ جوانان",
        "totalLaps": 45,
        "racesParticipated": 3,
        "totalTime": "01:45.876",
        "averageLapTime": "2.353s"
      },
      {
        "rank": 2,
        "riderId": 8,
        "riderNumber": 42,
        "riderName": "حسن احمدی",
        "groupId": 1,
        "groupName": "۲۵۰ جوانان",
        "totalLaps": 43,
        "racesParticipated": 3,
        "totalTime": "01:52.134",
        "averageLapTime": "2.607s"
      }
    ],
    "raceCount": 3,
    "finishedAt": "2025-01-15T12:30:00Z"
  }
}
```

#### Race Finished Event
```json
{
  "type": "race_finished",
  "data": {
    "raceId": 1,
    "finishedAt": "2025-01-15T10:45:00Z",
    "finalRankings": [
      {
        "rank": 1,
        "riderId": 5,
        "riderNumber": 23,
        "riderName": "علی محمدی",
        "lapsCompleted": 10,
        "totalTime": "15:23.456"
      }
    ]
  }
}
```

## Database Schema 🗄️

### Main Tables
- **groups** - Racing categories
- **players** - Rider information (legacy name for compatibility)
- **tournaments** - Tournament details
- **races** - Individual races within tournaments
- **race_participants** - Riders in specific races
- **race_laps** - Lap crossing records
- **laps** - Tournament-level lap records (legacy)

### Key Relationships
- Riders belong to Groups
- Tournaments contain multiple Races
- Races are for specific Groups
- Race Laps track crossing order and timing

## Development 🔧

### Testing the API
```bash
# Run the comprehensive test script
./test_api.sh
```

### Building
```bash
# Build binary
go build -o referee cmd/main.go

# Build Docker image
docker build -t referee-backend .
```

### Running with Docker Compose
```bash
# Development environment
docker-compose up

# Production environment
docker-compose -f docker-compose.prod.yml up
```

## Project Structure 📁

```
backend/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── database/
│   │   └── database.go      # Database layer & queries
│   ├── handlers/
│   │   └── handlers.go      # HTTP request handlers
│   ├── middleware/
│   │   └── middleware.go    # CORS and other middleware
│   ├── models/
│   │   └── models.go        # Data structures & types
│   └── websocket/
│       └── hub.go           # WebSocket hub for real-time updates
├── Dockerfile               # Container configuration
├── go.mod                   # Go module dependencies
├── init.sql                 # Database schema
├── test_api.sh              # API test script
└── README.md                # This file
```

## Configuration ⚙️

### Environment Variables
- `DATABASE_URL` - PostgreSQL connection string
- `PORT` - Server port (default: 8080)
- `GIN_MODE` - Gin mode (debug/release)

### Default Configuration
- Server runs on port 8080
- Database connects to localhost:5432
- CORS enabled for development origins
- WebSocket endpoint at `/ws`

## Error Handling 🚨

The API provides standardized error responses:

```json
{
  "error": "INVALID_RIDER_NUMBER",
  "message": "Rider number 23 already exists",
  "details": ["Additional context if available"]
}
```

### Common Error Codes
- `INVALID_INPUT` - Malformed request data
- `MISSING_FIELD` - Required field not provided
- `DUPLICATE_RIDER_NUMBER` - Rider number already exists
- `RIDER_NOT_IN_RACE` - Rider not participating in this race
- `RACE_NOT_ACTIVE` - Race is already finished
- `GROUP_HAS_RIDERS` - Cannot delete group with riders
- `RACE_NOT_FOUND` - Specified race doesn't exist
- `NO_LAPS_TO_UNDO` - No lap records to remove
- `DATABASE_ERROR` - Database operation failed

## Performance 📊

### Database Optimization
- Proper indexing on frequently queried fields
- Foreign key constraints for data integrity
- Optimized queries for race statistics
- Connection pooling for concurrent requests

### Caching Strategy
- In-memory race state caching
- WebSocket connection management
- Efficient lap crossing tracking

## Public Scoreboard Integration 🏆

The API includes a set of public endpoints specifically designed for integrating with digital scoreboards, display screens, and public websites:

### Main Features
- **Tournament Listings** - Show active and completed tournaments
- **Tournament Rankings** - Display rider standings by total laps and times
- **Race Results** - Show individual race outcomes and rankings
- **Group Statistics** - Display participant counts by category

### Implementation
- No authentication required for public endpoints
- Optimized responses with only necessary data
- Real-time updates via WebSocket
- Compatible with various display technologies (web, mobile, screens)

### Example Integration
```javascript
// Public scoreboard JavaScript example
async function loadTournamentRankings(tournamentId) {
  const response = await fetch(`http://localhost:8080/api/public/tournaments/${tournamentId}/rankings`);
  const data = await response.json();
  
  // Display rankings on scoreboard
  const rankingsElement = document.getElementById('rankings');
  rankingsElement.innerHTML = data.rankings
    .map(r => `<div class="ranking-row">
      <span class="rank">${r.rank}</span>
      <span class="number">#${r.riderNumber}</span>
      <span class="name">${r.riderName}</span>
      <span class="laps">${r.totalLaps} laps</span>
      <span class="time">${r.totalTime}</span>
    </div>`)
    .join('');
}

// Connect to WebSocket for real-time updates
const ws = new WebSocket('ws://localhost:8080/ws');
ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'tournament_rankings') {
    updateScoreboard(data.data);
  }
};
```

## Security 🔒

### Input Validation
- JSON schema validation
- SQL injection prevention
- XSS protection with proper escaping
- Rate limiting considerations

### CORS Configuration
- Configured for development environments
- Customizable origin whitelist
- Credential support for authenticated requests

## Monitoring 📈

### Health Checks
- Database connectivity monitoring
- WebSocket connection tracking
- System resource monitoring
- API endpoint availability

### Logging
- Request/response logging
- Error tracking and reporting
- Performance metrics
- WebSocket event logging

## Judge Panel Implementation Details 🏆

### Ranking Algorithm
The judge panel uses a sophisticated algorithm to determine rider positions:

1. Riders are primarily ranked by **laps completed** (descending)
2. If two riders have the same number of laps, they're ranked by their **latest lap crossing order** (ascending)

Example:
- Rider A: 5 laps, latest crossing = 3rd
- Rider B: 5 laps, latest crossing = 1st
- Rider C: 4 laps, latest crossing = 1st

Rankings: 
1. Rider B (5 laps, crossed 1st)
2. Rider A (5 laps, crossed 3rd)
3. Rider C (4 laps - fewer laps completed)

### Race Finish Rules
A race is finished when ANY rider reaches the lap limit:
- Race status changes to "finished" 
- Final rankings are calculated
- WebSocket "race_finished" event is sent
- No more laps can be recorded

### Error Correction
Judges can delete ANY lap record in case of mistakes:
1. Remove the lap_record
2. Decrement laps_completed
3. Recalculate all crossing_orders for that lap
4. Recalculate all rankings
5. Broadcast updates to all connected clients

## Contributing 🤝

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run the test suite
6. Submit a pull request

## License 📄

This project is licensed under the MIT License - see the LICENSE file for details.

## Support 💬

For questions or support:
- Create an issue on GitHub
- Contact the development team
- Check the API documentation at `/api/docs`

---

**Built with ❤️ for the motorcycle racing community**