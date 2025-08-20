package testing

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hedgehog/cnoc/internal/domain"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// FORGE Database Test Utilities
// Provides comprehensive database testing infrastructure following FORGE methodology

// DatabaseTestHelper provides utilities for database testing
type DatabaseTestHelper struct {
	db           *sql.DB
	testSchema   string
	initialized  bool
	transactions []*sql.Tx
	cleanupFuncs []func()
}

// NewDatabaseTestHelper creates a new database test helper
func NewDatabaseTestHelper(t *testing.T) *DatabaseTestHelper {
	helper := &DatabaseTestHelper{
		testSchema:   fmt.Sprintf("test_schema_%d", time.Now().Unix()),
		transactions: make([]*sql.Tx, 0),
		cleanupFuncs: make([]func(), 0),
	}
	
	helper.initializeDatabase(t)
	return helper
}

// initializeDatabase sets up the test database connection
func (h *DatabaseTestHelper) initializeDatabase(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://cnoc:cnoc@localhost/cnoc_test?sslmode=disable"
	}
	
	var err error
	h.db, err = sql.Open("postgres", dbURL)
	require.NoError(t, err, "Failed to connect to test database")
	
	err = h.db.Ping()
	require.NoError(t, err, "Failed to ping test database")
	
	h.setupTestSchema(t)
	h.initialized = true
}

// setupTestSchema creates the test database schema
func (h *DatabaseTestHelper) setupTestSchema(t *testing.T) {
	// Create test schema
	_, err := h.db.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", h.testSchema))
	require.NoError(t, err, "Failed to create test schema")
	
	// Set search path to test schema
	_, err = h.db.Exec(fmt.Sprintf("SET search_path = %s, public", h.testSchema))
	require.NoError(t, err, "Failed to set search path")
	
	h.createTables(t)
}

// createTables creates all required test tables
func (h *DatabaseTestHelper) createTables(t *testing.T) {
	tables := h.getTableDefinitions()
	
	for tableName, tableSQL := range tables {
		_, err := h.db.Exec(tableSQL)
		require.NoError(t, err, fmt.Sprintf("Failed to create table: %s", tableName))
	}
}

