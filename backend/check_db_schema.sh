#!/bin/bash

# Database schema checker for the Referee backend
# This script connects to the database and outputs the actual table schemas

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🔍 Checking Database Schema${NC}"
echo "=================================="

# Database configuration
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_NAME=${DB_NAME:-referee_db}
DB_USER=${DB_USER:-referee_user}
DB_PASSWORD=${DB_PASSWORD:-referee_password}

# Check if PostgreSQL client is installed
if ! command -v psql &> /dev/null; then
    echo -e "${RED}Error: PostgreSQL client (psql) not found${NC}"
    echo "Please install PostgreSQL client tools"
    exit 1
fi

# Check if PostgreSQL is running
echo -e "${YELLOW}Checking PostgreSQL connection...${NC}"
if ! pg_isready -h $DB_HOST -p $DB_PORT > /dev/null 2>&1; then
    echo -e "${RED}Error: PostgreSQL is not running on $DB_HOST:$DB_PORT${NC}"
    echo -e "Please make sure PostgreSQL is running"
    exit 1
fi

echo -e "${GREEN}PostgreSQL is running${NC}"

# Try to connect to the database
echo -e "${YELLOW}Connecting to database...${NC}"
if ! PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT 1;" > /dev/null 2>&1; then
    echo -e "${RED}Error: Could not connect to database $DB_NAME${NC}"
    echo "Please check your database credentials"
    exit 1
fi

echo -e "${GREEN}Successfully connected to database $DB_NAME${NC}"

# Check which tables exist
echo -e "\n${YELLOW}Tables in database:${NC}"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "\dt"

# Get schema for players table
echo -e "\n${YELLOW}Schema for 'players' table:${NC}"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "\d players"

# Get schema for groups table
echo -e "\n${YELLOW}Schema for 'groups' table:${NC}"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "\d groups"

# Get schema for tournaments table
echo -e "\n${YELLOW}Schema for 'tournaments' table:${NC}"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "\d tournaments"

# Get schema for races table
echo -e "\n${YELLOW}Schema for 'races' table:${NC}"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "\d races"

# Count records in each table
echo -e "\n${YELLOW}Record counts in tables:${NC}"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "
SELECT 'groups' as table_name, COUNT(*) as count FROM groups
UNION ALL
SELECT 'players', COUNT(*) FROM players
UNION ALL
SELECT 'tournaments', COUNT(*) FROM tournaments
UNION ALL
SELECT 'races', COUNT(*) FROM races
UNION ALL
SELECT 'race_participants', COUNT(*) FROM race_participants
UNION ALL
SELECT 'race_laps', COUNT(*) FROM race_laps
ORDER BY table_name;
"

# Check if init.sql matches actual schema
echo -e "\n${YELLOW}Checking if init.sql is consistent with actual schema...${NC}"
if [ -f "../init.sql" ]; then
    echo "Comparing init.sql with actual schema (looking for motorcycle column)"
    if grep -q "motorcycle_type" ../init.sql; then
        echo -e "${RED}WARNING: init.sql contains 'motorcycle_type' but database uses 'motorcycle'${NC}"
        echo "You may need to update init.sql or migration scripts"
    else
        echo -e "${GREEN}init.sql appears consistent with database schema${NC}"
    fi
else
    echo "init.sql not found in parent directory"
fi

# Check our code for potential mismatches
echo -e "\n${YELLOW}Checking code for potential schema mismatches...${NC}"
if grep -r "motorcycle_type" --include="*.go" .. | grep -v "as motorcycle_type"; then
    echo -e "${RED}WARNING: Found references to 'motorcycle_type' in code${NC}"
    echo "These might need to be updated to 'motorcycle'"
else
    echo -e "${GREEN}No problematic references to 'motorcycle_type' found in code${NC}"
fi

echo -e "\n${GREEN}Schema check complete${NC}"
