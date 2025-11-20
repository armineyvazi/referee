#!/bin/bash

# Motorcycle Racing Tournament Management API Test Script
# This script tests the main endpoints of the API

BASE_URL="http://localhost:8080"
API_URL="$BASE_URL/api"

echo "🏁 Testing Motorcycle Racing Tournament Management API"
echo "Base URL: $BASE_URL"
echo "=============================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to make HTTP requests and show results
test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local description=$4

    echo -e "\n${BLUE}Testing: $description${NC}"
    echo "➜ $method $endpoint"

    if [ -z "$data" ]; then
        response=$(curl -s -w "%{http_code}" -X "$method" "$API_URL$endpoint" \
                   -H "Content-Type: application/json")
    else
        response=$(curl -s -w "%{http_code}" -X "$method" "$API_URL$endpoint" \
                   -H "Content-Type: application/json" \
                   -d "$data")
    fi

    http_code="${response: -3}"
    body="${response%???}"

    if [[ $http_code == 2* ]]; then
        echo -e "${GREEN}✓ Success ($http_code)${NC}"
        echo "$body" | jq '.' 2>/dev/null || echo "$body"
    else
        echo -e "${RED}✗ Failed ($http_code)${NC}"
        echo "$body" | jq '.' 2>/dev/null || echo "$body"
    fi
}

# Test health endpoint
test_endpoint "GET" "/health" "" "Health Check"

# Test API documentation
test_endpoint "GET" "/docs" "" "API Documentation"

# Test Groups CRUD
echo -e "\n${YELLOW}=== Testing Groups Management ===${NC}"

test_endpoint "GET" "/groups" "" "Get all groups (initially empty)"

test_endpoint "POST" "/groups" '{"name": "۲۵۰ جوانان"}' "Create group: ۲۵۰ جوانان"

test_endpoint "POST" "/groups" '{"name": "۴۵۰ متوسط"}' "Create group: ۴۵۰ متوسط"

test_endpoint "POST" "/groups" '{"name": "Open Class"}' "Create group: Open Class"

test_endpoint "GET" "/groups" "" "Get all groups (should have 3 groups)"

# Test Riders CRUD
echo -e "\n${YELLOW}=== Testing Riders Management ===${NC}"

test_endpoint "GET" "/riders" "" "Get all riders (initially empty)"

test_endpoint "POST" "/riders" '{
    "number": 23,
    "firstName": "علی",
    "lastName": "محمدی",
    "groupId": 1,
    "motorcycle": "Honda CRF250",
    "teamName": "تیم سرعت",
    "phoneNumber": "09123456789",
    "nationalId": "0012345678",
    "sponsor": "Honda Racing"
}' "Create rider: علی محمدی (#23)"

test_endpoint "POST" "/riders" '{
    "number": 45,
    "firstName": "سارا",
    "lastName": "احمدی",
    "groupId": 2,
    "motorcycle": "Yamaha YZ450",
    "teamName": "تیم قدرت",
    "phoneNumber": "09987654321",
    "nationalId": "1122334455",
    "sponsor": "Yamaha Team"
}' "Create rider: سارا احمدی (#45)"

test_endpoint "POST" "/riders" '{
    "number": 12,
    "firstName": "مهدی",
    "lastName": "رضایی",
    "groupId": 1,
    "motorcycle": "KTM 250SX",
    "teamName": "تیم آتش",
    "phoneNumber": "09111222333",
    "nationalId": "9988776655",
    "sponsor": "KTM Racing"
}' "Create rider: مهدی رضایی (#12)"

test_endpoint "GET" "/riders" "" "Get all riders"

test_endpoint "GET" "/riders?groupId=1" "" "Get riders in group 1"

# Test batch rider creation
test_endpoint "POST" "/riders/batch" '{
    "riders": [
        {
            "number": 77,
            "firstName": "احمد",
            "lastName": "حسینی",
            "groupId": 2,
            "motorcycle": "Honda CRF450",
            "teamName": "تیم طوفان",
            "phoneNumber": "09555666777",
            "nationalId": "1234567890",
            "sponsor": "Red Bull"
        },
        {
            "number": 88,
            "firstName": "فاطمه",
            "lastName": "کریمی",
            "groupId": 3,
            "motorcycle": "Suzuki RM-Z450",
            "teamName": "تیم برق",
            "phoneNumber": "09444333222",
            "nationalId": "0987654321",
            "sponsor": "Monster Energy"
        }
    ]
}' "Batch create 2 riders"

# Test Tournaments
echo -e "\n${YELLOW}=== Testing Tournament Management ===${NC}"

test_endpoint "GET" "/tournaments" "" "Get all tournaments (initially empty)"

test_endpoint "POST" "/tournaments" '{
    "name": "مسابقات قهرمانی زمستان ۱۴۰۳",
    "lapLimit": 15
}' "Create tournament: مسابقات قهرمانی زمستان ۱۴۰۳"

test_endpoint "GET" "/tournaments" "" "Get all tournaments"

# Test Races
echo -e "\n${YELLOW}=== Testing Race Management ===${NC}"

test_endpoint "POST" "/races" '{
    "tournamentId": 1,
    "groupId": 1
}' "Create race for group 1 in tournament 1"

test_endpoint "GET" "/races/1" "" "Get race details for race ID 1"

test_endpoint "GET" "/tournaments/1/races" "" "Get all races for tournament 1"

# Test race lap recording
echo -e "\n${YELLOW}=== Testing Race Lap Recording ===${NC}"

test_endpoint "POST" "/races/1/record-lap" '{
    "riderId": 1
}' "Record lap for rider 1 in race 1"

test_endpoint "POST" "/races/1/record-lap" '{
    "riderId": 3
}' "Record lap for rider 3 in race 1"

test_endpoint "POST" "/races/1/record-lap" '{
    "riderId": 1
}' "Record second lap for rider 1"

test_endpoint "GET" "/races/1/statistics" "" "Get race statistics"

# Test race lap undo
test_endpoint "POST" "/races/1/undo-lap" '{
    "riderId": 1
}' "Undo last lap for rider 1"

test_endpoint "GET" "/races/1" "" "Get updated race state"

# Test duplicate rider number (should fail)
echo -e "\n${YELLOW}=== Testing Error Cases ===${NC}"

test_endpoint "POST" "/riders" '{
    "number": 23,
    "firstName": "تست",
    "lastName": "تکراری",
    "groupId": 1,
    "nationalId": "1111111111"
}' "Try to create rider with duplicate number (should fail)"

# Test invalid group deletion (should fail)
test_endpoint "DELETE" "/groups/1" "" "Try to delete group with riders (should fail)"

# Test getting non-existent resources
test_endpoint "GET" "/riders/999" "" "Get non-existent rider (should fail)"

test_endpoint "GET" "/races/999" "" "Get non-existent race (should fail)"

echo -e "\n${GREEN}=== Testing Complete ===${NC}"
echo -e "Check the WebSocket endpoint manually at: ${BLUE}ws://localhost:8080/ws${NC}"
echo -e "View API documentation at: ${BLUE}http://localhost:8080/api/docs${NC}"
echo -e "Check health status at: ${BLUE}http://localhost:8080/api/health${NC}"

echo -e "\n${YELLOW}Note:${NC} Make sure the API server is running on port 8080"
echo "Start the server with: go run cmd/main.go"