// getTableDefinitions returns SQL definitions for all test tables
func (h *DatabaseTestHelper) getTableDefinitions() map[string]string {
	return map[string]string{
		"fabrics": `
			CREATE TABLE fabrics (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				name VARCHAR(255) NOT NULL UNIQUE,
				description TEXT,
				status VARCHAR(50) DEFAULT 'planned' CHECK (status IN ('planned', 'active', 'maintenance', 'retired')),
				connection_status VARCHAR(50) DEFAULT 'unknown' CHECK (connection_status IN ('unknown', 'connected', 'failed', 'pending')),
				sync_status VARCHAR(50) DEFAULT 'never_synced' CHECK (sync_status IN ('never_synced', 'in_sync', 'out_of_sync', 'syncing', 'error')),
				kubernetes_server VARCHAR(500),
				kubernetes_token TEXT,
				git_repository_id UUID,
				gitops_directory VARCHAR(500),
				gitops_branch VARCHAR(255) DEFAULT 'main',
				last_git_sync TIMESTAMP,
				last_git_commit_hash VARCHAR(255),
				git_sync_status VARCHAR(50) DEFAULT 'never_synced' CHECK (git_sync_status IN ('never_synced', 'in_sync', 'out_of_sync', 'syncing', 'error')),
				cached_crd_count INTEGER DEFAULT 0 CHECK (cached_crd_count >= 0),
				cached_vpc_count INTEGER DEFAULT 0 CHECK (cached_vpc_count >= 0),
				cached_switch_count INTEGER DEFAULT 0 CHECK (cached_switch_count >= 0),
				last_sync_time TIMESTAMP DEFAULT NOW(),
				drift_status VARCHAR(50) DEFAULT 'unknown',
				drift_count INTEGER DEFAULT 0 CHECK (drift_count >= 0),
				last_drift_check TIMESTAMP DEFAULT NOW(),
				created TIMESTAMP DEFAULT NOW(),
				last_modified TIMESTAMP DEFAULT NOW(),
				created_by VARCHAR(255),
				modified_by VARCHAR(255),
				CONSTRAINT valid_name CHECK (LENGTH(TRIM(name)) > 0),
				CONSTRAINT valid_k8s_server CHECK (kubernetes_server IS NULL OR kubernetes_server LIKE 'https://%')
			);
		`,
		"crd_resources": `
			CREATE TABLE crd_resources (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				fabric_id UUID NOT NULL,
				name VARCHAR(255) NOT NULL,
				kind VARCHAR(255) NOT NULL,
				type VARCHAR(255) NOT NULL CHECK (type IN (
					'vpc', 'external', 'external-attachment', 'external-peering', 'ipv4-namespace',
					'vpc-attachment', 'vpc-peering', 'connection', 'switch', 'server', 
					'switch-group', 'vlan-namespace'
				)),
				api_version VARCHAR(255),
				namespace VARCHAR(255),
				labels JSONB DEFAULT '{}',
				spec JSONB DEFAULT '{}',
				status JSONB DEFAULT '{}',
				crd_status VARCHAR(50) DEFAULT 'pending' CHECK (crd_status IN ('active', 'pending', 'error', 'deleting', 'unknown')),
				validation_status VARCHAR(50) DEFAULT 'pending',
				error_message TEXT,
				git_file_path VARCHAR(500),
				git_commit_hash VARCHAR(255),
				last_synced_from VARCHAR(50) CHECK (last_synced_from IN ('git', 'kubernetes', NULL)),
				last_sync_time TIMESTAMP DEFAULT NOW(),
				created TIMESTAMP DEFAULT NOW(),
				last_modified TIMESTAMP DEFAULT NOW(),
				created_by VARCHAR(255),
				modified_by VARCHAR(255),
				FOREIGN KEY (fabric_id) REFERENCES fabrics(id) ON DELETE CASCADE,
				UNIQUE(fabric_id, name, type),
				CONSTRAINT valid_name CHECK (LENGTH(TRIM(name)) > 0),
				CONSTRAINT valid_kind CHECK (LENGTH(TRIM(kind)) > 0)
			);
		`,
		"git_repositories": `
			CREATE TABLE git_repositories (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				name VARCHAR(255) NOT NULL UNIQUE,
				url VARCHAR(500) NOT NULL,
				branch VARCHAR(255) DEFAULT 'main',
				access_token TEXT,
				ssh_key TEXT,
				webhook_secret VARCHAR(255),
				last_sync TIMESTAMP,
				sync_status VARCHAR(50) DEFAULT 'never_synced' CHECK (sync_status IN ('never_synced', 'in_sync', 'out_of_sync', 'syncing', 'error')),
				created TIMESTAMP DEFAULT NOW(),
				last_modified TIMESTAMP DEFAULT NOW(),
				CONSTRAINT valid_name CHECK (LENGTH(TRIM(name)) > 0),
				CONSTRAINT valid_url CHECK (url LIKE 'https://%' OR url LIKE 'git@%')
			);
		`,
		"fabric_sync_operations": `
			CREATE TABLE fabric_sync_operations (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				fabric_id UUID NOT NULL,
				operation_id VARCHAR(255) NOT NULL UNIQUE,
				status VARCHAR(50) DEFAULT 'initiated' CHECK (status IN ('initiated', 'running', 'completed', 'failed', 'cancelled')),
				start_time TIMESTAMP DEFAULT NOW(),
				end_time TIMESTAMP,
				progress INTEGER DEFAULT 0 CHECK (progress >= 0 AND progress <= 100),
				crds_processed INTEGER DEFAULT 0 CHECK (crds_processed >= 0),
				crds_total INTEGER DEFAULT 0 CHECK (crds_total >= 0),
				errors_count INTEGER DEFAULT 0 CHECK (errors_count >= 0),
				errors JSONB DEFAULT '[]',
				results JSONB DEFAULT '{}',
				git_commit_hash VARCHAR(255),
				git_directory VARCHAR(500),
				created TIMESTAMP DEFAULT NOW(),
				FOREIGN KEY (fabric_id) REFERENCES fabrics(id) ON DELETE CASCADE
			);
		`,
		"fabric_activities": `
			CREATE TABLE fabric_activities (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				fabric_id UUID NOT NULL,
				fabric_name VARCHAR(255) NOT NULL,
				operation VARCHAR(255) NOT NULL,
				status VARCHAR(50) NOT NULL,
				description TEXT,
				timestamp TIMESTAMP DEFAULT NOW(),
				metadata JSONB DEFAULT '{}',
				FOREIGN KEY (fabric_id) REFERENCES fabrics(id) ON DELETE CASCADE
			);
		`,
	}
}

