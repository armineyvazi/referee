# Tournament Finishing System

This document describes the tournament finishing functionality in the referee backend system.

## Overview

The tournament finishing system enables users to:
- Mark tournaments as complete
- Calculate final rankings across all races
- Get detailed performance statistics for each rider
- Receive real-time updates via WebSocket

## API Endpoints

### Finish a Tournament

```http
POST /api/tournaments/:id/finish
```

This endpoint marks a tournament as finished, calculates final rankings, and closes all active races. It returns comprehensive results including rider rankings.

**Request:** None (empty body)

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
      "averageLapTime": "2.353s",
      "firstLapTime": "2023-01-15T10:30:45Z",
      "lastLapTime": "2023-01-15T12:15:21Z"
    }
  ]
}
```

### Get Tournament Rankings

```http
GET /api/tournaments/:id/rankings
```

Retrieve the current rankings for a tournament at any time (before, during, or after a tournament).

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

### Public Scoreboard API

For public displays (no authentication required):

```http
GET /api/public/tournaments/:id/rankings
```

Returns the same data as the authenticated endpoint but is accessible without authentication for public displays.

## Ranking Algorithm

The tournament ranking calculation uses the following criteria:

1. **Total Laps Completed** (primary sort) - More laps = higher ranking
2. **Total Race Time** (secondary sort) - Less time = higher ranking when lap counts are equal
3. **Averages & Metrics:**
   - Total time from first to last lap
   - Average lap time calculation
   - Number of races participated in

## WebSocket Integration

To receive real-time updates when tournament rankings change, connect to the WebSocket endpoint and listen for the following message types:

### Tournament Rankings Event

```json
{
  "type": "tournament_rankings",
  "data": {
    "tournament": {
      "id": 1,
      "name": "مسابقات قهرمانی زمستان",
      "status": "finished",
      "lap_limit": 10,
      "start_time": "2023-01-15T10:00:00Z",
      "end_time": "2023-01-15T12:30:00Z"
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
    "finishedAt": "2023-01-15T12:30:00Z"
  }
}
```

## Frontend Integration

Here's a basic example of connecting to the WebSocket for real-time tournament rankings:

```javascript
// Connect to WebSocket
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  
  if (data.type === 'tournament_rankings') {
    // Update the UI with new rankings
    updateRankingsTable(data.data.rankings);
  }
};

// Function to update the rankings table
function updateRankingsTable(rankings) {
  const tableBody = document.getElementById('rankings-body');
  tableBody.innerHTML = '';
  
  rankings.forEach(rider => {
    const row = document.createElement('tr');
    row.innerHTML = `
      <td>${rider.rank}</td>
      <td>${rider.riderNumber}</td>
      <td>${rider.riderName}</td>
      <td>${rider.groupName}</td>
      <td>${rider.totalLaps}</td>
      <td>${rider.totalTime || '-'}</td>
      <td>${rider.averageLapTime || '-'}</td>
    `;
    tableBody.appendChild(row);
  });
}

// Function to finish tournament
async function finishTournament(id) {
  if (confirm('Are you sure you want to finish this tournament and calculate final rankings?')) {
    const response = await fetch(`/api/tournaments/${id}/finish`, {
      method: 'POST'
    });
    const result = await response.json();
    
    if (result.success) {
      alert('Tournament finished successfully!');
      // Update UI to show final results
      updateRankingsTable(result.rankings);
    } else {
      alert(`Error: ${result.message}`);
    }
  }
}
```

## Error Handling

Common error scenarios:

1. **Tournament not found:**
   ```json
   {
     "error": "Tournament not found",
     "message": "Tournament with ID 123 does not exist",
     "code": "TOURNAMENT_NOT_FOUND"
   }
   ```

2. **Tournament already finished:**
   ```json
   {
     "error": "Tournament already finished",
     "message": "This tournament has already been marked as finished",
     "code": "TOURNAMENT_ALREADY_FINISHED"
   }
   ```

3. **No races in tournament:**
   ```json
   {
     "error": "Failed to calculate rankings",
     "message": "tournament with ID 1 has no races",
     "code": "RANKING_CALCULATION_ERROR"
   }
   ```

## Best Practices

1. **Always check tournament status** before trying to finish it
2. **Poll rankings periodically** even if using WebSocket, as a fallback
3. **Implement proper error handling** to deal with edge cases
4. **Consider rate limiting** for public endpoints in production

## Implementation Notes

- When a tournament is finished, all active races within it are automatically finished as well
- Rankings are calculated across all races in the tournament, not just active ones
- A rider's total time is calculated from their first recorded lap to their last recorded lap
- The system is designed to handle cases where a rider didn't participate in all races