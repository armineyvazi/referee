-- Database Repair Script for the Referee Application
-- This script fixes the column name discrepancy in the players table
-- Run with: psql -U referee_user -d referee_db -f repair_db.sql

DO $$
DECLARE
    column_exists BOOLEAN;
BEGIN
    RAISE NOTICE '🔧 Starting database repair script...';

    -- Check if motorcycle_type column exists
    SELECT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'players' AND column_name = 'motorcycle_type'
    ) INTO column_exists;

    IF column_exists THEN
        RAISE NOTICE 'Found column motorcycle_type in players table, renaming to motorcycle...';

        -- Check if motorcycle column already exists
        SELECT EXISTS (
            SELECT 1 FROM information_schema.columns
            WHERE table_name = 'players' AND column_name = 'motorcycle'
        ) INTO column_exists;

        IF column_exists THEN
            -- Both columns exist - need to migrate data
            RAISE NOTICE 'Both motorcycle_type and motorcycle columns exist! Merging data...';

            -- Update motorcycle column with values from motorcycle_type where motorcycle is null
            UPDATE players
            SET motorcycle = motorcycle_type
            WHERE motorcycle IS NULL AND motorcycle_type IS NOT NULL;

            -- Drop motorcycle_type column
            ALTER TABLE players DROP COLUMN motorcycle_type;
            RAISE NOTICE 'Data merged and motorcycle_type column dropped.';
        ELSE
            -- Rename column
            ALTER TABLE players RENAME COLUMN motorcycle_type TO motorcycle;
            RAISE NOTICE 'Column renamed from motorcycle_type to motorcycle.';
        END IF;
    ELSE
        -- Check if motorcycle column exists
        SELECT EXISTS (
            SELECT 1 FROM information_schema.columns
            WHERE table_name = 'players' AND column_name = 'motorcycle'
        ) INTO column_exists;

        IF column_exists THEN
            RAISE NOTICE 'Column motorcycle already exists in players table. No changes needed.';
        ELSE
            -- Neither column exists, create motorcycle column
            RAISE NOTICE 'Neither column exists, adding motorcycle column...';
            ALTER TABLE players ADD COLUMN motorcycle VARCHAR(100);
        END IF;
    END IF;

    -- Update init.sql in the database with the correct column name
    RAISE NOTICE 'Database repair completed successfully!';
    RAISE NOTICE 'Make sure to also update your code to use ''motorcycle'' instead of ''motorcycle_type''.';
END $$;

-- Create an index on the motorcycle column
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_indexes
        WHERE tablename = 'players' AND indexname = 'idx_players_motorcycle'
    ) THEN
        CREATE INDEX idx_players_motorcycle ON players(motorcycle);
        RAISE NOTICE 'Created index on players.motorcycle column.';
    END IF;
END $$;

-- Create missing groups table if needed
CREATE TABLE IF NOT EXISTS groups (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Add missing foreign key if needed
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_players_group'
        AND table_name = 'players'
    ) THEN
        ALTER TABLE players
        ADD CONSTRAINT fk_players_group
        FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL;
        RAISE NOTICE 'Added foreign key constraint between players and groups.';
    END IF;
END $$;

-- Insert default groups if none exist
INSERT INTO groups (name)
SELECT 'Default Group'
WHERE NOT EXISTS (SELECT 1 FROM groups LIMIT 1);

-- Add groups to players without a group
UPDATE players
SET group_id = (SELECT id FROM groups ORDER BY id LIMIT 1)
WHERE group_id IS NULL;

-- Final check
SELECT
    (SELECT COUNT(*) FROM players) AS player_count,
    (SELECT COUNT(*) FROM groups) AS group_count,
    (SELECT COUNT(*) FROM tournaments) AS tournament_count,
    (SELECT COUNT(*) FROM races) AS race_count;