// CreateTestFabric creates a test fabric and returns its ID
func (h *DatabaseTestHelper) CreateTestFabric(t *testing.T, fabric *domain.Fabric) string {
	insertSQL := `
		INSERT INTO fabrics (name, description, status, kubernetes_server, gitops_directory, gitops_branch)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	
	var id string
	err := h.db.QueryRow(insertSQL,
		fabric.Name,
		fabric.Description,
		fabric.Status,
		fabric.KubernetesServer,
		fabric.GitOpsDirectory,
		fabric.GitOpsBranch,
	).Scan(&id)
	
	require.NoError(t, err, "Failed to create test fabric")
	return id
}

// CreateTestCRD creates a test CRD and returns its ID
func (h *DatabaseTestHelper) CreateTestCRD(t *testing.T, crd *domain.CRDResource) string {
	insertSQL := `
		INSERT INTO crd_resources (fabric_id, name, kind, type, api_version, spec)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	
	var id string
	err := h.db.QueryRow(insertSQL,
		crd.FabricID,
		crd.Name,
		crd.Kind,
		crd.Type,
		crd.APIVersion,
		crd.Spec,
	).Scan(&id)
	
	require.NoError(t, err, "Failed to create test CRD")
	return id
}

// GetFabricByID retrieves a fabric by ID
func (h *DatabaseTestHelper) GetFabricByID(t *testing.T, fabricID string) *domain.Fabric {
	selectSQL := `
		SELECT id, name, description, status, connection_status, sync_status,
		       kubernetes_server, gitops_directory, gitops_branch, git_sync_status,
		       cached_crd_count, cached_vpc_count, cached_switch_count,
		       drift_status, drift_count, created, last_modified, created_by, modified_by
		FROM fabrics WHERE id = $1
	`
	
	fabric := &domain.Fabric{}
	var createdBy, modifiedBy sql.NullString
	
	err := h.db.QueryRow(selectSQL, fabricID).Scan(
		&fabric.ID,
		&fabric.Name,
		&fabric.Description,
		&fabric.Status,
		&fabric.ConnectionStatus,
		&fabric.SyncStatus,
		&fabric.KubernetesServer,
		&fabric.GitOpsDirectory,
		&fabric.GitOpsBranch,
		&fabric.GitSyncStatus,
		&fabric.CachedCRDCount,
		&fabric.CachedVPCCount,
		&fabric.CachedSwitchCount,
		&fabric.DriftStatus,
		&fabric.DriftCount,
		&fabric.Created,
		&fabric.LastModified,
		&createdBy,
		&modifiedBy,
	)
	
	require.NoError(t, err, "Failed to retrieve fabric")
	
	if createdBy.Valid {
		fabric.CreatedBy = createdBy.String
	}
	if modifiedBy.Valid {
		fabric.ModifiedBy = modifiedBy.String
	}
	
	return fabric
}

// GetCRDByID retrieves a CRD by ID
func (h *DatabaseTestHelper) GetCRDByID(t *testing.T, crdID string) *domain.CRDResource {
	selectSQL := `
		SELECT id, fabric_id, name, kind, type, api_version, namespace,
		       labels, spec, status, crd_status, validation_status, error_message,
		       git_file_path, git_commit_hash, last_synced_from, last_sync_time,
		       created, last_modified, created_by, modified_by
		FROM crd_resources WHERE id = $1
	`
	
	crd := &domain.CRDResource{}
	var namespace, errorMessage, gitFilePath, gitCommitHash, lastSyncedFrom sql.NullString
	var createdBy, modifiedBy sql.NullString
	
	err := h.db.QueryRow(selectSQL, crdID).Scan(
		&crd.ID,
		&crd.FabricID,
		&crd.Name,
		&crd.Kind,
		&crd.Type,
		&crd.APIVersion,
		&namespace,
		&crd.Labels,
		&crd.Spec,
		&crd.Status,
		&crd.CRDStatus,
		&crd.ValidationStatus,
		&errorMessage,
		&gitFilePath,
		&gitCommitHash,
		&lastSyncedFrom,
		&crd.LastSyncTime,
		&crd.Created,
		&crd.LastModified,
		&createdBy,
		&modifiedBy,
	)
	
	require.NoError(t, err, "Failed to retrieve CRD")
	
	if namespace.Valid {
		crd.Namespace = namespace.String
	}
	if errorMessage.Valid {
		crd.ErrorMessage = errorMessage.String
	}
	if gitFilePath.Valid {
		crd.GitFilePath = gitFilePath.String
	}
	if gitCommitHash.Valid {
		crd.GitCommitHash = gitCommitHash.String
	}
	if lastSyncedFrom.Valid {
		crd.LastSyncedFrom = lastSyncedFrom.String
	}
	if createdBy.Valid {
		crd.CreatedBy = createdBy.String
	}
	if modifiedBy.Valid {
		crd.ModifiedBy = modifiedBy.String
	}
	
	return crd
}

