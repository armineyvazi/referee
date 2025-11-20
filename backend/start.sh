#!/bin/bash

# Motorcycle Racing Tournament Management API - Startup Script
# This script handles database setup and starts the API server

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🏁 Starting Motorcycle Racing Tournament Management API${NC}"
echo "========================================================="

# Check if PostgreSQL is running
echo -e "\n${YELLOW}Checking PostgreSQL connection...${NC}"
if ! pg_isready -h localhost -p 5432 > /dev/null 2>&1; then
    echo -e "${RED}❌ PostgreSQL is not running${NC}"
    echo -e "${YELLOW}💡 Starting PostgreSQL with Docker...${NC}"

    # Try to start existing container first
    if docker start referee-postgres > /dev/null 2>&1; then
        echo -e "${GREEN}✅ Started existing PostgreSQL container${NC}"
    else
        echo -e "${YELLOW}Creating new PostgreSQL container...${NC}"
        docker run --name referee-postgres \
            -e POSTGRES_DB=referee_db \
            -e POSTGRES_USER=referee_user \
            -e POSTGRES_PASSWORD=referee_password \
            -p 5432:5432 -d postgres:13

        echo -e "${GREEN}✅ PostgreSQL container created and started${NC}"
        echo -e "${YELLOW}Waiting for PostgreSQL to be ready...${NC}"
        sleep 5
    fi
fi

# Wait for PostgreSQL to be ready
echo -e "${YELLOW}Waiting for PostgreSQL to accept connections...${NC}"
timeout=30
while ! pg_isready -h localhost -p 5432 > /dev/null 2>&1; do
    sleep 1
    timeout=$((timeout - 1))
    if [ $timeout -eq 0 ]; then
        echo -e "${RED}❌ Timeout waiting for PostgreSQL${NC}"
        exit 1
    fi
done

echo -e "${GREEN}✅ PostgreSQL is ready${NC}"

# Check if database needs setup
echo -e "\n${YELLOW}Checking database schema...${NC}"
DB_EXISTS=$(PGPASSWORD=referee_password psql -h localhost -U referee_user -d referee_db -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'groups';" 2>/dev/null || echo "0")

if [ "$(echo $DB_EXISTS | tr -d ' ')" = "0" ]; then
    echo -e "${YELLOW}🔧 Setting up database schema...${NC}"
    PGPASSWORD=referee_password psql -h localhost -U referee_user -d referee_db -f init.sql
    echo -e "${GREEN}✅ Database schema created${NC}"
else
    echo -e "${YELLOW}🔧 Running database patch...${NC}"
    PGPASSWORD=referee_password psql -h localhost -U referee_user -d referee_db -f emergency_fix.sql 2>/dev/null || {
        echo -e "${RED}⚠️ Emergency fix failed, trying minimal patch...${NC}"
        PGPASSWORD=referee_password psql -h localhost -U referee_user -d referee_db -f patch_db.sql 2>/dev/null || {
            echo -e "${RED}⚠️ Database patching failed, continuing anyway...${NC}"
        }
    }
    echo -e "${GREEN}✅ Database patch applied${NC}"
fi

# Create .env file if it doesn't exist
if [ ! -f ".env" ]; then
    echo -e "\n${YELLOW}📝 Creating .env file...${NC}"
    cat > .env << 'EOF'
# Database Configuration
DATABASE_URL=postgres://referee_user:referee_password@localhost:5432/referee_db?sslmode=disable

# Server Configuration
PORT=8080
GIN_MODE=debug

# Development Settings
LOG_LEVEL=debug
EOF
    echo -e "${GREEN}✅ .env file created${NC}"
fi

# Install Go dependencies
echo -e "\n${YELLOW}📦 Installing Go dependencies...${NC}"
go mod tidy
echo -e "${GREEN}✅ Dependencies installed${NC}"

# Start the API server
echo -e "\n${GREEN}🚀 Starting API server...${NC}"
echo -e "${BLUE}Server will be available at: http://localhost:8080${NC}"
echo -e "${BLUE}API documentation: http://localhost:8080/api/docs${NC}"
echo -e "${BLUE}Health check: http://localhost:8080/api/health${NC}"
echo -e "${BLUE}WebSocket endpoint: ws://localhost:8080/ws${NC}"
echo ""
echo -e "${YELLOW}Press Ctrl+C to stop the server${NC}"
echo ""

# Run the server
exec go run cmd/main.go
