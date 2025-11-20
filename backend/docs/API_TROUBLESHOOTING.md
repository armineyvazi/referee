# API Troubleshooting Guide

## Common API Issues and Solutions

### 1. "404 Not Found" for POST /api/races

**Problem:**
```
[GIN] 2025/11/18 - 20:52:56 | 404 | 6.154958ms | ::1 | POST "/api/races"
```

This error occurs when the server cannot find the `/api/races` endpoint, despite it being defined in the code.

**Possible Causes & Solutions:**

1. **CORS Pre-flight OPTIONS Request**
   - When making cross-origin requests with custom headers, browsers send an OPTIONS request first
   - Check if your client is correctly handling pre-flight requests
   - Solution: Use the updated CORS middleware (`internal/middleware/cors.go`)

2. **URL Format Issues**
   - Ensure you're using the correct URL format: `http://localhost:8080/api/races`
   - Check for typos or trailing slashes
   - Verify port number (8080 is the default)

3. **Server Not Started or Different Port**
   - Ensure the server is running: `go run cmd/main.go`
   - Check logs for successful startup: `Server starting on port 8080`
   - Verify no port conflicts with other services

4. **Request Content-Type Headers**
   - Ensure your request includes: `Content-Type: application/json`
   - The API expects JSON-formatted requests

5. **Request Format**
   - Verify your request payload matches exactly what the API expects:
   ```json
   {
     "tournamentId": 1,
     "groupId": 1
   }
   ```
   - Field names are case-sensitive
   - Both fields are required

6. **Database Setup**
   - Ensure database is properly initialized with required tables
   - Run: `./setup_db.sh --reset --sample-data` to reset and populate the database

7. **API Client Issue**
   - Try a different API client (curl, Postman, Thunder Client)
   - Example curl command:
   ```bash
   curl -X POST http://localhost:8080/api/races \
     -H "Content-Type: application/json" \
     -d '{"tournamentId": 1, "groupId": 1}'
   ```

### 2. Database-Related API Issues

**Prerequisites for POST /api/races:**
- The database must contain:
  - At least one tournament (check with `GET /api/tournaments`)
  - At least one group (check with `GET /api/groups`)
  - At least one rider in the specified group (check with `GET /api/riders?groupId=1`)

**Verify database setup:**
1. Check if tournaments exist:
   ```bash
   curl http://localhost:8080/api/tournaments
   ```

2. Check if groups exist:
   ```bash
   curl http://localhost:8080/api/groups
   ```

3. Check if riders exist in the group:
   ```bash
   curl http://localhost:8080/api/riders?groupId=1
   ```

If any of these return empty arrays, you need to create the prerequisite data first.

### 3. Request Debugging

To debug request issues, add these headers to your requests:
```
Accept: application/json
X-Debug: true
```

The API will return more detailed error information with these headers.

You can also check the server logs for detailed error messages.

### 4. Error Response Formats

The API uses consistent error response formats:

```json
{
  "error": "ERROR_CODE",
  "message": "Human-readable error message",
  "details": ["Additional context if available"]
}
```

Common error codes:
- `INVALID_INPUT` - Request validation failed
- `NOT_FOUND` - Resource doesn't exist
- `NO_RIDERS_IN_GROUP` - Group has no registered riders
- `DATABASE_ERROR` - Database operation failed

### 5. Testing the API Comprehensively

Use the test script to verify all API functionality:
```bash
./test_api.sh
```

Or test individual endpoints with curl:

```bash
# Create a group
curl -X POST http://localhost:8080/api/groups \
  -H "Content-Type: application/json" \
  -d '{"name": "Test Group"}'

# Create a tournament
curl -X POST http://localhost:8080/api/tournaments \
  -H "Content-Type: application/json" \
  -d '{"name": "Test Tournament", "lapLimit": 10}'

# Create a rider
curl -X POST http://localhost:8080/api/riders \
  -H "Content-Type: application/json" \
  -d '{
    "number": 99,
    "firstName": "Test",
    "lastName": "Rider",
    "groupId": 1,
    "nationalId": "1234567890"
  }'

# Then try creating a race
curl -X POST http://localhost:8080/api/races \
  -H "Content-Type: application/json" \
  -d '{"tournamentId": 1, "groupId": 1}'
```

## Advanced Troubleshooting

### Server Debugging

Enable debug logs:
```
GIN_MODE=debug go run cmd/main.go
```

Check all registered routes:
```
curl http://localhost:8080/api/docs
```

### CORS Issues

If you're calling the API from a web frontend, check:
1. Browser console for CORS errors
2. That the frontend origin is allowed in CORS configuration
3. See `docs/CORS_ISSUES.md` for detailed CORS troubleshooting

### Go Version Issues

If you see Go version mismatch errors:
1. Check your Go version: `go version`
2. Update Go if needed
3. Clean module cache: `go clean -modcache`
4. Rebuild dependencies: `go mod tidy`

## Common HTTP Status Codes

- **200 OK**: Request successful
- **201 Created**: Resource created successfully
- **400 Bad Request**: Invalid input
- **403 Forbidden**: CORS or authentication issue
- **404 Not Found**: Endpoint or resource not found
- **500 Internal Server Error**: Server-side error

## Contact Support

If you continue to experience issues after trying these solutions, please provide:
1. Exact request (method, URL, headers, body)
2. Complete error response or log
3. Database status (output of `GET /api/health`)
4. Client environment details (browser, Postman, etc.)