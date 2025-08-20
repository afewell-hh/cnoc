-- CNOC Fabric Management Database Schema
-- FORGE Movement 2: Database Foundation Implementation
-- GitHub Issue #1: Complete Fabric Management Implementation

-- Create fabrics table with comprehensive field support
CREATE TABLE IF NOT EXISTS fabrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    
    -- Status tracking (enum values as strings for PostgreSQL compatibility)
    status VARCHAR(20) NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'active', 'maintenance', 'retired')),
    connection_status VARCHAR(20) NOT NULL DEFAULT 'unknown' CHECK (connection_status IN ('unknown', 'connected', 'failed', 'pending')),
    sync_status VARCHAR(20) NOT NULL DEFAULT 'never_synced' CHECK (sync_status IN ('never_synced', 'in_sync', 'out_of_sync', 'syncing', 'error')),
    
    -- Kubernetes connection configuration
    kubernetes_server TEXT,
    kubernetes_token TEXT, -- Encrypted token storage
    
    -- GitOps configuration with enhanced Phase 4 support
    git_repository_id UUID REFERENCES git_repositories(id), -- Foreign key for future GitRepository table
    git_repository TEXT, -- Temporary field until GitRepository table is created
    gitops_directory TEXT NOT NULL DEFAULT '',
    gitops_branch VARCHAR(100) NOT NULL DEFAULT 'main',
    
    -- GitOps tracking fields
    last_git_sync TIMESTAMP,
    last_git_commit_hash VARCHAR(40), -- SHA-1 hash length
    git_sync_status VARCHAR(20) NOT NULL DEFAULT 'never_synced' CHECK (git_sync_status IN ('never_synced', 'in_sync', 'out_of_sync', 'syncing', 'error')),
    
    -- Caching and performance fields
    cached_crd_count INTEGER NOT NULL DEFAULT 0,
    cached_vpc_count INTEGER NOT NULL DEFAULT 0,
    cached_switch_count INTEGER NOT NULL DEFAULT 0,
    last_sync_time TIMESTAMP DEFAULT NOW(),
    
    -- Drift detection
    drift_status VARCHAR(20) NOT NULL DEFAULT 'unknown' CHECK (drift_status IN ('unknown', 'in_sync', 'drift_detected', 'sync_error')),
    drift_count INTEGER NOT NULL DEFAULT 0,
    last_drift_check TIMESTAMP DEFAULT NOW(),
    
    -- Audit fields
    created TIMESTAMP NOT NULL DEFAULT NOW(),
    last_modified TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by VARCHAR(100) NOT NULL DEFAULT 'system',
    modified_by VARCHAR(100) NOT NULL DEFAULT 'system'
);

-- Create indexes for performance optimization
CREATE INDEX IF NOT EXISTS idx_fabrics_name ON fabrics(name);
CREATE INDEX IF NOT EXISTS idx_fabrics_status ON fabrics(status);
CREATE INDEX IF NOT EXISTS idx_fabrics_connection_status ON fabrics(connection_status);
CREATE INDEX IF NOT EXISTS idx_fabrics_sync_status ON fabrics(sync_status);
CREATE INDEX IF NOT EXISTS idx_fabrics_git_sync_status ON fabrics(git_sync_status);
CREATE INDEX IF NOT EXISTS idx_fabrics_drift_status ON fabrics(drift_status);
CREATE INDEX IF NOT EXISTS idx_fabrics_created ON fabrics(created);
CREATE INDEX IF NOT EXISTS idx_fabrics_last_modified ON fabrics(last_modified);

-- Create a trigger to automatically update last_modified timestamp
CREATE OR REPLACE FUNCTION update_last_modified_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.last_modified = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_fabrics_last_modified 
    BEFORE UPDATE ON fabrics 
    FOR EACH ROW 
    EXECUTE PROCEDURE update_last_modified_column();

-- Create git_repositories table for Phase 4 GitOps integration
CREATE TABLE IF NOT EXISTS git_repositories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) UNIQUE NOT NULL,
    url TEXT NOT NULL,
    branch VARCHAR(100) NOT NULL DEFAULT 'main',
    credentials_id UUID, -- For future credentials table
    access_token_encrypted TEXT, -- Encrypted access token
    created TIMESTAMP NOT NULL DEFAULT NOW(),
    last_modified TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by VARCHAR(100) NOT NULL DEFAULT 'system',
    modified_by VARCHAR(100) NOT NULL DEFAULT 'system'
);

