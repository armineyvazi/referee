# Judge Panel Backend Implementation - Complete Guide

## Overview
You need to implement the backend API and WebSocket functionality for a motorcycle racing judge panel system. The system allows judges to record lap completions in real-time, track rider positions, and automatically calculate rankings.

## Technology Stack
- **Language**: Go (Golang)
- **Framework**: Any (Gin, Echo, or standard net/http)
- **Database**: PostgreSQL or MySQL
- **WebSocket**: gorilla/websocket or similar
- **Port**: 8080

---

## 1. Database Schema

### Tables Required

\`\`\`sql
-- Groups/Categories table (e.g., "250 Juniors", "450 Intermediate")
CREATE TABLE groups (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    rider_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Riders/Participants table
CREATE TABLE riders (
    id SERIAL PRIMARY KEY,
    number INTEGER NOT NULL UNIQUE,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    group_id INTEGER NOT NULL REFERENCES groups(id) ON DELETE RESTRICT,
    motorcycle VARCHAR(255) NOT NULL,
    team_name VARCHAR(255),
    phone_number VARCHAR(20) NOT NULL,
    national_id VARCHAR(20) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_group_id (group_id),
    INDEX idx_number (number)
);

-- Tournaments table (one tournament can have MANY races)
CREATE TABLE tournaments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    lap_limit INTEGER NOT NULL DEFAULT 10,
    status VARCHAR(20) NOT NULL DEFAULT 'created', -- created, active, finished
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMP,
    finished_at TIMESTAMP
);

-- Races table (MANY races per tournament - one race per group)
-- Example: Tournament "Winter Championship" has races for:
--   - Race 1: Group "250 Juniors"
--   - Race 2: Group "450 Intermediate"  
--   - Race 3: Group "Superbike Open"
CREATE TABLE races (
    id SERIAL PRIMARY KEY,
    tournament_id INTEGER NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    group_id INTEGER NOT NULL REFERENCES groups(id) ON DELETE RESTRICT,
    status VARCHAR(20) NOT NULL DEFAULT 'active', -- active, finished
    lap_limit INTEGER NOT NULL,
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    finished_at TIMESTAMP,
    INDEX idx_tournament_id (tournament_id),
    INDEX idx_group_id (group_id),
    UNIQUE(tournament_id, group_id) -- One race per group per tournament
);

-- Race participants (which riders are in which race)
CREATE TABLE race_participants (
    id SERIAL PRIMARY KEY,
    race_id INTEGER NOT NULL REFERENCES races(id) ON DELETE CASCADE,
    rider_id INTEGER NOT NULL REFERENCES riders(id) ON DELETE CASCADE,
    laps_completed INTEGER DEFAULT 0,
    rank INTEGER,
    finished_at TIMESTAMP,
    UNIQUE(race_id, rider_id),
    INDEX idx_race_id (race_id),
    INDEX idx_rider_id (rider_id)
);

-- Lap records (each time a rider crosses the finish line)
CREATE TABLE lap_records (
    id SERIAL PRIMARY KEY,
    race_id INTEGER NOT NULL REFERENCES races(id) ON DELETE CASCADE,
    rider_id INTEGER NOT NULL REFERENCES riders(id) ON DELETE CASCADE,
    lap_number INTEGER NOT NULL,
    crossing_order INTEGER NOT NULL, -- What position they crossed (1st, 2nd, 3rd...)
    recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_race_rider (race_id, rider_id),
    INDEX idx_race_lap (race_id, lap_number)
);
\`\`\`

---

## 2. Core API Endpoints

// ... existing code ...

### Tournament Management

#### GET /api/tournaments
Fetch all tournaments
\`\`\`json
// Response
[
  {
    "id": 1,
    "name": "مسابقات قهرمانی زمستان",
    "lap_limit": 10,
    "status": "active",
    "created_at": "2025-01-15T09:00:00Z",
    "started_at": "2025-01-15T10:00:00Z",
    "finished_at": null
  }
]
\`\`\`

#### POST /api/tournaments
Create a new tournament
\`\`\`json
// Request
{
  "name": "مسابقات قهرمانی زمستان",
  "lapLimit": 10
}

// Response
{
  "id": 1,
  "name": "مسابقات قهرمانی زمستان",
  "lap_limit": 10,
  "status": "created",
  "created_at": "2025-01-15T09:00:00Z"
}
\`\`\`

#### POST /api/tournaments/:id/start
Start a tournament (change status from 'created' to 'active')
\`\`\`json
// Response
{
  "id": 1,
  "name": "مسابقات قهرمانی زمستان",
  "lap_limit": 10,
  "status": "active",
  "created_at": "2025-01-15T09:00:00Z",
  "started_at": "2025-01-15T10:00:00Z"
}

// Implementation:
// 1. Set tournament.status = 'active'
// 2. Set tournament.started_at = NOW()
// 3. Return updated tournament
\`\`\`

---

### Race Management (CRITICAL FOR JUDGE PANEL)

#### POST /api/races
Create a new race for a specific group within a tournament
\`\`\`json
// Request
{
  "tournamentId": 1,
  "groupId": 1
}

// Response
{
  "id": 1,
  "tournamentId": 1,
  "groupId": 1,
  "groupName": "۲۵۰ جوانان",
  "status": "active",
  "lapLimit": 10,
  "startedAt": "2025-01-15T10:30:00Z",
  "participants": [
    {
      "riderId": 1,
      "number": 23,
      "name": "علی محمدی",
      "lapsCompleted": 0,
      "crossingOrder": [],
      "rank": null
    }
  ]
}

// Implementation:
// 1. Verify tournament exists
// 2. Get lap_limit from tournament
// 3. Fetch all riders in the specified group
// 4. Create race record
// 5. Create race_participants entries for each rider
// 6. Return race with full participant list
\`\`\`

#### GET /api/races/:id
Fetch current race state with all participants
\`\`\`json
{
  "raceId": 1,
  "tournamentId": 1,
  "groupId": 1,
  "groupName": "۲۵۰ جوانان",
  "status": "active",
  "lapLimit": 10,
  "startedAt": "2025-01-15T10:30:00Z",
  "participants": [
    {
      "riderId": 1,
      "number": 23,
      "name": "علی محمدی",
      "lapsCompleted": 3,
      "crossingOrder": [1, 2, 3],
      "rank": 1,
      "lastLapTime": "2025-01-15T10:30:45Z"
    }
  ]
}
\`\`\`

#### POST /api/races/:id/finish
**Manually finish a race (NEW ENDPOINT)**
\`\`\`json
// Request: Empty body

// Response
{
  "success": true,
  "raceId": 1,
  "status": "finished",
  "finishedAt": "2025-01-15T10:45:00Z",
  "finalRankings": [
    {
      "rank": 1,
      "riderId": 5,
      "riderNumber": 23,
      "riderName": "علی محمدی",
      "lapsCompleted": 8
    }
  ]
}

// Implementation:
// 1. Verify race exists (return 404 if not)
// 2. Verify race is active (return 400 if already finished)
// 3. Set race.status = 'finished'
// 4. Set race.finished_at = NOW()
// 5. Calculate final rankings
// 6. Broadcast race_finished WebSocket event
// 7. Return final results

// ERROR HANDLING:
// - If race doesn't exist: 404 with {"code":"RACE_NOT_FOUND","error":"Race not found","message":"Race with ID X does not exist"}
// - If race already finished: 400 with {"code":"RACE_ALREADY_FINISHED","error":"Race already finished"}
\`\`\`

---

## 3. Judge Panel Core API (MOST IMPORTANT)

// ... existing code ...

### POST /api/races/:id/record-lap
Record a lap completion when judge taps a rider number

// ... existing code ...

### POST /api/races/:id/undo-lap
**Remove the LAST recorded lap for a rider (NEW ENDPOINT - Simpler than DELETE)**
\`\`\`json
// Request
{
  "riderId": 1
}

// Backend Logic:
// 1. Find the most recent lap_record for this rider in this race
// 2. Delete that lap_record
// 3. Decrement race_participants.laps_completed
// 4. Recalculate rankings
// 5. Broadcast WebSocket update

// Response
{
  "success": true,
  "riderId": 1,
  "newLapCount": 2
}
\`\`\`

// ... existing code ...

## 8. Implementation Checklist

### Phase 1: Database & Basic CRUD
- [ ] Set up database with all tables
- [ ] Implement Group CRUD endpoints
- [ ] Implement Rider CRUD endpoints  
- [ ] Implement Tournament CRUD endpoints
- [ ] **Implement POST /api/tournaments/:id/start**
- [ ] Test with Postman/curl

### Phase 2: Race Management
- [ ] Implement POST /api/races (create race with participants)
- [ ] Implement GET /api/races/:id (fetch race state)
- [ ] **Implement POST /api/races/:id/finish (manual finish)**
- [ ] Test race creation flow
- [ ] Test race finish endpoint

### Phase 3: Judge Panel Core (CRITICAL)
- [ ] Implement POST /api/races/:id/record-lap
- [ ] Implement crossing order calculation logic
- [ ] Implement ranking algorithm
- [ ] **Implement POST /api/races/:id/undo-lap (error correction)**
- [ ] Test lap recording with multiple riders
- [ ] Test undo lap functionality

// ... existing code ...

## 11. Error Handling

Return proper HTTP status codes:
- **200**: Success
- **201**: Created
- **204**: No Content (successful deletion)
- **400**: Bad Request (validation errors, duplicate number, race already finished)
- **404**: Not Found (invalid race/rider ID) **← IMPORTANT FOR /api/races/:id/finish**
- **409**: Conflict (race already finished)
- **500**: Internal Server Error

Error response format:
\`\`\`json
{
  "error": "Race not found",
  "message": "Race with ID 4 does not exist",
  "code": "RACE_NOT_FOUND"
}
\`\`\`

**Common Error Codes:**
- `RACE_NOT_FOUND` - Race ID doesn't exist in database
- `RACE_ALREADY_FINISHED` - Trying to record lap or finish an already finished race
- `DUPLICATE_RIDER_NUMBER` - Rider number already exists
- `GROUP_HAS_RIDERS` - Cannot delete group with registered riders
- `RIDER_NOT_IN_RACE` - Trying to record lap for rider not in this race

---

## 12. Tournament-Race Relationship (IMPORTANT)

**Key Concept:** One Tournament → Many Races

A tournament is a container for multiple races. Each race is for a specific group.

**Example Flow:**
1. Admin creates tournament "Winter Championship 2025" with lap_limit=10
2. Admin starts the tournament (status becomes 'active')
3. Admin creates races:
   - Race 1: Tournament #1, Group "250 Juniors" → gets lap_limit=10 from tournament
   - Race 2: Tournament #1, Group "450 Intermediate" → gets lap_limit=10 from tournament
   - Race 3: Tournament #1, Group "Superbike Open" → gets lap_limit=10 from tournament
4. Each race runs independently with its own judge panel
5. Each race finishes independently

**Database Constraint:**
- `UNIQUE(tournament_id, group_id)` ensures one race per group per tournament
- If you try to create a second race for the same group in the same tournament, return error

**Why This Design?**
- Tournaments organize multiple races under one event
- Each group races separately (different skill levels)
- Results can be viewed per race or aggregated per tournament
- lap_limit is set at tournament level and inherited by all races

---

## Summary

**The judge panel backend is essentially:**
1. A race state manager that tracks which riders are in which races
2. A lap recording system that captures finish line crossings in order
3. A ranking calculator that sorts riders by laps + crossing order
4. A WebSocket broadcaster that pushes updates to all connected judges/screens in real-time
5. **A tournament-race relationship manager where one tournament contains many races**

**Critical endpoints:**
- `POST /api/tournaments` - Create tournament
- `POST /api/tournaments/:id/start` - Start tournament
- `POST /api/races` - Create a race for a specific group
- `POST /api/races/:id/record-lap` - Judge taps rider number
- `POST /api/races/:id/undo-lap` - Error correction (undo last lap)
- `POST /api/races/:id/finish` - **Manually finish race (judges decide when to end)**
- `ws://localhost:8080/ws` - Real-time updates

**Tournament showing issue:**
The tournament list expects the API to return tournaments. Make sure:
1. POST /api/tournaments creates tournaments correctly
2. GET /api/tournaments returns an array of tournaments
3. Each tournament has: id, name, lap_limit, status, created_at, started_at, finished_at

Implement these with proper database transactions, WebSocket broadcasting, and you'll have a fully functional judge panel system!
\`\`\`

```tsx file="" isHidden
