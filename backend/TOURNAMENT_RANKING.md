# Tournament Ranking & Finishing System

This document explains the tournament ranking system and how to integrate it into your frontend application.

## Overview

The tournament system allows you to:
1. Create and manage tournaments
2. Start and finish tournaments
3. Calculate final rankings across all races
4. View detailed performance statistics for each rider
5. Broadcast results via WebSocket for real-time displays

## APIs for Tournament Management

### Finishing a Tournament

When a tournament is completed, use this endpoint to mark it as finished and calculate final rankings:

```http
POST /api/tournaments/:id/finish
```

**Response:**
```json
{
  "success": true,
  "message": "Tournament has been marked as finished",
  "tournament": {
    "id": 1,
    "name": "مسابقات قهرمانی زمستان",
    "status": "finished",
    "lap_limit": 10,
    "start_time": "2023-01-15T10:00:00Z",
    "end_time": "2023-01-15T15:30:00Z"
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
    }
  ]
}
```

### Getting Tournament Rankings

To retrieve the current rankings for a tournament (even before it's finished):

```http
GET /api/tournaments/:id/rankings
```

**Response:**
```json
{
  "tournament": {
    "id": 1,
    "name": "مسابقات قهرمانی زمستان",
    "status": "active",
    "lap_limit": 10,
    "start_time": "2023-01-15T10:00:00Z",
    "end_time": null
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
    }
  ],
  "raceCount": 3,
  "finishedAt": "2023-01-15T15:30:00Z"
}
```

## Public Scoreboard APIs

For public displays and scoreboards, use these simplified endpoints that don't require authentication:

### Public Tournament List

```http
GET /api/public/tournaments
```

### Public Tournament Rankings

```http
GET /api/public/tournaments/:id/rankings
```

### Public Race Results

```http
GET /api/public/races/:id/results
```

## Ranking Algorithm

The tournament ranking algorithm considers:

1. **Total Laps Completed** (primary sort) - The sum of all laps completed across all races
2. **Total Race Time** (secondary sort) - From first lap to last lap
3. **Average Lap Time** - The average time per lap across all races
4. **Race Participation** - How many races the rider participated in

## WebSocket Integration

To receive real-time updates of tournament rankings, connect to the WebSocket endpoint:

```javascript
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  
  // Tournament ranking updates
  if (data.type === 'tournament_rankings') {
    updateScoreboard(data.data.rankings);
  }
  
  // Tournament finished event
  if (data.type === 'tournament_finished') {
    showFinalResults(data.data);
    playFinishSound();
  }
};
```

## Frontend Integration Examples

### Displaying Tournament Rankings Table

```html
<table id="rankings-table">
  <thead>
    <tr>
      <th>Rank</th>
      <th>Number</th>
      <th>Name</th>
      <th>Group</th>
      <th>Laps</th>
      <th>Total Time</th>
      <th>Avg. Lap</th>
    </tr>
  </thead>
  <tbody id="rankings-body"></tbody>
</table>

<script>
  async function loadRankings(tournamentId) {
    const response = await fetch(`/api/tournaments/${tournamentId}/rankings`);
    const data = await response.json();
    
    const tbody = document.getElementById('rankings-body');
    tbody.innerHTML = '';
    
    data.rankings.forEach(rider => {
      const row = document.createElement('tr');
      
      // Add classes for top positions
      if (rider.rank <= 3) {
        row.classList.add(`rank-${rider.rank}`);
      }
      
      row.innerHTML = `
        <td>${rider.rank}</td>
        <td>${rider.riderNumber}</td>
        <td>${rider.riderName}</td>
        <td>${rider.groupName}</td>
        <td>${rider.totalLaps}</td>
        <td>${rider.totalTime || '-'}</td>
        <td>${rider.averageLapTime || '-'}</td>
      `;
      
      tbody.appendChild(row);
    });
  }
  
  // Initial load
  loadRankings(1);
  
  // Connect to WebSocket for real-time updates
  const ws = new WebSocket('ws://localhost:8080/ws');
  ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    if (data.type === 'tournament_rankings') {
      // Refresh the table
      const tbody = document.getElementById('rankings-body');
      tbody.innerHTML = '';
      
      data.data.rankings.forEach(rider => {
        // (Same rendering code as above)
      });
    }
  };
</script>
```

### Displaying Victory Screen

```javascript
function showVictoryScreen(tournamentResults) {
  // Get top 3 riders
  const topThree = tournamentResults.rankings.slice(0, 3);
  
  // Create podium display
  const podium = document.getElementById('podium');
  podium.innerHTML = `
    <div class="podium-container">
      <div class="podium-place second-place">
        <div class="rider-number">#${topThree[1]?.riderNumber || ''}</div>
        <div class="rider-name">${topThree[1]?.riderName || ''}</div>
        <div class="platform">2</div>
      </div>
      <div class="podium-place first-place">
        <div class="rider-number">#${topThree[0]?.riderNumber || ''}</div>
        <div class="rider-name">${topThree[0]?.riderName || ''}</div>
        <div class="platform">1</div>
      </div>
      <div class="podium-place third-place">
        <div class="rider-number">#${topThree[2]?.riderNumber || ''}</div>
        <div class="rider-name">${topThree[2]?.riderName || ''}</div>
        <div class="platform">3</div>
      </div>
    </div>
    <div class="tournament-name">${tournamentResults.tournament.name}</div>
  `;
  
  // Show the victory screen
  document.getElementById('victory-screen').classList.add('visible');
  
  // Play victory sound
  playVictoryMusic();
}

// Connect to WebSocket for tournament finish event
const ws = new WebSocket('ws://localhost:8080/ws');
ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'tournament_finished') {
    showVictoryScreen(data.data);
  }
};
```

## Frontend Button Implementation

Add these buttons to your tournament management interface:

```html
<!-- Tournament Actions -->
<div class="tournament-actions">
  <button id="start-tournament" onclick="startTournament(tournamentId)">
    Start Tournament
  </button>
  
  <button id="finish-tournament" onclick="finishTournament(tournamentId)">
    Finish Tournament & Calculate Rankings
  </button>
</div>

<script>
  async function startTournament(id) {
    if (confirm('Are you sure you want to start this tournament?')) {
      const response = await fetch(`/api/tournaments/${id}/start`, {
        method: 'POST'
      });
      const result = await response.json();
      
      if (result.success) {
        alert('Tournament started successfully');
        location.reload();
      } else {
        alert(`Error: ${result.message}`);
      }
    }
  }
  
  async function finishTournament(id) {
    if (confirm('Are you sure you want to finish this tournament and calculate final rankings?')) {
      const response = await fetch(`/api/tournaments/${id}/finish`, {
        method: 'POST'
      });
      const result = await response.json();
      
      if (result.success) {
        alert('Tournament finished successfully. Final rankings have been calculated.');
        window.location.href = `/tournaments/${id}/rankings`;
      } else {
        alert(`Error: ${result.message}`);
      }
    }
  }
</script>
```

## Design Considerations

1. **Resilience** - The system can handle races that have ended prematurely or have missing data
2. **Performance** - Ranking calculations are optimized for large tournaments with many riders
3. **Real-time Updates** - All changes are broadcast via WebSocket for instant display
4. **Public/Private APIs** - Separate endpoints for authenticated users and public displays
5. **Error Handling** - Graceful handling of incomplete data or system errors

## Troubleshooting

If rankings appear incorrect:

1. Check that all races have been properly finished
2. Verify that lap records are correct (look for mistakes in lap recording)
3. Use the validation endpoints to check data integrity
4. Try finishing the tournament again with `POST /api/tournaments/:id/finish`
