-- MINIMAL DATABASE PATCH SCRIPT - Safe for all PostgreSQL versions
-- Run this with: psql -U referee_user -d referee_db -f patch_db.sql

-- Create groups table
CREATE TABLE IF NOT EXISTS groups (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create minimal initial groups
INSERT INTO groups (name) VALUES
('۲۵۰ جوانان'),
('۴۵۰ متوسط'),
('Open Class')
ON CONFLICT DO NOTHING;

-- Try to add group_id column (may already exist)
DO $$
BEGIN
    BEGIN
        ALTER TABLE players ADD COLUMN group_id INTEGER;
        RAISE NOTICE 'Added group_id column to players table';
    EXCEPTION WHEN duplicate_column THEN
        RAISE NOTICE 'group_id column already exists';
    END;
END $$;

-- Try to add foreign key (may already exist)
DO $$
BEGIN
    BEGIN
        ALTER TABLE players ADD CONSTRAINT fk_players_group
        FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL;
        RAISE NOTICE 'Added foreign key constraint';
    EXCEPTION WHEN duplicate_object THEN
        RAISE NOTICE 'Foreign key already exists';
    END;
END $$;

-- Try to drop old group column if it exists
DO $$
BEGIN
    BEGIN
        ALTER TABLE players DROP COLUMN "group";
        RAISE NOTICE 'Dropped old group column';
    EXCEPTION WHEN undefined_column THEN
        RAISE NOTICE 'Old group column does not exist';
    END;
END $$;

-- Create minimal races tables (if they don't exist)
CREATE TABLE IF NOT EXISTS races (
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

CREATE TABLE IF NOT EXISTS race_participants (
    id SERIAL PRIMARY KEY,
    race_id INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (race_id) REFERENCES races(id) ON DELETE CASCADE,
    FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE,
    UNIQUE(race_id, player_id)
);

CREATE TABLE IF NOT EXISTS race_laps (
    id SERIAL PRIMARY KEY,
    race_id INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    lap_number INTEGER NOT NULL,
    crossing_order INTEGER NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (race_id) REFERENCES races(id) ON DELETE CASCADE,
    FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE
);

-- Add minimal indexes
CREATE INDEX IF NOT EXISTS idx_players_group ON players(group_id);
CREATE INDEX IF NOT EXISTS idx_races_tournament ON races(tournament_id);
CREATE INDEX IF NOT EXISTS idx_races_group ON races(group_id);
CREATE INDEX IF NOT EXISTS idx_race_participants_race ON race_participants(race_id);
CREATE INDEX IF NOT EXISTS idx_race_laps_race_player ON race_laps(race_id, player_id);

-- Output message
DO $$
BEGIN
    RAISE NOTICE '-------------------------------------';
    RAISE NOTICE 'Database patch applied successfully!';
    RAISE NOTICE 'You can now start the API server.';
    RAISE NOTICE '-------------------------------------';
END $$;
