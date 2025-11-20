-- PostgreSQL initialization script for referee tournament system
-- This script sets up the database schema and initial configuration

-- Create database (if running manually, uncomment the next line)
-- CREATE DATABASE referee_db;

-- Connect to the database
\c referee_db;

-- Create extensions if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

DROP TABLE IF EXISTS race_laps CASCADE;
DROP TABLE IF EXISTS race_participants CASCADE;
DROP TABLE IF EXISTS races CASCADE;
DROP TABLE IF EXISTS laps CASCADE;
DROP TABLE IF EXISTS tournament_players CASCADE;
DROP TABLE IF EXISTS tournaments CASCADE;
DROP TABLE IF EXISTS players CASCADE;
DROP TABLE IF EXISTS groups CASCADE;
DROP TABLE IF EXISTS admins CASCADE;

CREATE TABLE groups (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create admins table
CREATE TABLE admins (
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create players table
CREATE TABLE players (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    number INTEGER NOT NULL,
    national_id VARCHAR(50) NOT NULL UNIQUE,
    mobile_number VARCHAR(20),
    motorcycle VARCHAR(100),
    group_id INTEGER,
    sponsor VARCHAR(255),
    team_name VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL
);

-- Create tournaments table
CREATE TABLE tournaments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'created',
    lap_limit INTEGER NOT NULL DEFAULT 10,
    start_time TIMESTAMP WITH TIME ZONE,
    end_time TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT valid_status CHECK (status IN ('created', 'active', 'finished'))
);

-- Create tournament_players junction table
CREATE TABLE tournament_players (
    id SERIAL PRIMARY KEY,
    tournament_id INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (tournament_id) REFERENCES tournaments(id) ON DELETE CASCADE,
    FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE,
    UNIQUE(tournament_id, player_id)
);

-- Create races table
CREATE TABLE races (
    id SERIAL PRIMARY KEY,
    tournament_id INTEGER NOT NULL,
    group_id INTEGER NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    start_time TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    end_time TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (tournament_id) REFERENCES tournaments(id) ON DELETE CASCADE,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    CONSTRAINT valid_race_status CHECK (status IN ('active', 'finished'))
);

-- Create race_participants table
CREATE TABLE race_participants (
    id SERIAL PRIMARY KEY,
    race_id INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (race_id) REFERENCES races(id) ON DELETE CASCADE,
    FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE,
    UNIQUE(race_id, player_id)
);

-- Create race_laps table
CREATE TABLE race_laps (
    id SERIAL PRIMARY KEY,
    race_id INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    lap_number INTEGER NOT NULL,
    crossing_order INTEGER NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (race_id) REFERENCES races(id) ON DELETE CASCADE,
    FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE
);

-- Create laps table
CREATE TABLE laps (
    id SERIAL PRIMARY KEY,
    tournament_id INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    lap_number INTEGER NOT NULL,
    lap_time BIGINT NOT NULL, -- Duration in nanoseconds
    total_time BIGINT NOT NULL, -- Duration in nanoseconds
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (tournament_id) REFERENCES tournaments(id) ON DELETE CASCADE,
    FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE
);

-- Create indexes for better performance
CREATE INDEX idx_groups_name ON groups(name);
CREATE INDEX idx_players_national_id ON players(national_id);
CREATE INDEX idx_players_number ON players(number);
CREATE INDEX idx_players_group ON players(group_id);
CREATE INDEX idx_tournaments_status ON tournaments(status);
CREATE INDEX idx_tournaments_created_at ON tournaments(created_at);
CREATE INDEX idx_tournament_players_tournament ON tournament_players(tournament_id);
CREATE INDEX idx_tournament_players_player ON tournament_players(player_id);
CREATE INDEX idx_races_tournament ON races(tournament_id);
CREATE INDEX idx_races_group ON races(group_id);
CREATE INDEX idx_race_participants_race ON race_participants(race_id);
CREATE INDEX idx_race_laps_race_player ON race_laps(race_id, player_id);
CREATE INDEX idx_race_laps_crossing_order ON race_laps(race_id, crossing_order);
CREATE INDEX idx_laps_tournament_player ON laps(tournament_id, player_id);
CREATE INDEX idx_laps_timestamp ON laps(timestamp);
CREATE INDEX idx_laps_lap_number ON laps(lap_number);

-- Create a composite index for lap queries
CREATE INDEX idx_laps_tournament_player_lap ON laps(tournament_id, player_id, lap_number);

-- Grant permissions to the application user
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO referee_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO referee_user;
GRANT ALL PRIVILEGES ON SCHEMA public TO referee_user;

-- Insert sample data for testing (optional)
-- Uncomment the following lines if you want test data

/*
-- Sample groups
INSERT INTO groups (name) VALUES
('۲۵۰ جوانان'),
('۴۵۰ متوسط'),
('Open Class')
ON CONFLICT (name) DO NOTHING;

-- Sample tournament
INSERT INTO tournaments (name, lap_limit, status) VALUES
('Sample Championship', 20, 'created');

-- Sample players
INSERT INTO players (name, last_name, number, national_id, mobile_number, group_id, sponsor, team_name, motorcycle) VALUES
('John', 'Doe', 1, '12345678', '555-0101', 1, 'Speed Corp', 'Team Alpha', 'Honda CRF250'),
('Jane', 'Smith', 2, '87654321', '555-0102', 1, 'Racing Inc', 'Team Beta', 'Yamaha YZ250'),
('Mike', 'Johnson', 3, '11223344', '555-0103', 2, 'Fast Motors', 'Team Gamma', 'KTM 450SX'),
('Sarah', 'Wilson', 4, '44332211', '555-0104', 2, 'Quick Racing', 'Team Delta', 'Husqvarna FC450')
ON CONFLICT (national_id) DO NOTHING;

-- Add players to tournament (assuming tournament_id = 1)
INSERT INTO tournament_players (tournament_id, player_id)
SELECT 1, id FROM players WHERE id <= 4
ON CONFLICT (tournament_id, player_id) DO NOTHING;
*/

-- Create a view for easy tournament statistics
CREATE OR REPLACE VIEW tournament_stats_view AS
SELECT
    t.id as tournament_id,
    t.name as tournament_name,
    t.status,
    t.lap_limit,
    COUNT(DISTINCT tp.player_id) as total_players,
    COUNT(l.id) as total_laps,
    COALESCE(MIN(l.lap_time), 0) as fastest_lap_time,
    MAX(l.lap_number) as max_lap_number
FROM tournaments t
LEFT JOIN tournament_players tp ON t.id = tp.tournament_id
LEFT JOIN laps l ON t.id = l.tournament_id
GROUP BY t.id, t.name, t.status, t.lap_limit;

-- Create a function to get player lap count
CREATE OR REPLACE FUNCTION get_player_lap_count(p_tournament_id INTEGER, p_player_id INTEGER)
RETURNS INTEGER AS $$
BEGIN
    RETURN (
        SELECT COUNT(*)
        FROM laps
        WHERE tournament_id = p_tournament_id AND player_id = p_player_id
    );
END;
$$ LANGUAGE plpgsql;

-- Create a function to get player's best lap time
CREATE OR REPLACE FUNCTION get_player_best_lap(p_tournament_id INTEGER, p_player_id INTEGER)
RETURNS BIGINT AS $$
BEGIN
    RETURN (
        SELECT MIN(lap_time)
        FROM laps
        WHERE tournament_id = p_tournament_id AND player_id = p_player_id
    );
END;
$$ LANGUAGE plpgsql;

-- Log successful initialization
INSERT INTO tournaments (name, lap_limit, status) VALUES ('_init_test', 1, 'created');
DELETE FROM tournaments WHERE name = '_init_test';

-- Print completion message
\echo 'Database initialization completed successfully!'
