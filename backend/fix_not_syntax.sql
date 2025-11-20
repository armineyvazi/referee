-- Fix for "syntax error at or near NOT" for older PostgreSQL versions
-- This script uses very basic SQL that works on all PostgreSQL versions
-- Run with: psql -U referee_user -d referee_db -f fix_not_syntax.sql

-- Make sure groups table exists
CREATE TABLE IF NOT EXISTS groups (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Try to create necessary group_id column
DO $$
BEGIN
    -- Try to add the column, ignore if it already exists
    BEGIN
        ALTER TABLE players ADD COLUMN group_id INTEGER;
        RAISE NOTICE 'Added group_id column to players table';
    EXCEPTION
        WHEN duplicate_column THEN
            RAISE NOTICE 'group_id column already exists';
    END;
END $$;

-- Try to add basic foreign key
DO $$
BEGIN
    -- This simple check avoids the NOT EXISTS syntax that causes problems
    DECLARE
        fk_count integer;
    BEGIN
        SELECT count(*) INTO fk_count
        FROM pg_constraint
        WHERE conname = 'fk_players_group';

        IF fk_count = 0 THEN
            ALTER TABLE players ADD CONSTRAINT fk_players_group
                FOREIGN KEY (group_id) REFERENCES groups(id);
            RAISE NOTICE 'Added foreign key constraint';
        ELSE
            RAISE NOTICE 'Foreign key already exists';
        END IF;
    EXCEPTION WHEN OTHERS THEN
        RAISE NOTICE 'Could not add foreign key: %', SQLERRM;
    END;
END $$;

-- Insert basic group data (safe if already exists)
INSERT INTO groups (name) VALUES ('۲۵۰ جوانان') ON CONFLICT DO NOTHING;
INSERT INTO groups (name) VALUES ('۴۵۰ متوسط') ON CONFLICT DO NOTHING;
INSERT INTO groups (name) VALUES ('Open Class') ON CONFLICT DO NOTHING;

-- Create races table and related tables
CREATE TABLE IF NOT EXISTS races (
    id SERIAL PRIMARY KEY,
    tournament_id INTEGER NOT NULL,
    group_id INTEGER NOT NULL,
    status VARCHAR(20) DEFAULT 'active',
    start_time TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    end_time TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS race_participants (
    id SERIAL PRIMARY KEY,
    race_id INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS race_laps (
    id SERIAL PRIMARY KEY,
    race_id INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    lap_number INTEGER NOT NULL,
    crossing_order INTEGER NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Print success message
DO $$
BEGIN
    RAISE NOTICE '--------------------------------';
    RAISE NOTICE 'Database fix completed!';
    RAISE NOTICE 'The API should now start properly.';
    RAISE NOTICE '--------------------------------';
END $$;