// CountFabrics returns the count of fabrics with optional status filter
func (h *DatabaseTestHelper) CountFabrics(t *testing.T, status string) int {
	var count int
	var err error
	
	if status == "" {
		err = h.db.QueryRow("SELECT COUNT(*) FROM fabrics").Scan(&count)
	} else {
		err = h.db.QueryRow("SELECT COUNT(*) FROM fabrics WHERE status = $1", status).Scan(&count)
	}
	
	require.NoError(t, err, "Failed to count fabrics")
	return count
}

// CountCRDs returns the count of CRDs with optional type filter
func (h *DatabaseTestHelper) CountCRDs(t *testing.T, crdType string) int {
	var count int
	var err error
	
	if crdType == "" {
		err = h.db.QueryRow("SELECT COUNT(*) FROM crd_resources").Scan(&count)
	} else {
		err = h.db.QueryRow("SELECT COUNT(*) FROM crd_resources WHERE type = $1", crdType).Scan(&count)
	}
	
	require.NoError(t, err, "Failed to count CRDs")
	return count
}

// BeginTransaction starts a database transaction for testing
func (h *DatabaseTestHelper) BeginTransaction(t *testing.T) *sql.Tx {
	tx, err := h.db.Begin()
	require.NoError(t, err, "Failed to begin transaction")
	
	h.transactions = append(h.transactions, tx)
	return tx
}

// RollbackTransaction rolls back a specific transaction
func (h *DatabaseTestHelper) RollbackTransaction(t *testing.T, tx *sql.Tx) {
	err := tx.Rollback()
	require.NoError(t, err, "Failed to rollback transaction")
	
	// Remove from tracked transactions
	for i, tracked := range h.transactions {
		if tracked == tx {
			h.transactions = append(h.transactions[:i], h.transactions[i+1:]...)
			break
		}
	}
}

// CommitTransaction commits a specific transaction
func (h *DatabaseTestHelper) CommitTransaction(t *testing.T, tx *sql.Tx) {
	err := tx.Commit()
	require.NoError(t, err, "Failed to commit transaction")
	
	// Remove from tracked transactions
	for i, tracked := range h.transactions {
		if tracked == tx {
			h.transactions = append(h.transactions[:i], h.transactions[i+1:]...)
			break
		}
	}
}

// CleanupTestData removes all test data from tables
func (h *DatabaseTestHelper) CleanupTestData(t *testing.T) {
	tables := []string{
		"fabric_activities",
		"fabric_sync_operations",
		"crd_resources",
		"fabrics",
		"git_repositories",
	}
	
	for _, table := range tables {
		_, err := h.db.Exec(fmt.Sprintf("DELETE FROM %s", table))
		require.NoError(t, err, fmt.Sprintf("Failed to cleanup table: %s", table))
	}
}

// AddCleanupFunc registers a cleanup function to be called on teardown
func (h *DatabaseTestHelper) AddCleanupFunc(cleanupFunc func()) {
	h.cleanupFuncs = append(h.cleanupFuncs, cleanupFunc)
}

