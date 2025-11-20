#!/bin/bash

# Motorcycle Racing Tournament Management API - Test Data Setup
# This script checks for required data and creates it if missing

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

API_URL="http://localhost:8080/api"

echo -e "${BLUE}🏁 Motorcycle Racing Tournament Management API - Test Data Setup${NC}"
echo "=================================================================="

# Function to make API requests
make_request() {
  local method=$1
  local endpoint=$2
  local data=$3

  if [ -z "$data" ]; then
    curl -s -X "$method" "${API_URL}${endpoint}" \
         -H "Content-Type: application/json" \
         -H "Origin: http://127.0.0.1:3000"
  else
    curl -s -X "$method" "${API_URL}${endpoint}" \
         -H "Content-Type: application/json" \
         -H "Origin: http://127.0.0.1:3000" \
         -d "$data"
  fi
}

# Check API health
echo -e "\n${YELLOW}Checking API health...${NC}"
health_response=$(make_request "GET" "/health")

if [[ $health_response == *"healthy"* ]]; then
  echo -e "${GREEN}✓ API is healthy${NC}"
else
  echo -e "${RED}✗ API is not responding correctly${NC}"
  echo "Response: $health_response"
  echo -e "${YELLOW}Make sure the API server is running at http://localhost:8080${NC}"
  exit 1
fi

# Check for existing groups
echo -e "\n${YELLOW}Checking for existing groups...${NC}"
groups_response=$(make_request "GET" "/groups")

