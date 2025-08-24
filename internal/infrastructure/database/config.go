package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Host            string
	Port            int
	DatabaseName    string
	Username        string
	Password        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	ConnectionTimeout time.Duration
}

// GetDatabaseConfig creates database configuration from environment variables
func GetDatabaseConfig() *DatabaseConfig {
	config := &DatabaseConfig{
		Host:              getEnvOrDefault("DB_HOST", "localhost"),
		Port:              getEnvIntOrDefault("DB_PORT", 5432),
		DatabaseName:      getEnvOrDefault("DB_NAME", "cnoc"),
		Username:          getEnvOrDefault("DB_USER", "cnoc"),
		Password:          getEnvOrDefault("DB_PASSWORD", "cnoc"),
		SSLMode:           getEnvOrDefault("DB_SSL_MODE", "disable"),
		MaxOpenConns:      getEnvIntOrDefault("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:      getEnvIntOrDefault("DB_MAX_IDLE_CONNS", 5),
		ConnMaxLifetime:   time.Duration(getEnvIntOrDefault("DB_CONN_MAX_LIFETIME_MINUTES", 30)) * time.Minute,
		ConnMaxIdleTime:   time.Duration(getEnvIntOrDefault("DB_CONN_MAX_IDLE_MINUTES", 15)) * time.Minute,
		ConnectionTimeout: time.Duration(getEnvIntOrDefault("DB_CONN_TIMEOUT_SECONDS", 30)) * time.Second,
	}

	// Special handling for test environment
	if config.DatabaseName == "cnoc" && os.Getenv("DB_NAME") == "" {
		// Check if we're in test mode
		if os.Getenv("FORGE_TEST_MODE") == "true" {
			config.DatabaseName = "cnoc_test"
		}
	}

	return config
}

// ConnectionString returns the PostgreSQL connection string
func (c *DatabaseConfig) ConnectionString() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s&connect_timeout=%d",
		c.Username,
		c.Password,
		c.Host,
		c.Port,
		c.DatabaseName,
		c.SSLMode,
		int(c.ConnectionTimeout.Seconds()),
	)
}

// NewDatabase creates and configures a new database connection
func NewDatabase() (*sql.DB, error) {
	config := GetDatabaseConfig()
	
	db, err := sql.Open("postgres", config.ConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)
	db.SetConnMaxIdleTime(config.ConnMaxIdleTime)

	// Test the connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("Database connection established: %s:%d/%s", config.Host, config.Port, config.DatabaseName)
	return db, nil
}

