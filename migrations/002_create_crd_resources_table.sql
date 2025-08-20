-- CRD Resources Table Migration for CNOC HNP Feature Parity
-- Created as part of FORGE Symphony swarm coordination
-- Supports all 12 HNP CRD types with comprehensive metadata

CREATE TABLE IF NOT EXISTS crd_resources (
    -- Core identification
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    fabric_id UUID NOT NULL REFERENCES fabrics(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    kind VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN (
        'vpc', 'external', 'external-attachment', 'external-peering',
        'ipv4-namespace', 'vpc-attachment', 'vpc-peering',
        'connection', 'switch', 'server', 'switch-group', 'vlan-namespace'
    )),

    -- Kubernetes metadata
    api_version VARCHAR(100) NOT NULL DEFAULT 'vpc.githedgehog.com/v1beta1',
    namespace VARCHAR(253) DEFAULT 'default',
    labels JSONB DEFAULT '{}',

    -- CRD content (YAML storage equivalent to HNP)
    spec JSONB NOT NULL DEFAULT '{}',
    status JSONB DEFAULT '{}',

    -- CNOC-specific metadata
    crd_status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (crd_status IN (
        'active', 'pending', 'error', 'deleting', 'unknown'
    )),
    validation_status VARCHAR(20) DEFAULT 'pending',
    error_message TEXT,

    -- GitOps tracking (equivalent to HNP git integration)
    git_file_path TEXT,
    git_commit_hash VARCHAR(40),
    last_synced_from VARCHAR(20) DEFAULT 'manual' CHECK (last_synced_from IN (
        'git', 'kubernetes', 'manual', 'api'
    )),
    last_sync_time TIMESTAMP DEFAULT NOW(),

    -- Audit fields
    created TIMESTAMP DEFAULT NOW(),
    last_modified TIMESTAMP DEFAULT NOW(),
    created_by VARCHAR(100) DEFAULT 'system',
    modified_by VARCHAR(100) DEFAULT 'system',

    -- Constraints
    UNIQUE(fabric_id, name, type),
    CONSTRAINT valid_api_version CHECK (
        api_version IN (
            'vpc.githedgehog.com/v1beta1',
            'wiring.githedgehog.com/v1beta1'
        )
    )
);

-- Indexes for performance (equivalent to HNP database optimization)
CREATE INDEX IF NOT EXISTS idx_crd_resources_fabric_id ON crd_resources(fabric_id);
CREATE INDEX IF NOT EXISTS idx_crd_resources_type ON crd_resources(type);
CREATE INDEX IF NOT EXISTS idx_crd_resources_crd_status ON crd_resources(crd_status);
CREATE INDEX IF NOT EXISTS idx_crd_resources_name ON crd_resources(name);
CREATE INDEX IF NOT EXISTS idx_crd_resources_fabric_type ON crd_resources(fabric_id, type);
CREATE INDEX IF NOT EXISTS idx_crd_resources_last_sync ON crd_resources(last_sync_time);

-- GIN index for JSON search on spec and labels
CREATE INDEX IF NOT EXISTS idx_crd_resources_spec_gin ON crd_resources USING GIN (spec);
CREATE INDEX IF NOT EXISTS idx_crd_resources_labels_gin ON crd_resources USING GIN (labels);

-- Trigger for automatic last_modified update
CREATE OR REPLACE FUNCTION update_crd_resources_last_modified()
RETURNS TRIGGER AS $$
BEGIN
    NEW.last_modified = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

DROP TRIGGER IF EXISTS trigger_update_crd_resources_last_modified ON crd_resources;
CREATE TRIGGER trigger_update_crd_resources_last_modified
    BEFORE UPDATE ON crd_resources
    FOR EACH ROW
    EXECUTE FUNCTION update_crd_resources_last_modified();

-- Sample data for development and testing (HNP equivalent CRDs)
INSERT INTO crd_resources (fabric_id, name, kind, type, api_version, namespace, spec, crd_status) 
SELECT 
    f.id,
    'test-vpc-' || f.name,
    'VPC',
    'vpc',
    'vpc.githedgehog.com/v1beta1',
    'default',
    '{"vni": 1000, "ipv4Namespace": "default", "permit": [{"vpc": "external"}]}'::jsonb,
    'active'
FROM fabrics f
WHERE f.name = 'development-fabric'
ON CONFLICT (fabric_id, name, type) DO NOTHING;

INSERT INTO crd_resources (fabric_id, name, kind, type, api_version, namespace, spec, crd_status)
SELECT 
    f.id,
    'switch-leaf-01-' || f.name,
    'Switch',
    'switch',
    'wiring.githedgehog.com/v1beta1',
    'default',
    '{"port": {"GigEthernet": 48, "TenGigEthernet": 8}, "role": "leaf", "group": "leaf-switches"}'::jsonb,
    'active'
FROM fabrics f
WHERE f.name = 'development-fabric'
ON CONFLICT (fabric_id, name, type) DO NOTHING;

INSERT INTO crd_resources (fabric_id, name, kind, type, api_version, namespace, spec, crd_status)
SELECT 
    f.id,
    'connection-main-' || f.name,
    'Connection',
    'connection',
    'wiring.githedgehog.com/v1beta1',
    'default',
    '{"switch": "switch-leaf-01", "port": "GigEthernet1/0/1", "server": "server-01", "type": "server"}'::jsonb,
    'active'
FROM fabrics f
WHERE f.name = 'development-fabric'
ON CONFLICT (fabric_id, name, type) DO NOTHING;

-- Comments for documentation
COMMENT ON TABLE crd_resources IS 'CRD Resources table - equivalent to HNP CRD models, supports all 12 CRD types with GitOps integration';
COMMENT ON COLUMN crd_resources.type IS 'CRD type - one of 12 HNP types: VPC API (7) + Wiring API (5)';
COMMENT ON COLUMN crd_resources.spec IS 'YAML spec content stored as JSONB for efficient querying';
COMMENT ON COLUMN crd_resources.git_file_path IS 'Path to YAML file in Git repository for GitOps sync';
COMMENT ON COLUMN crd_resources.last_synced_from IS 'Source of last sync: git, kubernetes, manual, or api';