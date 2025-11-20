# Fixing "Tournament not found" Error

When making a POST request to the `/api/races` endpoint, you may encounter this error:

```
{"error":"Tournament not found"}
```

## Explanation

This error indicates that you're trying to create a race with a tournament ID that doesn't exist in the database. The `tournamentId` value you're providing refers to a tournament that either:
- Has never been created
- Has been deleted
- Has a different ID than what you're specifying

## Solution

### Option 1: Create a New Tournament First

Before creating a race, you need to ensure a tournament exists:

```bash
# 1. Create a tournament
curl -X POST http://localhost:8080/api/tournaments \
  -H "Content-Type: application/json" \
  -H "Origin: http://127.0.0.1:3000" \
  -d '{"name":"Winter Championship","lapLimit":10}'

# Note the tournament ID in the response
# You'll see something like: {"tournament":{"id":1,...}}
```

### Option 2: Find Existing Tournament IDs

You can check which tournament IDs exist in your database:

```bash
# Get all tournaments and their IDs
curl http://localhost:8080/api/tournaments \
  -H "Origin: http://127.0.0.1:3000"
```

### Option 3: Run the Setup Script

We've created a script that automatically checks and creates necessary data:

```bash
# Run the setup script
cd backend
./setup_test_data.sh
```

This script will:
1. Check if tournaments exist, and create one if needed
2. Check if groups exist, and create them if needed
3. Check if riders exist in a group, and create one if needed
4. Test creating a race with the correct IDs

## Common Mistakes

1. **Using hardcoded IDs**: Don't assume tournament ID 1 exists. Always query for existing tournaments first.

2. **Missing prerequisites**: Before creating a race, you need:
   - At least one tournament
   - At least one group
   - At least one rider in the group

3. **Database reset**: If you've reset the database, all previously created tournaments will be gone.

## Complete Example

Here's a complete workflow to ensure you can create a race:

```bash
# 1. Get available groups (or create one)
groups=$(curl -s http://localhost:8080/api/groups \
  -H "Origin: http://127.0.0.1:3000")
group_id=$(echo $groups | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)

# 2. Create a new tournament
tournament_response=$(curl -s -X POST http://localhost:8080/api/tournaments \
  -H "Content-Type: application/json" \
  -H "Origin: http://127.0.0.1:3000" \
  -d '{"name":"New Tournament","lapLimit":10}')
tournament_id=$(echo $tournament_response | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)

# 3. Ensure there's a rider in the group
curl -s -X POST http://localhost:8080/api/riders \
  -H "Content-Type: application/json" \
  -H "Origin: http://127.0.0.1:3000" \
  -d "{\"number\":23,\"firstName\":\"Test\",\"lastName\":\"Rider\",\"groupId\":$group_id,\"nationalId\":\"$(date +%s)\"}"

# 4. Create the race with the correct IDs
curl -X POST http://localhost:8080/api/races \
  -H "Content-Type: application/json" \
  -H "Origin: http://127.0.0.1:3000" \
  -d "{\"tournamentId\":$tournament_id,\"groupId\":$group_id}"
```

## Checking Database State

If you want to verify the state of your database, you can use the API to check:

1. **Check tournaments**: `GET /api/tournaments`
2. **Check groups**: `GET /api/groups`
3. **Check riders**: `GET /api/riders` or `GET /api/riders?groupId=1`

## Need More Help?

If you're still encountering issues:
- Check the server logs for more detailed error messages
- Run the API with debug logging enabled
- Review the database initialization scripts
- Check the API documentation at `/api/docs`
