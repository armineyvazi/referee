# Database Troubleshooting Guide 🛠️

This guide helps resolve common database issues with the Motorcycle Racing Tournament Management API.

## Common Issues & Solutions

### 1. "column group_id does not exist" Error

This error occurs when you have an existing database with the old schema that doesn't include the new `group_id` column.

**Solution A: Use Database Migration (Recommended)**
```bash
# The application will automatically migrate existing databases
go run cmd/main.go
```

**Solution B: Reset Database Schema**
```bash
# WARNING: This will delete all existing data
go run cmd/main.go --reset-db
```

**Solution C: Manual Database Setup**
```bash
# Use the setup script
./setup_db.sh --reset
```

### 2. Database Connection Failed

**Check PostgreSQL Status:**
```bash
# Check if PostgreSQL is running
pg_isready -h localhost -p 5432

# If not running, start PostgreSQL
# On macOS with Homebrew:
brew services start postgresql

# On Ubuntu/Debian:
sudo service postgresql start

# Using Docker:
docker run --name referee-postgres \
  -e POSTGRES_DB=referee_db \
  -e POSTGRES_USER=referee_user \
  -e POSTGRES_PASSWORD=referee_password \
  -p 5432:5432 -d postgres:13
```

**Verify Database Credentials:**
```bash
# Test connection manually
psql -h localhost -p 5432 -U referee_user -d referee_db

# If database doesn't exist, create it:
createdb -h localhost -U referee_user referee_db
```

### 3. Go Version Mismatch Issues

If you see compile errors about Go version mismatches:

```bash
# Check Go version
go version

# Clean module cache
go clean -modcache

# Reinstall dependencies
go mod tidy
```

### 4. Permission Denied Errors

**PostgreSQL User Permissions:**
```sql
-- Connect as postgres superuser
psql -U postgres

-- Grant permissions
GRANT ALL PRIVILEGES ON DATABASE referee_db TO referee_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO referee_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO referee_user;
```

### 5. Table Already Exists Errors

If you get "table already exists" errors:

```bash
# Option 1: Use the reset flag
go run cmd/main.go --reset-db

# Option 2: Drop tables manually
psql -U referee_user -d referee_db -c "
DROP TABLE IF EXISTS race_laps CASCADE;
DROP TABLE IF EXISTS race_participants CASCADE;
DROP TABLE IF EXISTS races CASCADE;
DROP TABLE IF EXISTS laps CASCADE;
DROP TABLE IF EXISTS tournament_players CASCADE;
DROP TABLE IF EXISTS tournaments CASCADE;
DROP TABLE IF EXISTS players CASCADE;
DROP TABLE IF EXISTS groups CASCADE;
"
```

## Environment Configuration

Create a `.env` file in the backend directory:

```bash
# Database Configuration
DATABASE_URL=postgres://referee_user:referee_password@localhost:5432/referee_db?sslmode=disable

# Server Configuration
PORT=8080
GIN_MODE=debug
```

Or set environment variables:
```bash
export DATABASE_URL="postgres://referee_user:referee_password@localhost:5432/referee_db?sslmode=disable"
export PORT=8080
export GIN_MODE=debug
```

## Database Schema Verification

Check if your database has the correct schema:

```sql
-- Connect to database
psql -U referee_user -d referee_db

-- Check if all tables exist
\dt

-- Check groups table structure
\d groups

-- Check players table structure (should have group_id column)
\d players

-- Check if foreign keys are set up correctly
SELECT tc.constraint_name, tc.table_name, kcu.column_name, 
       ccu.table_name AS foreign_table_name,
       ccu.column_name AS foreign_column_name 
FROM information_schema.table_constraints AS tc 
JOIN information_schema.key_column_usage AS kcu
  ON tc.constraint_name = kcu.constraint_name
JOIN information_schema.constraint_column_usage AS ccu
  ON ccu.constraint_name = tc.constraint_name
WHERE constraint_type = 'FOREIGN KEY' 
  AND tc.table_name IN ('players', 'races', 'race_participants', 'race_laps');
```

Expected output should show:
- `groups` table with id, name, created_at columns
- `players` table with group_id column and foreign key to groups
- `races` table with tournament_id and group_id columns
- `race_participants` table linking races to players
- `race_laps` table for lap tracking

## Quick Setup Commands

### Complete Fresh Setup:
```bash
# 1. Start PostgreSQL (if using Docker)
docker run --name referee-postgres \
  -e POSTGRES_DB=referee_db \
  -e POSTGRES_USER=referee_user \
  -e POSTGRES_PASSWORD=referee_password \
  -p 5432:5432 -d postgres:13

# 2. Wait a moment for PostgreSQL to start
sleep 5

# 3. Run setup script with sample data
./setup_db.sh --reset --sample-data

# 4. Start the API server
go run cmd/main.go
```

### Development Reset:
```bash
# Reset database and start fresh
./setup_db.sh --reset --sample-data
go run cmd/main.go
```

### Production Setup:
```bash
# Set production environment variables
export DATABASE_URL="your_production_database_url"
export GIN_MODE=release
export PORT=8080

# Run migrations only (don't reset)
go run cmd/main.go
```

## Testing Database Setup

After setup, verify everything works:

```bash
# Test API endpoints
./test_api.sh

# Or manually test health endpoint
curl http://localhost:8080/api/health

# Check database stats
curl http://localhost:8080/api/groups
curl http://localhost:8080/api/riders
```

## Docker Compose Setup

If you prefer using Docker Compose:

```bash
# Start both database and API
docker-compose up

# Or just the database
docker-compose up postgres
```

## Common SQL Commands

```sql
-- Check database size
SELECT pg_size_pretty(pg_database_size('referee_db'));

-- Count records in each table
SELECT 'groups' as table_name, count(*) from groups
UNION ALL
SELECT 'players', count(*) from players
UNION ALL
SELECT 'tournaments', count(*) from tournaments
UNION ALL
SELECT 'races', count(*) from races;

-- Check for orphaned records
SELECT * FROM players WHERE group_id IS NOT NULL 
  AND group_id NOT IN (SELECT id FROM groups);
```

## Getting Help

If you're still having issues:

1. **Check the logs**: The application provides detailed error messages
2. **Verify environment variables**: Ensure DATABASE_URL is correct
3. **Test database connection**: Use `psql` to connect manually
4. **Check PostgreSQL logs**: Look for connection or permission errors
5. **Try the setup script**: `./setup_db.sh --reset --sample-data`

## Database Migration Details

The application handles these migrations automatically:

1. **Creates groups table** if it doesn't exist
2. **Adds group_id column** to existing players table
3. **Creates foreign key constraint** between players and groups
4. **Removes old "group" column** if it exists
5. **Creates all new tables** (races, race_participants, race_laps)

The migration is safe and won't lose existing player data - it only adds the new group_id column.