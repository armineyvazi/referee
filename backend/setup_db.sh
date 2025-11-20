#!/bin/bash

# Database Setup Script for Motorcycle Racing Tournament Management System
# This script helps set up the database for development

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🏁 Motorcycle Racing Tournament Management - Database Setup${NC}"
echo "=============================================================="

# Database configuration
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_NAME=${DB_NAME:-referee_db}
DB_USER=${DB_USER:-referee_user}
DB_PASSWORD=${DB_PASSWORD:-referee_password}

# Check if PostgreSQL is running
echo -e "\n${YELLOW}Checking PostgreSQL connection...${NC}"
if ! pg_isready -h $DB_HOST -p $DB_PORT > /dev/null 2>&1; then
    echo -e "${RED}❌ PostgreSQL is not running on $DB_HOST:$DB_PORT${NC}"
    echo -e "${YELLOW}💡 To start PostgreSQL with Docker:${NC}"
    echo "docker run --name referee-postgres -e POSTGRES_DB=$DB_NAME -e POSTGRES_USER=$DB_USER -e POSTGRES_PASSWORD=$DB_PASSWORD -p $DB_PORT:5432 -d postgres:13"
    echo ""
    echo -e "${YELLOW}💡 Or install PostgreSQL locally and start the service${NC}"
    exit 1
fi

echo -e "${GREEN}✅ PostgreSQL is running${NC}"

# Check command line arguments
RESET_DB=false
SAMPLE_DATA=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --reset)
            RESET_DB=true
            shift
            ;;
        --sample-data)
            SAMPLE_DATA=true
            shift
            ;;
        --help)
            echo "Usage: $0 [options]"
            echo "Options:"
            echo "  --reset       Drop and recreate all tables"
            echo "  --sample-data Insert sample test data"
            echo "  --help        Show this help message"
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# Create database if it doesn't exist
echo -e "\n${YELLOW}Creating database if not exists...${NC}"
createdb -h $DB_HOST -p $DB_PORT -U $DB_USER $DB_NAME 2>/dev/null || true

# Test database connection
echo -e "${YELLOW}Testing database connection...${NC}"
if ! PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT 1;" > /dev/null 2>&1; then
    echo -e "${RED}❌ Failed to connect to database${NC}"
    echo "Please check your database credentials:"
    echo "  Host: $DB_HOST"
    echo "  Port: $DB_PORT"
    echo "  Database: $DB_NAME"
    echo "  User: $DB_USER"
    exit 1
fi

echo -e "${GREEN}✅ Database connection successful${NC}"

# Run schema setup
if [ "$RESET_DB" = true ]; then
    echo -e "\n${YELLOW}🔥 Resetting database schema (dropping all tables)...${NC}"
    PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME << EOF
-- Drop all tables
DROP TABLE IF EXISTS race_laps CASCADE;
DROP TABLE IF EXISTS race_participants CASCADE;
DROP TABLE IF EXISTS races CASCADE;
DROP TABLE IF EXISTS laps CASCADE;
DROP TABLE IF EXISTS tournament_players CASCADE;
DROP TABLE IF EXISTS tournaments CASCADE;
DROP TABLE IF EXISTS players CASCADE;
DROP TABLE IF EXISTS groups CASCADE;
EOF
    echo -e "${GREEN}✅ Schema reset completed${NC}"
fi

echo -e "\n${YELLOW}📋 Creating database schema...${NC}"
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f init.sql

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✅ Database schema created successfully${NC}"
else
    echo -e "${RED}❌ Failed to create database schema${NC}"
    exit 1
fi

# Insert sample data if requested
if [ "$SAMPLE_DATA" = true ]; then
    echo -e "\n${YELLOW}📊 Inserting sample data...${NC}"

    PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME << EOF
-- Sample groups
INSERT INTO groups (name) VALUES
('۲۵۰ جوانان'),
('۴۵۰ متوسط'),
('Open Class')
ON CONFLICT (name) DO NOTHING;

-- Sample tournament
INSERT INTO tournaments (name, lap_limit, status) VALUES
('مسابقات قهرمانی زمستان ۱۴۰۳', 15, 'created')
ON CONFLICT DO NOTHING;

-- Sample riders
INSERT INTO players (name, last_name, number, national_id, mobile_number, group_id, sponsor, team_name, motorcycle_type) VALUES
('علی', 'محمدی', 23, '1234567890', '09123456789', 1, 'Honda Racing', 'تیم سرعت', 'Honda CRF250'),
('سارا', 'احمدی', 45, '0987654321', '09987654321', 2, 'Yamaha Team', 'تیم قدرت', 'Yamaha YZ450'),
('مهدی', 'رضایی', 12, '1122334455', '09111222333', 1, 'KTM Racing', 'تیم آتش', 'KTM 250SX'),
('احمد', 'حسینی', 77, '9988776655', '09555666777', 2, 'Red Bull', 'تیم طوفان', 'Honda CRF450'),
('فاطمه', 'کریمی', 88, '5566778899', '09444333222', 3, 'Monster Energy', 'تیم برق', 'Suzuki RM-Z450')
ON CONFLICT (national_id) DO NOTHING;

-- Add riders to tournament
INSERT INTO tournament_players (tournament_id, player_id)
SELECT 1, id FROM players
ON CONFLICT (tournament_id, player_id) DO NOTHING;
EOF

    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ Sample data inserted successfully${NC}"
    else
        echo -e "${RED}❌ Failed to insert sample data${NC}"
    fi
fi

# Verify setup
echo -e "\n${YELLOW}🔍 Verifying database setup...${NC}"
GROUP_COUNT=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM groups;" 2>/dev/null || echo "0")
RIDER_COUNT=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM players;" 2>/dev/null || echo "0")
TOURNAMENT_COUNT=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM tournaments;" 2>/dev/null || echo "0")

echo -e "${BLUE}📊 Database Statistics:${NC}"
echo "  Groups: $(echo $GROUP_COUNT | tr -d ' ')"
echo "  Riders: $(echo $RIDER_COUNT | tr -d ' ')"
echo "  Tournaments: $(echo $TOURNAMENT_COUNT | tr -d ' ')"

# Create .env file if it doesn't exist
if [ ! -f ".env" ]; then
    echo -e "\n${YELLOW}📝 Creating .env file...${NC}"
    cat > .env << EOF
# Database Configuration
DATABASE_URL=postgres://$DB_USER:$DB_PASSWORD@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=disable

# Server Configuration
PORT=8080
GIN_MODE=debug

# Development Settings
LOG_LEVEL=debug
EOF
    echo -e "${GREEN}✅ .env file created${NC}"
fi

echo -e "\n${GREEN}🎉 Database setup completed successfully!${NC}"
echo -e "${BLUE}🚀 You can now start the API server with:${NC}"
echo "  go run cmd/main.go"
echo ""
echo -e "${BLUE}🧪 Or run the test suite with:${NC}"
echo "  ./test_api.sh"
echo ""
echo -e "${BLUE}📚 View API documentation at:${NC}"
echo "  http://localhost:8080/api/docs"
echo ""
echo -e "${BLUE}❤️ Happy racing! 🏁${NC}"
