-- Initialize BSmart Challenge Database
-- This script runs when the PostgreSQL container starts for the first time

-- Create database if it doesn't exist (handled by POSTGRES_DB env var)
-- CREATE DATABASE IF NOT EXISTS bsmart_challenge;

-- Create extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- Set timezone
SET timezone = 'UTC';

-- Create indexes for better performance (will be created by GORM migrations)
-- These are just examples of what could be added

-- Log the initialization
DO $$
BEGIN
    RAISE NOTICE 'BSmart Challenge database initialized successfully';
END $$;