if [[ $groups_response == "[]" || $groups_response == *"\"error\""* ]]; then
  echo -e "${YELLOW}No groups found, creating sample groups...${NC}"

  # Create default groups
  group1=$(make_request "POST" "/groups" '{"name": "۲۵۰ جوانان"}')
  group2=$(make_request "POST" "/groups" '{"name": "۴۵۰ متوسط"}')
  group3=$(make_request "POST" "/groups" '{"name": "Open Class"}')

  echo -e "${GREEN}✓ Created 3 sample groups${NC}"

  # Get latest groups for ID
  groups_response=$(make_request "GET" "/groups")
  group_id=$(echo $groups_response | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
else
  echo -e "${GREEN}✓ Groups exist in the database${NC}"
  group_id=$(echo $groups_response | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
  echo -e "${BLUE}Using group ID: $group_id${NC}"
fi

# Check for existing tournaments
echo -e "\n${YELLOW}Checking for existing tournaments...${NC}"
tournaments_response=$(make_request "GET" "/tournaments")

if [[ $tournaments_response == *"\"tournaments\":[]"* || $tournaments_response == *"\"error\""* ]]; then
  echo -e "${YELLOW}No tournaments found, creating a sample tournament...${NC}"

  # Create a tournament
  tournament_response=$(make_request "POST" "/tournaments" '{"name":"مسابقات قهرمانی زمستان ۱۴۰۳","lapLimit":10}')

  if [[ $tournament_response == *"\"id\""* ]]; then
    echo -e "${GREEN}✓ Created sample tournament${NC}"
    tournament_id=$(echo $tournament_response | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
  else
    echo -e "${RED}✗ Failed to create tournament${NC}"
    echo "Response: $tournament_response"
    exit 1
  fi
else
  echo -e "${GREEN}✓ Tournaments exist in the database${NC}"
  tournament_id=$(echo $tournaments_response | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
  echo -e "${BLUE}Using tournament ID: $tournament_id${NC}"
fi

# Check for riders in the selected group
echo -e "\n${YELLOW}Checking for riders in group $group_id...${NC}"
riders_response=$(make_request "GET" "/riders?groupId=$group_id")

if [[ $riders_response == "[]" || $riders_response == *"\"error\""* ]]; then
  echo -e "${YELLOW}No riders found in group $group_id, creating a sample rider...${NC}"

  # Generate unique ID
  unique_id=$(date +%s | tail -c 10)

  # Create a rider
  rider_data="{\"number\":23,\"firstName\":\"علی\",\"lastName\":\"محمدی\",\"groupId\":$group_id,\"motorcycle\":\"Honda CRF250\",\"teamName\":\"تیم سرعت\",\"phoneNumber\":\"09123456789\",\"nationalId\":\"$unique_id\",\"sponsor\":\"Honda Racing\"}"

  rider_response=$(make_request "POST" "/riders" "$rider_data")

  if [[ $rider_response == *"\"id\""* ]]; then
    echo -e "${GREEN}✓ Created sample rider${NC}"
    rider_id=$(echo $rider_response | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
  else
    echo -e "${RED}✗ Failed to create rider${NC}"
    echo "Response: $rider_response"
    exit 1
  fi
else
  echo -e "${GREEN}✓ Riders exist in group $group_id${NC}"
  rider_id=$(echo $riders_response | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
  echo -e "${BLUE}Using rider ID: $rider_id${NC}"
fi

# Test creating a race
echo -e "\n${YELLOW}Testing race creation with Tournament ID: $tournament_id, Group ID: $group_id...${NC}"
race_data="{\"tournamentId\":$tournament_id,\"groupId\":$group_id}"

echo -e "${BLUE}Request payload:${NC} $race_data"
race_response=$(make_request "POST" "/races" "$race_data")

if [[ $race_response == *"\"race\""* ]]; then
  echo -e "${GREEN}✓ Race created successfully!${NC}"
  race_id=$(echo $race_response | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
  echo -e "${BLUE}Race ID: $race_id${NC}"

  # Get race details
  echo -e "\n${YELLOW}Fetching race details...${NC}"
  race_details=$(make_request "GET" "/races/$race_id")
  echo -e "${GREEN}✓ Race details retrieved${NC}"

  # Print the curl command for manual testing
  echo -e "\n${YELLOW}Use this curl command for manual testing:${NC}"
  echo "curl -X POST $API_URL/races \\"
  echo "  -H \"Content-Type: application/json\" \\"
  echo "  -H \"Origin: http://127.0.0.1:3000\" \\"
  echo "  -d '{\"tournamentId\":$tournament_id,\"groupId\":$group_id}'"
else
  echo -e "${RED}✗ Failed to create race${NC}"
  echo "Response: $race_response"

  if [[ $race_response == *"Tournament not found"* ]]; then
    echo -e "${YELLOW}The tournament with ID $tournament_id does not exist.${NC}"
    echo -e "This might be because:\n- The database was reset\n- The tournament was deleted\n- The tournament ID is incorrect"

    echo -e "\n${YELLOW}Creating a new tournament...${NC}"
    new_tournament_response=$(make_request "POST" "/tournaments" '{"name":"New Test Tournament","lapLimit":10}')

    if [[ $new_tournament_response == *"\"id\""* ]]; then
      new_tournament_id=$(echo $new_tournament_response | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
      echo -e "${GREEN}✓ Created new tournament with ID: $new_tournament_id${NC}"

      echo -e "\n${YELLOW}Trying race creation with new tournament ID...${NC}"
      new_race_data="{\"tournamentId\":$new_tournament_id,\"groupId\":$group_id}"
      new_race_response=$(make_request "POST" "/races" "$new_race_data")

      if [[ $new_race_response == *"\"race\""* ]]; then
        echo -e "${GREEN}✓ Race created successfully with new tournament!${NC}"

        echo -e "\n${YELLOW}Use this curl command for manual testing:${NC}"
        echo "curl -X POST $API_URL/races \\"
        echo "  -H \"Content-Type: application/json\" \\"
        echo "  -H \"Origin: http://127.0.0.1:3000\" \\"
        echo "  -d '{\"tournamentId\":$new_tournament_id,\"groupId\":$group_id}'"
      else
        echo -e "${RED}✗ Still failed to create race${NC}"
        echo "Response: $new_race_response"
      fi
    else
      echo -e "${RED}✗ Failed to create new tournament${NC}"
      echo "Response: $new_tournament_response"
    fi
  fi
fi

echo -e "\n${BLUE}🏁 Test data setup complete${NC}"
