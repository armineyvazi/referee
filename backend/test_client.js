/**
 * Motorcycle Racing Tournament Management API Test Client
 * A simple script to test API endpoints with proper error handling
 *
 * Usage:
 * 1. Make sure the API server is running at http://localhost:8080
 * 2. Run this script with Node.js: node test_client.js
 */

const API_URL = 'http://localhost:8080/api';

// Simple fetch wrapper with error handling
async function apiRequest(endpoint, method = 'GET', body = null) {
  const options = {
    method,
    headers: {
      'Content-Type': 'application/json',
      'Accept': 'application/json',
      'Origin': 'http://127.0.0.1:3000'  // Simulate frontend origin
    }
  };

  if (body) {
    options.body = JSON.stringify(body);
  }

  try {
    console.log(`${method} ${API_URL}${endpoint}`);
    if (body) {
      console.log('Request body:', JSON.stringify(body, null, 2));
    }

    const response = await fetch(`${API_URL}${endpoint}`, options);
    const contentType = response.headers.get('content-type');
    const isJson = contentType && contentType.includes('application/json');

    let data = null;
    if (isJson) {
      data = await response.json();
    } else {
      data = await response.text();
    }

    console.log(`Status: ${response.status} ${response.statusText}`);
    console.log('Response:', typeof data === 'string' ? data : JSON.stringify(data, null, 2));

    return { ok: response.ok, status: response.status, data };
  } catch (error) {
    console.error(`Error calling ${endpoint}:`, error.message);
    return { ok: false, error: error.message };
  }
}

// Test API health
async function testHealth() {
  console.log("\n🔍 Testing API Health");
  return await apiRequest('/health');
}

// Create a test group
async function createGroup(name = '۲۵۰ جوانان') {
  console.log(`\n🔍 Creating Group: ${name}`);
  return await apiRequest('/groups', 'POST', { name });
}

// Get all groups
async function getGroups() {
  console.log("\n🔍 Getting All Groups");
  return await apiRequest('/groups');
}

// Create a test tournament
async function createTournament(name = 'Test Tournament', lapLimit = 10) {
  console.log(`\n🔍 Creating Tournament: ${name}`);
  return await apiRequest('/tournaments', 'POST', {
    name,
    lapLimit
  });
}

// Get all tournaments
async function getTournaments() {
  console.log("\n🔍 Getting All Tournaments");
  return await apiRequest('/tournaments');
}

// Create a test rider
async function createRider(groupId = 1) {
  const rider = {
    number: Math.floor(Math.random() * 100) + 1, // Random number 1-100
    firstName: "Test",
    lastName: "Rider",
    groupId,
    motorcycle: "Test Bike",
    teamName: "Test Team",
    phoneNumber: "09123456789",
    nationalId: Date.now().toString().substring(0, 10), // Unique ID using timestamp
    sponsor: "Test Sponsor"
  };

  console.log("\n🔍 Creating Rider");
  return await apiRequest('/riders', 'POST', rider);
}

// Get riders in a group
async function getRidersByGroup(groupId) {
  console.log(`\n🔍 Getting Riders in Group ${groupId}`);
  return await apiRequest(`/riders?groupId=${groupId}`);
}

// Create a race
async function createRace(tournamentId, groupId) {
  console.log(`\n🔍 Creating Race for Tournament ${tournamentId}, Group ${groupId}`);

  return await apiRequest('/races', 'POST', {
    tournamentId,
    groupId
  });
}

// Get race by ID
async function getRace(raceId) {
  console.log(`\n🔍 Getting Race ${raceId}`);
  return await apiRequest(`/races/${raceId}`);
}

// Run all tests
async function runTests() {
  console.log("🏁 Starting API Tests");
  console.log("=====================");

  // Test basic health endpoint
  await testHealth();

  // Get existing groups or create a new one
  const groupsResponse = await getGroups();
  let groupId;

  if (groupsResponse.ok && Array.isArray(groupsResponse.data) && groupsResponse.data.length > 0) {
    groupId = groupsResponse.data[0].id;
    console.log(`Using existing group ID: ${groupId}`);
  } else {
    const newGroupResponse = await createGroup();
    if (newGroupResponse.ok && newGroupResponse.data) {
      groupId = newGroupResponse.data.id;
      console.log(`Created new group with ID: ${groupId}`);
    } else {
      console.error("Failed to get or create a group");
      return;
    }
  }

  // Get existing tournaments or create a new one
  const tournamentsResponse = await getTournaments();
  let tournamentId;

  if (tournamentsResponse.ok && tournamentsResponse.data &&
      Array.isArray(tournamentsResponse.data.tournaments) &&
      tournamentsResponse.data.tournaments.length > 0) {
    tournamentId = tournamentsResponse.data.tournaments[0].id;
    console.log(`Using existing tournament ID: ${tournamentId}`);
  } else {
    const newTournamentResponse = await createTournament();
    if (newTournamentResponse.ok && newTournamentResponse.data) {
      tournamentId = newTournamentResponse.data.tournament.id;
      console.log(`Created new tournament with ID: ${tournamentId}`);
    } else {
      console.error("Failed to get or create a tournament");
      return;
    }
  }

  // Check if there are riders in the group, create one if needed
  const ridersResponse = await getRidersByGroup(groupId);
  if (!ridersResponse.ok || !Array.isArray(ridersResponse.data) || ridersResponse.data.length === 0) {
    console.log("No riders in the group, creating a test rider");
    await createRider(groupId);
  }

  // Create a new race
  console.log("\n📢 CREATING RACE - THIS IS THE MAIN TEST");
  const raceResponse = await createRace(tournamentId, groupId);

  if (raceResponse.ok && raceResponse.data) {
    console.log("\n✅ SUCCESS: Race created successfully!");

    // Get the created race
    const raceId = raceResponse.data.race.id;
    await getRace(raceId);
  } else {
    console.error("\n❌ FAILURE: Could not create race");
    console.log("Here's what you should check:");
    console.log("1. Make sure your API server is running on http://localhost:8080");
    console.log("2. Check that tournament and group exist in the database");
    console.log("3. Verify there are riders in the selected group");
    console.log("4. Look at the server logs for additional error details");
  }

  console.log("\n=====================");
  console.log("🏁 API Tests Complete");
}

// Run the test suite
runTests().catch(error => {
  console.error("Test suite failed:", error);
});