// Teardown cleans up the database test helper
func (h *DatabaseTestHelper) Teardown(t *testing.T) {
	// Execute cleanup functions
	for _, cleanupFunc := range h.cleanupFuncs {
		cleanupFunc()
	}
	
	// Rollback any remaining transactions
	for _, tx := range h.transactions {
		tx.Rollback()
	}
	
	// Drop test schema
	if h.testSchema != "" {
		_, err := h.db.Exec(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", h.testSchema))
		if err != nil {
			t.Logf("Warning: Failed to drop test schema %s: %v", h.testSchema, err)
		}
	}
	
	// Close database connection
	if h.db != nil {
		h.db.Close()
	}
}

// ValidateConstraints validates that database constraints are working
func (h *DatabaseTestHelper) ValidateConstraints(t *testing.T) {
	testCases := []struct {
		name        string
		sql         string
		expectError bool
		errorType   string
	}{
		{
			name:        "Fabric name cannot be empty",
			sql:         "INSERT INTO fabrics (name) VALUES ('')",
			expectError: true,
			errorType:   "check_violation",
		},
		{
			name:        "Fabric kubernetes_server must be HTTPS",
			sql:         "INSERT INTO fabrics (name, kubernetes_server) VALUES ('test', 'http://invalid')",
			expectError: true,
			errorType:   "check_violation",
		},
		{
			name:        "CRD fabric_id must exist",
			sql:         "INSERT INTO crd_resources (fabric_id, name, kind, type) VALUES ('00000000-0000-0000-0000-000000000000', 'test', 'VPC', 'vpc')",
			expectError: true,
			errorType:   "foreign_key_violation",
		},
		{
			name:        "Valid fabric insertion",
			sql:         "INSERT INTO fabrics (name, kubernetes_server) VALUES ('valid-fabric', 'https://k8s.example.com')",
			expectError: false,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.db.Exec(tc.sql)
			
			if tc.expectError {
				require.Error(t, err, "Expected constraint violation")
				
				if tc.errorType != "" {
					pqErr, ok := err.(*pq.Error)
					require.True(t, ok, "Expected PostgreSQL error")
					require.Contains(t, string(pqErr.Code), tc.errorType)
				}
			} else {
				require.NoError(t, err, "Expected successful insertion")
				
				// Cleanup successful insertions
				if strings.HasPrefix(tc.sql, "INSERT INTO fabrics") {
					h.db.Exec("DELETE FROM fabrics WHERE name = 'valid-fabric'")
				}
			}
		})
	}
}

// BenchmarkDatabaseOperations runs performance benchmarks on database operations
func (h *DatabaseTestHelper) BenchmarkDatabaseOperations(t *testing.T) {
	// This would typically use testing.B, but we'll simulate for the test framework
	
	// Benchmark fabric insertions
	start := time.Now()
	for i := 0; i < 100; i++ {
		fabric := &domain.Fabric{
			Name:             fmt.Sprintf("bench-fabric-%d", i),
			Description:      fmt.Sprintf("Benchmark fabric %d", i),
			Status:           domain.FabricStatusActive,
			KubernetesServer: "https://k8s-bench.example.com:6443",
			GitOpsDirectory:  fmt.Sprintf("gitops/bench-%d/", i),
		}
		h.CreateTestFabric(t, fabric)
	}
	fabricInsertDuration := time.Since(start)
	
	t.Logf("🔍 Fabric insertion benchmark: 100 inserts in %v (%.2f ops/sec)",
		fabricInsertDuration,
		100.0/fabricInsertDuration.Seconds())
	
	// Cleanup benchmark data
	_, err := h.db.Exec("DELETE FROM fabrics WHERE name LIKE 'bench-fabric-%'")
	require.NoError(t, err, "Failed to cleanup benchmark data")
}

// GetTestDatabase returns the underlying database connection for advanced testing
func (h *DatabaseTestHelper) GetTestDatabase() *sql.DB {
	return h.db
}

// ExecuteSQL executes arbitrary SQL for testing (use with caution)
func (h *DatabaseTestHelper) ExecuteSQL(t *testing.T, sql string, args ...interface{}) sql.Result {
	result, err := h.db.Exec(sql, args...)
	require.NoError(t, err, "Failed to execute SQL")
	return result
}

// QuerySQL executes a query and returns rows for testing
func (h *DatabaseTestHelper) QuerySQL(t *testing.T, sql string, args ...interface{}) *sql.Rows {
	rows, err := h.db.Query(sql, args...)
	require.NoError(t, err, "Failed to execute query")
	return rows
}