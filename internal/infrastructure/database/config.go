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

	// Test read operation
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM fabrics").Scan(&count)
	if err != nil {
		return fmt.Errorf("database read test failed: %w", err)
	}

	log.Printf("Database health check passed - %d fabrics in database", count)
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