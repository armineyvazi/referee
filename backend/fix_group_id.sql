-- Quick fix script for the "group_id column does not exist" error
-- This script adds the missing group_id column to existing databases

-- Create groups table if it doesn't exist
CREATE TABLE IF NOT EXISTS groups (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Check if group_id column exists and add it if needed
SELECT EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'players' AND column_name = 'group_id'
) INTO TEMPORARY table_var;

DO $$
DECLARE
    col_exists BOOLEAN;
BEGIN
    SELECT EXISTS INTO col_exists FROM TEMPORARY table_var;
    IF NOT col_exists THEN
        EXECUTE 'ALTER TABLE players ADD COLUMN group_id INTEGER';
        RAISE NOTICE 'Added group_id column to players table';
    ELSE
        RAISE NOTICE 'group_id column already exists in players table';
    END IF;
END $$;

DROP TABLE IF EXISTS table_var;

-- Add foreign key constraint if it doesn't exist
SELECT EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE constraint_name = 'fk_players_group'
    AND table_name = 'players'
) INTO TEMPORARY table_fk;

DO $$
DECLARE
    fk_exists BOOLEAN;
BEGIN
    SELECT EXISTS INTO fk_exists FROM TEMPORARY table_fk;
    IF NOT fk_exists THEN
        EXECUTE 'ALTER TABLE players
                ADD CONSTRAINT fk_players_group
                FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL';
        RAISE NOTICE 'Added foreign key constraint fk_players_group';
    ELSE
        RAISE NOTICE 'Foreign key constraint fk_players_group already exists';
    END IF;
END $$;

DROP TABLE IF EXISTS table_fk;

-- Remove old "group" column if it exists
SELECT EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'players' AND column_name = 'group'
) INTO TEMPORARY table_old_col;

DO $$
DECLARE
    old_col_exists BOOLEAN;
BEGIN
    SELECT EXISTS INTO old_col_exists FROM TEMPORARY table_old_col;
    IF old_col_exists THEN
        EXECUTE 'ALTER TABLE players DROP COLUMN "group"';
        RAISE NOTICE 'Removed old group column from players table';
    ELSE
        RAISE NOTICE 'Old group column does not exist in players table';
    END IF;
END $$;

DROP TABLE IF EXISTS table_old_col;

-- Create races table if it doesn't exist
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

-- Create race_participants table if it doesn't exist
CREATE TABLE IF NOT EXISTS race_participants (
    id SERIAL PRIMARY KEY,
    race_id INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (race_id) REFERENCES races(id) ON DELETE CASCADE,
    FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE,
    UNIQUE(race_id, player_id)
);

-- Create race_laps table if it doesn't exist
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

-- Create missing indexes
CREATE INDEX IF NOT EXISTS idx_groups_name ON groups(name);
CREATE INDEX IF NOT EXISTS idx_players_group ON players(group_id);
CREATE INDEX IF NOT EXISTS idx_races_tournament ON races(tournament_id);
CREATE INDEX IF NOT EXISTS idx_races_group ON races(group_id);
CREATE INDEX IF NOT EXISTS idx_race_participants_race ON race_participants(race_id);
CREATE INDEX IF NOT EXISTS idx_race_laps_race_player ON race_laps(race_id, player_id);
CREATE INDEX IF NOT EXISTS idx_race_laps_crossing_order ON race_laps(race_id, crossing_order);

-- Insert default groups if none exist
INSERT INTO groups (name) VALUES
('۲۵۰ جوانان'),
('۴۵۰ متوسط'),
('Open Class')
ON CONFLICT (name) DO NOTHING;

-- Summary of changes
DO $$
DECLARE
    group_count INTEGER;
    player_count INTEGER;
    race_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO group_count FROM groups;
    SELECT COUNT(*) INTO player_count FROM players;
    SELECT COUNT(*) INTO race_count FROM races;

    RAISE NOTICE '';
    RAISE NOTICE '=== Migration Summary ===';
    RAISE NOTICE 'Groups in database: %', group_count;
    RAISE NOTICE 'Players in database: %', player_count;
    RAISE NOTICE 'Races in database: %', race_count;
    RAISE NOTICE '';
    RAISE NOTICE '✅ Database migration completed successfully!';
    RAISE NOTICE 'You can now start the API server with: go run cmd/main.go';
END $$;
