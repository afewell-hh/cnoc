-- Migration 003: Git Repositories Table
-- FORGE Implementation: Creates git_repositories table for GitOps repository management
-- Corrected to match domain model authentication types

-- ================================================================================
-- Git Repositories Table - Centralized Git Repository Authentication
-- ================================================================================

CREATE TABLE git_repositories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    url TEXT NOT NULL,
    description TEXT,
    
    -- Authentication configuration (corrected to match domain model)
    authentication_type VARCHAR(50) NOT NULL DEFAULT 'personal_access_auth',
    encrypted_credentials TEXT,
    credentials_key_version INTEGER DEFAULT 1,
    
    -- Connection status tracking
    connection_status VARCHAR(20) NOT NULL DEFAULT 'unknown',
    last_validated TIMESTAMP,
    validation_error TEXT,
    
    -- Repository metadata
    default_branch VARCHAR(100) DEFAULT 'main',
    last_commit_hash VARCHAR(64),
    last_fetched TIMESTAMP,
    
    -- Audit fields
    created TIMESTAMP DEFAULT NOW(),
    last_modified TIMESTAMP DEFAULT NOW(),
    created_by VARCHAR(100),
    modified_by VARCHAR(100),
    
    -- Constraints (corrected to match domain model)
    CONSTRAINT git_repositories_auth_type_check 
        CHECK (authentication_type IN ('personal_access_auth', 'ssh_auth', 'delegated_auth', 'basic_auth')),
    CONSTRAINT git_repositories_connection_status_check
        CHECK (connection_status IN ('unknown', 'connected', 'failed', 'pending', 'expired')),
    CONSTRAINT git_repositories_name_length_check
        CHECK (char_length(name) > 0 AND char_length(name) <= 100),
    CONSTRAINT git_repositories_url_length_check
        CHECK (char_length(url) > 0)
);

-- Indexes for performance optimization
CREATE INDEX idx_git_repositories_connection_status ON git_repositories(connection_status);
CREATE INDEX idx_git_repositories_last_validated ON git_repositories(last_validated);
CREATE INDEX idx_git_repositories_created ON git_repositories(created);
CREATE INDEX idx_git_repositories_auth_type ON git_repositories(authentication_type);
CREATE INDEX idx_git_repositories_url_hash ON git_repositories USING hash(url);

-- Comments for documentation
COMMENT ON TABLE git_repositories IS 'Centralized git repository authentication and metadata storage for GitOps operations';
COMMENT ON COLUMN git_repositories.encrypted_credentials IS 'AES-256-GCM encrypted git credentials, never exposed in API responses';
COMMENT ON COLUMN git_repositories.credentials_key_version IS 'Version of encryption key used, supports key rotation';
COMMENT ON COLUMN git_repositories.connection_status IS 'Current connection status, updated by periodic validation';

-- Function to update last_modified timestamp
CREATE OR REPLACE FUNCTION update_git_repositories_last_modified()
RETURNS TRIGGER AS $$
BEGIN
    NEW.last_modified = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Add trigger for automatic timestamp updates
CREATE TRIGGER update_git_repositories_last_modified 
    BEFORE UPDATE ON git_repositories 
    FOR EACH ROW EXECUTE FUNCTION update_git_repositories_last_modified();