// RunMigrations executes database migrations
func RunMigrations(db *sql.DB) error {
	migrationSQL := `
		-- Enable uuid extension for UUID generation
		CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
		
		-- Create fabrics table with comprehensive field support
		CREATE TABLE IF NOT EXISTS fabrics (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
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
			git_repository_id UUID, -- Foreign key for future GitRepository table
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

		DROP TRIGGER IF EXISTS update_fabrics_last_modified ON fabrics;
		CREATE TRIGGER update_fabrics_last_modified 
			BEFORE UPDATE ON fabrics 
			FOR EACH ROW 
			EXECUTE PROCEDURE update_last_modified_column();

		-- Insert sample development data for testing (only if not exists)
		INSERT INTO fabrics (
			name, description, status, connection_status, sync_status,
			kubernetes_server, git_repository, gitops_directory, gitops_branch,
			cached_crd_count, cached_vpc_count, cached_switch_count,
			drift_status, drift_count, created_by, modified_by
		) VALUES 
		(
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
		) ON CONFLICT (name) DO NOTHING;

		-- Create VPCs table for VPC service integration testing
		CREATE TABLE IF NOT EXISTS vpcs (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			fabric_id UUID NOT NULL,
			name VARCHAR(100) NOT NULL,
			namespace VARCHAR(100) NOT NULL,
			
			-- VPC-specific networking fields
			vni INTEGER NOT NULL CHECK (vni >= 1000 AND vni <= 9999),
			ipv4_namespace VARCHAR(200) NOT NULL,
			subnets JSONB DEFAULT '[]'::jsonb,
			
			-- Status and synchronization tracking
			status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'active', 'inactive', 'error')),
			crd_status VARCHAR(20) NOT NULL DEFAULT 'not_synced' CHECK (crd_status IN ('not_synced', 'synced', 'out_of_sync', 'error')),
			last_sync_time TIMESTAMP,
			sync_error TEXT,
			
			-- Kubernetes metadata
			kubernetes_uid VARCHAR(100),
			crd_generation BIGINT DEFAULT 0,
			labels JSONB DEFAULT '{}'::jsonb,
			annotations JSONB DEFAULT '{}'::jsonb,
			
			-- Audit fields
			created TIMESTAMP NOT NULL DEFAULT NOW(),
			last_modified TIMESTAMP NOT NULL DEFAULT NOW(),
			created_by VARCHAR(100) NOT NULL DEFAULT 'system',
			modified_by VARCHAR(100) NOT NULL DEFAULT 'system',
			
			-- Constraints
			UNIQUE(fabric_id, name, namespace),
			UNIQUE(fabric_id, vni)
		);

		-- Create indexes for VPCs table
		CREATE INDEX IF NOT EXISTS idx_vpcs_fabric_id ON vpcs(fabric_id);
		CREATE INDEX IF NOT EXISTS idx_vpcs_name ON vpcs(name);
		CREATE INDEX IF NOT EXISTS idx_vpcs_namespace ON vpcs(namespace);
		CREATE INDEX IF NOT EXISTS idx_vpcs_vni ON vpcs(vni);
		CREATE INDEX IF NOT EXISTS idx_vpcs_status ON vpcs(status);
		CREATE INDEX IF NOT EXISTS idx_vpcs_crd_status ON vpcs(crd_status);
		CREATE INDEX IF NOT EXISTS idx_vpcs_kubernetes_uid ON vpcs(kubernetes_uid);
		CREATE INDEX IF NOT EXISTS idx_vpcs_created ON vpcs(created);
		CREATE INDEX IF NOT EXISTS idx_vpcs_last_modified ON vpcs(last_modified);

		-- Create trigger for VPCs last_modified auto-update
		DROP TRIGGER IF EXISTS update_vpcs_last_modified ON vpcs;
		CREATE TRIGGER update_vpcs_last_modified 
			BEFORE UPDATE ON vpcs 
			FOR EACH ROW 
			EXECUTE PROCEDURE update_last_modified_column();

		-- Insert sample VPC data for testing (only if not exists)
		INSERT INTO vpcs (
			fabric_id, name, namespace, vni, ipv4_namespace, subnets,
			status, crd_status, kubernetes_uid, crd_generation,
			created_by, modified_by
		) 
		SELECT 
			f.id,
			'sample-vpc-' || uuid_generate_v4()::text,
			'production',
			1000 + (row_number() OVER ())::integer,
			'production-ipv4',
			'["10.0.1.0/24", "10.0.2.0/24"]'::jsonb,
			'active',
			'synced',
			'k8s-uid-' || uuid_generate_v4()::text,
			1,
			'cnoc-system',
			'cnoc-system'
		FROM fabrics f 
		WHERE f.status = 'active'
		LIMIT 3
		ON CONFLICT (fabric_id, name, namespace) DO NOTHING;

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

		-- Create view for VPC summary statistics
		CREATE OR REPLACE VIEW vpc_summary AS
		SELECT 
			COUNT(*) as total_vpcs,
			COUNT(CASE WHEN status = 'active' THEN 1 END) as active_vpcs,
			COUNT(CASE WHEN status = 'pending' THEN 1 END) as pending_vpcs,
			COUNT(CASE WHEN status = 'inactive' THEN 1 END) as inactive_vpcs,
			COUNT(CASE WHEN status = 'error' THEN 1 END) as error_vpcs,
			COUNT(CASE WHEN crd_status = 'synced' THEN 1 END) as synced_vpcs,
			COUNT(CASE WHEN crd_status = 'out_of_sync' THEN 1 END) as out_of_sync_vpcs,
			COUNT(CASE WHEN kubernetes_uid IS NOT NULL THEN 1 END) as vpcs_with_k8s_uid,
			MIN(vni) as min_vni,
			MAX(vni) as max_vni,
			COUNT(DISTINCT fabric_id) as fabrics_with_vpcs,
			MAX(last_sync_time) as latest_vpc_sync_time,
			MIN(created) as oldest_vpc_created
		FROM vpcs;

		-- ================================================================================
		-- Git Repositories Table - FORGE Implementation for GitOps
		-- ================================================================================
		
		CREATE TABLE IF NOT EXISTS git_repositories (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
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
		CREATE INDEX IF NOT EXISTS idx_git_repositories_connection_status ON git_repositories(connection_status);
		CREATE INDEX IF NOT EXISTS idx_git_repositories_last_validated ON git_repositories(last_validated);
		CREATE INDEX IF NOT EXISTS idx_git_repositories_created ON git_repositories(created);
		CREATE INDEX IF NOT EXISTS idx_git_repositories_auth_type ON git_repositories(authentication_type);
		CREATE INDEX IF NOT EXISTS idx_git_repositories_url_hash ON git_repositories USING hash(url);

		-- Add trigger for git_repositories automatic timestamp updates
		DROP TRIGGER IF EXISTS update_git_repositories_last_modified ON git_repositories;
		CREATE TRIGGER update_git_repositories_last_modified 
			BEFORE UPDATE ON git_repositories 
			FOR EACH ROW 
			EXECUTE PROCEDURE update_last_modified_column();
	`

	_, err := db.Exec(migrationSQL)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// HealthCheck verifies database connectivity and basic functionality
func HealthCheck(db *sql.DB) error {
	// Test basic connectivity
	if err := db.Ping(); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Test read operation on fabrics table
	var fabricCount int
	err := db.QueryRow("SELECT COUNT(*) FROM fabrics").Scan(&fabricCount)
	if err != nil {
		return fmt.Errorf("database read test (fabrics) failed: %w", err)
	}

	// Test read operation on vpcs table
	var vpcCount int
	err = db.QueryRow("SELECT COUNT(*) FROM vpcs").Scan(&vpcCount)
	if err != nil {
		return fmt.Errorf("database read test (vpcs) failed: %w", err)
	}

	// Test read operation on git_repositories table
	var gitRepoCount int
	err = db.QueryRow("SELECT COUNT(*) FROM git_repositories").Scan(&gitRepoCount)
	if err != nil {
		return fmt.Errorf("database read test (git_repositories) failed: %w", err)
	}

	log.Printf("Database health check passed - %d fabrics, %d vpcs, %d git repositories in database", fabricCount, vpcCount, gitRepoCount)
	return nil
}

// Helper functions for environment variable parsing
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intValue int
		if _, err := fmt.Sscanf(value, "%d", &intValue); err == nil {
			return intValue
		}
	}
	return defaultValue
}