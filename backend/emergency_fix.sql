-- EMERGENCY FIX SCRIPT FOR DATABASE ISSUES
-- Run this with: psql -h localhost -U referee_user -d referee_db -f emergency_fix.sql

-- Create groups table (safe if already exists)
CREATE TABLE IF NOT EXISTS groups (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create minimal indexes (safe if already exists)
CREATE INDEX IF NOT EXISTS idx_groups_name ON groups(name);

-- Add group_id to players (in try/catch block)
DO $$
BEGIN
    BEGIN
        ALTER TABLE players ADD COLUMN group_id INTEGER;
        RAISE NOTICE 'Added group_id column';
    EXCEPTION WHEN duplicate_column THEN
        RAISE NOTICE 'group_id column already exists';
    END;
END $$;

-- Add foreign key (in try/catch block)
DO $$
BEGIN
    BEGIN
        ALTER TABLE players ADD CONSTRAINT fk_players_group
        FOREIGN KEY (group_id) REFERENCES groups(id);
        RAISE NOTICE 'Added foreign key constraint';
    EXCEPTION WHEN duplicate_object THEN
        RAISE NOTICE 'Foreign key already exists';
    END;
END $$;

-- Insert default groups (ignore conflicts)
INSERT INTO groups (name) VALUES ('۲۵۰ جوانان') ON CONFLICT DO NOTHING;
INSERT INTO groups (name) VALUES ('۴۵۰ متوسط') ON CONFLICT DO NOTHING;
INSERT INTO groups (name) VALUES ('Open Class') ON CONFLICT DO NOTHING;

-- Create races table (safe if already exists)
CREATE TABLE IF NOT EXISTS races (
    id SERIAL PRIMARY KEY,
    tournament_id INTEGER NOT NULL,
    group_id INTEGER NOT NULL,
    status VARCHAR(20) DEFAULT 'active',
    start_time TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    end_time TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Add foreign keys to races (will error if races already has these)
DO $$
BEGIN
    BEGIN
        ALTER TABLE races ADD CONSTRAINT fk_races_tournament
        FOREIGN KEY (tournament_id) REFERENCES tournaments(id);
        RAISE NOTICE 'Added tournament foreign key to races';
    EXCEPTION WHEN duplicate_object THEN
        RAISE NOTICE 'Tournament foreign key already exists';
    END;
END $$;

DO $$
BEGIN
    BEGIN
        ALTER TABLE races ADD CONSTRAINT fk_races_group
        FOREIGN KEY (group_id) REFERENCES groups(id);
        RAISE NOTICE 'Added group foreign key to races';
    EXCEPTION WHEN duplicate_object THEN
        RAISE NOTICE 'Group foreign key already exists';
    END;
END $$;

-- Success message
DO $$
BEGIN
    RAISE NOTICE '--------------------------------------';
    RAISE NOTICE 'Emergency fix applied successfully!';
    RAISE NOTICE 'The API should now be able to start.';
    RAISE NOTICE '--------------------------------------';
END $$;