-- Create indexes for git_repositories
CREATE INDEX IF NOT EXISTS idx_git_repositories_name ON git_repositories(name);
CREATE INDEX IF NOT EXISTS idx_git_repositories_url ON git_repositories(url);

-- Create trigger for git_repositories
CREATE TRIGGER update_git_repositories_last_modified 
    BEFORE UPDATE ON git_repositories 
    FOR EACH ROW 
    EXECUTE PROCEDURE update_last_modified_column();

-- Insert sample development data for testing
INSERT INTO fabrics (
    id, name, description, status, connection_status, sync_status,
    kubernetes_server, git_repository, gitops_directory, gitops_branch,
    cached_crd_count, cached_vpc_count, cached_switch_count,
    drift_status, drift_count, created_by, modified_by
) VALUES 
(
    'fabric-001',
    'production-fabric-1',
    'Production fabric for CNOC testing and development',
    'active',
    'connected',
    'in_sync',
    'https://k8s-prod.example.com:6443',
    'https://github.com/test/gitops-prod.git',
    'gitops/production/fabric-1/',
    'main',
    42,
    15,
    8,
    'in_sync',
    0,
    'cnoc-system',
    'cnoc-system'
),
(
    'fabric-002',
    'staging-fabric-1', 
    'Staging fabric for development and testing',
    'active',
    'connected',
    'out_of_sync',
    'https://k8s-staging.example.com:6443',
    'https://github.com/test/gitops-staging.git',
    'gitops/staging/fabric-1/',
    'develop',
    28,
    12,
    5,
    'drift_detected',
    3,
    'cnoc-system',
    'cnoc-system'
),
(
    'fabric-003',
    'development-fabric-1',
    'Development fabric for feature testing',
    'planned',
    'pending',
    'never_synced',
    'https://k8s-dev.example.com:6443',
    'https://github.com/test/gitops-dev.git',
    'gitops/development/fabric-1/',
    'feature-branch',
    0,
    0,
    0,
    'unknown',
    0,
    'cnoc-system',
    'cnoc-system'
) ON CONFLICT (id) DO NOTHING;

-- Add comments for documentation
COMMENT ON TABLE fabrics IS 'Core fabric management table for CNOC HNP feature parity';
COMMENT ON COLUMN fabrics.id IS 'Unique identifier for fabric (UUID)';
COMMENT ON COLUMN fabrics.name IS 'Human-readable fabric name (unique)';
COMMENT ON COLUMN fabrics.status IS 'Fabric configuration status: planned, active, maintenance, retired';
COMMENT ON COLUMN fabrics.connection_status IS 'Kubernetes connection status: unknown, connected, failed, pending';
COMMENT ON COLUMN fabrics.sync_status IS 'Synchronization status: never_synced, in_sync, out_of_sync, syncing, error';
COMMENT ON COLUMN fabrics.kubernetes_server IS 'Kubernetes API server endpoint';
COMMENT ON COLUMN fabrics.gitops_directory IS 'GitOps directory path for fabric resources';
COMMENT ON COLUMN fabrics.cached_crd_count IS 'Cached count of CRD resources for performance';
COMMENT ON COLUMN fabrics.drift_status IS 'Configuration drift detection status';
COMMENT ON COLUMN fabrics.drift_count IS 'Number of detected drift items';

-- Create view for fabric summary statistics
CREATE OR REPLACE VIEW fabric_summary AS
SELECT 
    COUNT(*) as total_fabrics,
    COUNT(CASE WHEN status = 'active' THEN 1 END) as active_fabrics,
    COUNT(CASE WHEN status = 'planned' THEN 1 END) as planned_fabrics,
    COUNT(CASE WHEN status = 'maintenance' THEN 1 END) as maintenance_fabrics,
    COUNT(CASE WHEN status = 'retired' THEN 1 END) as retired_fabrics,
    COUNT(CASE WHEN connection_status = 'connected' THEN 1 END) as connected_fabrics,
    COUNT(CASE WHEN sync_status = 'in_sync' THEN 1 END) as in_sync_fabrics,
    COUNT(CASE WHEN drift_count > 0 THEN 1 END) as fabrics_with_drift,
    SUM(cached_crd_count) as total_crds,
    SUM(cached_vpc_count) as total_vpcs,
    SUM(cached_switch_count) as total_switches,
    AVG(cached_crd_count) as avg_crds_per_fabric,
    MAX(last_sync_time) as latest_sync_time,
    MIN(created) as oldest_fabric_created
FROM fabrics;

COMMENT ON VIEW fabric_summary IS 'Aggregated statistics view for fabric dashboard';