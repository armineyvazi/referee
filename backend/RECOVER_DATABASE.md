# Database Recovery Guide 🛠️

This document provides instructions for recovering from common database issues in the Motorcycle Racing Tournament Management API.

## Quick Solution for `syntax error at or near "NOT"`

If you see: `Failed to initialize database:failed to initialize schema: failed to migrate schema: failed to migrate players table: pq: syntax error at or near "NOT"`

Run:

```bash
# Connect to PostgreSQL and apply the fix
psql -U referee_user -d referee_db -f fix_not_syntax.sql

# Then start the server
go run cmd/main.go
```

## Recovery Options (Easiest to Most Complex)

### 1. Run Emergency Fix (Recommended)

```bash
# Run the emergency fix script
psql -U referee_user -d referee_db -f emergency_fix.sql

# Then start the server
go run cmd/main.go
```

### 2. Use the Start Script

The start script tries multiple fix methods automatically:

```bash
./start.sh
```

### 3. Apply Minimal Patch

```bash
psql -U referee_user -d referee_db -f patch_db.sql
go run cmd/main.go
```

### 4. Reset the Database (⚠️ Deletes all data)

```bash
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

# Reinitialize
psql -U referee_user -d referee_db -f init.sql
go run cmd/main.go
```

## PostgreSQL Version Issues

The original error is likely caused by syntax incompatibility with older PostgreSQL versions. The fix scripts use syntax compatible with:

- PostgreSQL 9.6+
- PostgreSQL 10+
- PostgreSQL 11+
- PostgreSQL 12+
- PostgreSQL 13+
- PostgreSQL 14+

## Step-by-Step Diagnosis

1. **Check PostgreSQL Version**
   ```bash
   psql -U referee_user -d referee_db -c "SELECT version();"
   ```

2. **Check Database Tables**
   ```bash
   psql -U referee_user -d referee_db -c "\dt"
   ```

3. **Check Players Table Structure**
   ```bash
   psql -U referee_user -d referee_db -c "\d players"
   ```

4. **Verify PostgreSQL Connection**
   ```bash
   psql -U referee_user -d referee_db -c "SELECT 1;"
   ```

## Explanation of Recovery Files

- **emergency_fix.sql** - Basic fix with minimal SQL for maximum compatibility
- **fix_not_syntax.sql** - Specific fix for "syntax error at or near NOT"
- **patch_db.sql** - More comprehensive patch that's still compatible
- **fix_group_id.sql** - Complete migration with all features (may not work on older PostgreSQL)

## Contact Support

If you continue to have issues, please provide:
1. PostgreSQL version (`SELECT version();`)
2. Full error message
3. Tables in your database (`\dt`)
4. Players table structure (`\d players`)

## Database Schema Reference

**Core Tables**:
- `groups` - Racing categories
- `players` - Rider information
- `tournaments` - Tournament configuration
- `races` - Races within tournaments
- `race_participants` - Riders in races
- `race_laps` - Lap crossing records

**Required Columns**:
- `players.group_id` - Links riders to groups
- `races.group_id` - Specifies which group a race belongs to

**Foreign Keys**:
- `players.group_id` → `groups.id`
- `races.group_id` → `groups.id`
- `races.tournament_id` → `tournaments.id`
