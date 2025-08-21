package integration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	
	"github.com/hedgehog/cnoc/internal/infrastructure/database"
)

// FORGE Layer 1: Bulletproof VPC Service Integration Tests
// These tests validate REAL backend functionality and CANNOT be bypassed with hardcoded values
// They MUST FAIL until actual service integration exists

// TestDatabaseRequired ensures tests only run with actual database
func TestDatabaseRequired(t *testing.T) {
	if os.Getenv("FORGE_INTEGRATION_DB_REQUIRED") != "true" {
		t.Skip("Integration tests require FORGE_INTEGRATION_DB_REQUIRED=true and running database")
	}

	// Verify actual database connection - tests MUST fail without real DB
	db, err := database.NewDatabase()
	require.NoError(t, err, "Integration tests require real database connection")
	defer db.Close()

	// Verify database schema exists
	var tableExists bool
	err = db.QueryRow("SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name='fabrics')").Scan(&tableExists)
	require.NoError(t, err, "Failed to check database schema")
	require.True(t, tableExists, "Database schema not initialized - run migrations first")
}

// VPCService defines the interface that MUST be implemented for tests to pass
// This interface CANNOT be mocked - it must interact with real systems
type VPCService interface {
	// Database persistence operations - MUST modify real database state
	CreateVPC(ctx context.Context, vpc *VPCEntity) (*VPCEntity, error)
	GetVPC(ctx context.Context, id string) (*VPCEntity, error)
	UpdateVPC(ctx context.Context, vpc *VPCEntity) (*VPCEntity, error)
	DeleteVPC(ctx context.Context, id string) error
	ListVPCs(ctx context.Context, fabricID string, offset, limit int) ([]*VPCEntity, int, error)
	
	// Kubernetes CRD operations - MUST create/update real K8s resources
	SyncVPCToCRD(ctx context.Context, vpcID string) (*CRDSyncResult, error)
	GetVPCFromCRD(ctx context.Context, fabricID, name, namespace string) (*VPCEntity, error)
	DeleteVPCCRD(ctx context.Context, fabricID, name, namespace string) error
	
	// Validation operations - MUST check real data consistency
	ValidateVPCConsistency(ctx context.Context, vpcID string) (*ValidationResult, error)
}

// VPCEntity represents the domain entity that MUST be persisted
type VPCEntity struct {
	// Core identification - cannot be empty/hardcoded
	ID        string    `json:"id" db:"id"`
	FabricID  string    `json:"fabric_id" db:"fabric_id" validate:"required"`
	Name      string    `json:"name" db:"name" validate:"required,min=1,max=100"`
	Namespace string    `json:"namespace" db:"namespace" validate:"required"`
	
	// VPC-specific fields - must contain actual networking data
	VNI           int      `json:"vni" db:"vni" validate:"required,min=1000,max=9999"`
	IPv4Namespace string   `json:"ipv4_namespace" db:"ipv4_namespace" validate:"required"`
	Subnets       []string `json:"subnets" db:"subnets"`
	
	// Status tracking - must reflect real state
	Status         string             `json:"status" db:"status"`
	CRDStatus      string             `json:"crd_status" db:"crd_status"`
	LastSyncTime   *time.Time         `json:"last_sync_time" db:"last_sync_time"`
	SyncError      string             `json:"sync_error" db:"sync_error"`
	
	// Kubernetes metadata - must match actual CRD
	KubernetesUID  string             `json:"kubernetes_uid" db:"kubernetes_uid"`
	CRDGeneration  int64              `json:"crd_generation" db:"crd_generation"`
	Labels         map[string]string  `json:"labels" db:"labels"`
	Annotations    map[string]string  `json:"annotations" db:"annotations"`
	
	// Audit fields - must be populated on every operation
	Created      time.Time `json:"created" db:"created"`
	LastModified time.Time `json:"last_modified" db:"last_modified"`
	CreatedBy    string    `json:"created_by" db:"created_by"`
	ModifiedBy   string    `json:"modified_by" db:"modified_by"`
}

// CRDSyncResult contains real synchronization results - cannot be mocked
type CRDSyncResult struct {
	Success          bool      `json:"success"`
	KubernetesUID    string    `json:"kubernetes_uid"`
	Generation       int64     `json:"generation"`
	ResourceVersion  string    `json:"resource_version"`
	SyncedAt         time.Time `json:"synced_at"`
	Error            string    `json:"error,omitempty"`
	ValidationErrors []string  `json:"validation_errors,omitempty"`
}

// ValidationResult contains real validation results
type ValidationResult struct {
	Valid                bool      `json:"valid"`
	DatabaseExists       bool      `json:"database_exists"`
	CRDExists           bool      `json:"crd_exists"`
	DataConsistent      bool      `json:"data_consistent"`
	ValidationErrors    []string  `json:"validation_errors"`
	ValidatedAt         time.Time `json:"validated_at"`
}

// getVPCService returns the VPC service implementation
// This MUST return a real implementation, not a mock
func getVPCService(t *testing.T) VPCService {
	// This will fail until real service is implemented
	// DO NOT create a mock - tests must fail until real service exists
	service := GetRealVPCServiceImplementation()
	require.NotNil(t, service, "VPC service implementation does not exist - tests will fail until real service is implemented")
	return service
}

// getRealDatabase returns actual database connection for testing
func getRealDatabase(t *testing.T) *sql.DB {
	// Set test environment to ensure test database usage
	os.Setenv("FORGE_TEST_MODE", "true")
	
	db, err := database.NewDatabase()
	require.NoError(t, err, "Failed to connect to test database")
	
	// Run migrations to ensure schema exists
	err = database.RunMigrations(db)
	require.NoError(t, err, "Failed to run database migrations")
	
	return db
}

// TestVPCDatabasePersistenceReal validates REAL database persistence
func TestVPCDatabasePersistenceReal(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	
	TestDatabaseRequired(t)
	
	service := getVPCService(t)
	db := getRealDatabase(t)
	defer db.Close()
	
	ctx := context.Background()
	
	t.Run("CreateVPC_PersistsToRealDatabase", func(t *testing.T) {
		// Create VPC with real data that cannot be hardcoded
		vpcID := uuid.New().String()
		fabricID := "test-fabric-" + uuid.New().String()
		currentTime := time.Now()
		
		vpc := &VPCEntity{
			ID:            vpcID,
			FabricID:      fabricID,
			Name:          "test-vpc-" + uuid.New().String(),
			Namespace:     "test-ns-" + uuid.New().String(),
			VNI:           1000 + int(currentTime.Unix()%8999), // Dynamic VNI based on timestamp
			IPv4Namespace: "production-" + uuid.New().String(),
			Subnets:       []string{"10.0.1.0/24", "10.0.2.0/24"},
			Status:        "active",
			CreatedBy:     "integration-test",
			ModifiedBy:    "integration-test",
		}
		
		// Create VPC - this MUST persist to real database
		createdVPC, err := service.CreateVPC(ctx, vpc)
		require.NoError(t, err, "CreateVPC failed - service implementation missing or broken")
		require.NotNil(t, createdVPC, "CreateVPC returned nil - invalid implementation")
		
		// Verify VPC was actually persisted to database by direct DB query
		var dbID, dbName, dbNamespace string
		var dbVNI int
		var dbFabricID string
		var dbCreated time.Time
		
		query := `SELECT id, fabric_id, name, namespace, vni, created FROM vpcs WHERE id = $1`
		err = db.QueryRow(query, vpcID).Scan(&dbID, &dbFabricID, &dbName, &dbNamespace, &dbVNI, &dbCreated)
		require.NoError(t, err, "VPC not found in database - CreateVPC did not persist data")
		
		// Verify persisted data matches expected values (cannot be hardcoded)
		require.Equal(t, vpcID, dbID, "Database ID mismatch - data corruption or invalid persistence")
		require.Equal(t, fabricID, dbFabricID, "Database fabric ID mismatch")
		require.Equal(t, vpc.Name, dbName, "Database name mismatch")
		require.Equal(t, vpc.Namespace, dbNamespace, "Database namespace mismatch")
		require.Equal(t, vpc.VNI, dbVNI, "Database VNI mismatch")
		
		// Verify timestamp is recent (within 10 seconds) - cannot be hardcoded
		timeDiff := time.Since(dbCreated)
		require.True(t, timeDiff < 10*time.Second, "Database timestamp too old - data not freshly created: %v", timeDiff)
		
		t.Logf("✓ VPC successfully persisted to real database: ID=%s, VNI=%d, Created=%v", dbID, dbVNI, dbCreated)
	})
	
	t.Run("GetVPC_ReturnsRealDatabaseData", func(t *testing.T) {
		// First create a VPC with unique, non-hardcodable data
		vpcID := uuid.New().String()
		fabricID := "test-fabric-" + uuid.New().String()
		uniqueVNI := 2000 + int(time.Now().Unix()%7999)
		
		vpc := &VPCEntity{
			ID:            vpcID,
			FabricID:      fabricID,
			Name:          "retrieve-test-vpc-" + uuid.New().String(),
			Namespace:     "retrieve-test-ns-" + uuid.New().String(),
			VNI:           uniqueVNI,
			IPv4Namespace: "staging-" + uuid.New().String(),
			Status:        "active",
			CreatedBy:     "integration-test",
			ModifiedBy:    "integration-test",
		}
		
		// Create VPC first
		_, err := service.CreateVPC(ctx, vpc)
		require.NoError(t, err, "Failed to create VPC for retrieval test")
		
		// Now retrieve it - must return actual database data
		retrievedVPC, err := service.GetVPC(ctx, vpcID)
		require.NoError(t, err, "GetVPC failed - service implementation missing or broken")
		require.NotNil(t, retrievedVPC, "GetVPC returned nil - invalid implementation")
		
		// Verify retrieved data matches what was persisted (not hardcoded values)
		require.Equal(t, vpcID, retrievedVPC.ID, "Retrieved VPC ID mismatch")
		require.Equal(t, fabricID, retrievedVPC.FabricID, "Retrieved VPC fabric ID mismatch")
		require.Equal(t, vpc.Name, retrievedVPC.Name, "Retrieved VPC name mismatch")
		require.Equal(t, uniqueVNI, retrievedVPC.VNI, "Retrieved VPC VNI mismatch")
		
		// Cross-verify with direct database query to ensure service isn't returning hardcoded data
		var dbVNI int
		var dbName string
		err = db.QueryRow("SELECT name, vni FROM vpcs WHERE id = $1", vpcID).Scan(&dbName, &dbVNI)
		require.NoError(t, err, "Direct database query failed")
		require.Equal(t, dbName, retrievedVPC.Name, "Service returned different data than database")
		require.Equal(t, dbVNI, retrievedVPC.VNI, "Service returned different VNI than database")
		
		t.Logf("✓ VPC successfully retrieved from real database: Name=%s, VNI=%d", retrievedVPC.Name, retrievedVPC.VNI)
	})
	
	t.Run("UpdateVPC_ModifiesRealDatabaseState", func(t *testing.T) {
		// Create initial VPC
		vpcID := uuid.New().String()
		originalVNI := 3000 + int(time.Now().Unix()%6999)
		
		vpc := &VPCEntity{
			ID:            vpcID,
			FabricID:      "test-fabric-" + uuid.New().String(),
			Name:          "update-test-vpc-" + uuid.New().String(),
			Namespace:     "update-test-ns-" + uuid.New().String(),
			VNI:           originalVNI,
			IPv4Namespace: "development-" + uuid.New().String(),
			Status:        "active",
			CreatedBy:     "integration-test",
			ModifiedBy:    "integration-test",
		}
		
		_, err := service.CreateVPC(ctx, vpc)
		require.NoError(t, err, "Failed to create VPC for update test")
		
		// Update with new values that cannot be hardcoded
		newVNI := originalVNI + 1000
		newIPv4Namespace := "production-updated-" + uuid.New().String()
		
		vpc.VNI = newVNI
		vpc.IPv4Namespace = newIPv4Namespace
		vpc.ModifiedBy = "integration-test-updater"
		
		// Perform update
		updatedVPC, err := service.UpdateVPC(ctx, vpc)
		require.NoError(t, err, "UpdateVPC failed - service implementation missing or broken")
		require.NotNil(t, updatedVPC, "UpdateVPC returned nil")
		
		// Verify database was actually modified by direct query
		var dbVNI int
		var dbIPv4Namespace, dbModifiedBy string
		var dbLastModified time.Time
		
		query := `SELECT vni, ipv4_namespace, modified_by, last_modified FROM vpcs WHERE id = $1`
		err = db.QueryRow(query, vpcID).Scan(&dbVNI, &dbIPv4Namespace, &dbModifiedBy, &dbLastModified)
		require.NoError(t, err, "Updated VPC not found in database")
		
		// Verify changes were persisted
		require.Equal(t, newVNI, dbVNI, "Database VNI was not updated")
		require.Equal(t, newIPv4Namespace, dbIPv4Namespace, "Database IPv4 namespace was not updated")
		require.Equal(t, "integration-test-updater", dbModifiedBy, "Database modified_by was not updated")
		
		// Verify last_modified timestamp is recent
		timeSinceUpdate := time.Since(dbLastModified)
		require.True(t, timeSinceUpdate < 10*time.Second, "last_modified timestamp not updated: %v", timeSinceUpdate)
		
		t.Logf("✓ VPC successfully updated in real database: VNI %d -> %d, Modified at %v", originalVNI, newVNI, dbLastModified)
	})
	
	t.Run("DeleteVPC_RemovesFromRealDatabase", func(t *testing.T) {
		// Create VPC to delete
		vpcID := uuid.New().String()
		
		vpc := &VPCEntity{
			ID:            vpcID,
			FabricID:      "test-fabric-" + uuid.New().String(),
			Name:          "delete-test-vpc-" + uuid.New().String(),
			Namespace:     "delete-test-ns-" + uuid.New().String(),
			VNI:           4000 + int(time.Now().Unix()%5999),
			IPv4Namespace: "delete-test-" + uuid.New().String(),
			Status:        "active",
			CreatedBy:     "integration-test",
			ModifiedBy:    "integration-test",
		}
		
		_, err := service.CreateVPC(ctx, vpc)
		require.NoError(t, err, "Failed to create VPC for delete test")
		
		// Verify VPC exists in database before deletion
		var countBefore int
		err = db.QueryRow("SELECT COUNT(*) FROM vpcs WHERE id = $1", vpcID).Scan(&countBefore)
		require.NoError(t, err, "Failed to query VPC count before deletion")
		require.Equal(t, 1, countBefore, "VPC should exist before deletion")
		
		// Perform deletion
		err = service.DeleteVPC(ctx, vpcID)
		require.NoError(t, err, "DeleteVPC failed - service implementation missing or broken")
		
		// Verify VPC was actually removed from database
		var countAfter int
		err = db.QueryRow("SELECT COUNT(*) FROM vpcs WHERE id = $1", vpcID).Scan(&countAfter)
		require.NoError(t, err, "Failed to query VPC count after deletion")
		require.Equal(t, 0, countAfter, "VPC was not removed from database")
		
		t.Logf("✓ VPC successfully deleted from real database: ID=%s", vpcID)
	})
}

// TestKubernetesCRDSynchronizationReal validates REAL Kubernetes CRD operations
func TestKubernetesCRDSynchronizationReal(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	
	TestDatabaseRequired(t)
	
	if os.Getenv("FORGE_INTEGRATION_K8S_REQUIRED") != "true" {
		t.Skip("Kubernetes integration tests require FORGE_INTEGRATION_K8S_REQUIRED=true and accessible K8s cluster")
	}
	
	service := getVPCService(t)
	ctx := context.Background()
	
	t.Run("SyncVPCToCRD_CreatesRealKubernetesCRD", func(t *testing.T) {
		// Create VPC with data that requires real K8s CRD creation
		vpcID := uuid.New().String()
		fabricID := "k8s-test-fabric-" + uuid.New().String()
		uniqueTimestamp := time.Now().Unix()
		
		vpc := &VPCEntity{
			ID:            vpcID,
			FabricID:      fabricID,
			Name:          fmt.Sprintf("k8s-vpc-%d", uniqueTimestamp),
			Namespace:     fmt.Sprintf("k8s-ns-%d", uniqueTimestamp),
			VNI:           5000 + int(uniqueTimestamp%4999),
			IPv4Namespace: fmt.Sprintf("k8s-ipv4-%d", uniqueTimestamp),
			Status:        "active",
			CreatedBy:     "integration-test-k8s",
			ModifiedBy:    "integration-test-k8s",
		}
		
		// Create VPC in database first
		_, err := service.CreateVPC(ctx, vpc)
		require.NoError(t, err, "Failed to create VPC for K8s sync test")
		
		// Sync to Kubernetes CRD - this MUST create real K8s resource
		syncResult, err := service.SyncVPCToCRD(ctx, vpcID)
		require.NoError(t, err, "SyncVPCToCRD failed - Kubernetes integration not implemented")
		require.NotNil(t, syncResult, "SyncVPCToCRD returned nil result")
		require.True(t, syncResult.Success, "CRD sync failed: %s", syncResult.Error)
		
		// Verify real Kubernetes UID was returned (cannot be empty/hardcoded)
		require.NotEmpty(t, syncResult.KubernetesUID, "Kubernetes UID is empty - CRD not actually created")
		require.True(t, len(syncResult.KubernetesUID) > 10, "Kubernetes UID too short - likely hardcoded")
		
		// Verify generation is valid (must be > 0 for real K8s resources)
		require.True(t, syncResult.Generation > 0, "CRD generation must be > 0 for real Kubernetes resources")
		
		// Verify timestamp is recent
		timeSinceSync := time.Since(syncResult.SyncedAt)
		require.True(t, timeSinceSync < 30*time.Second, "Sync timestamp too old: %v", timeSinceSync)
		
		t.Logf("✓ VPC successfully synced to real Kubernetes CRD: UID=%s, Generation=%d", 
			syncResult.KubernetesUID, syncResult.Generation)
	})
	
	t.Run("GetVPCFromCRD_RetrievesRealKubernetesData", func(t *testing.T) {
		// This test must retrieve actual VPC data from real Kubernetes CRD
		// Cannot be satisfied with hardcoded or mocked data
		
		fabricID := "k8s-retrieval-fabric-" + uuid.New().String()
		vpcName := fmt.Sprintf("retrieval-vpc-%d", time.Now().Unix())
		namespace := fmt.Sprintf("retrieval-ns-%d", time.Now().Unix())
		
		// First create and sync a VPC to K8s
		vpcID := uuid.New().String()
		vpc := &VPCEntity{
			ID:            vpcID,
			FabricID:      fabricID,
			Name:          vpcName,
			Namespace:     namespace,
			VNI:           6000 + int(time.Now().Unix()%3999),
			IPv4Namespace: "k8s-retrieval-" + uuid.New().String(),
			Status:        "active",
			CreatedBy:     "integration-test-k8s",
			ModifiedBy:    "integration-test-k8s",
		}
		
		_, err := service.CreateVPC(ctx, vpc)
		require.NoError(t, err, "Failed to create VPC")
		
		syncResult, err := service.SyncVPCToCRD(ctx, vpcID)
		require.NoError(t, err, "Failed to sync VPC to CRD")
		require.True(t, syncResult.Success, "CRD sync failed")
		
		// Now retrieve VPC from real Kubernetes CRD
		retrievedVPC, err := service.GetVPCFromCRD(ctx, fabricID, vpcName, namespace)
		require.NoError(t, err, "GetVPCFromCRD failed - Kubernetes integration not implemented")
		require.NotNil(t, retrievedVPC, "GetVPCFromCRD returned nil")
		
		// Verify retrieved data matches what was synced (not hardcoded)
		require.Equal(t, vpcName, retrievedVPC.Name, "Retrieved VPC name mismatch")
		require.Equal(t, namespace, retrievedVPC.Namespace, "Retrieved VPC namespace mismatch")
		require.Equal(t, vpc.VNI, retrievedVPC.VNI, "Retrieved VPC VNI mismatch")
		
		// Verify Kubernetes-specific fields are populated from real CRD
		require.NotEmpty(t, retrievedVPC.KubernetesUID, "Kubernetes UID not populated from CRD")
		require.True(t, retrievedVPC.CRDGeneration > 0, "CRD generation not populated from real Kubernetes")
		require.NotNil(t, retrievedVPC.LastSyncTime, "Last sync time not populated")
		
		t.Logf("✓ VPC successfully retrieved from real Kubernetes CRD: Name=%s, UID=%s", 
			retrievedVPC.Name, retrievedVPC.KubernetesUID)
	})
	
	t.Run("DeleteVPCCRD_RemovesRealKubernetesResource", func(t *testing.T) {
		// Create and sync VPC to K8s first
		fabricID := "k8s-delete-fabric-" + uuid.New().String()
		vpcName := fmt.Sprintf("delete-vpc-%d", time.Now().Unix())
		namespace := fmt.Sprintf("delete-ns-%d", time.Now().Unix())
		
		vpcID := uuid.New().String()
		vpc := &VPCEntity{
			ID:            vpcID,
			FabricID:      fabricID,
			Name:          vpcName,
			Namespace:     namespace,
			VNI:           7000 + int(time.Now().Unix()%2999),
			IPv4Namespace: "k8s-delete-" + uuid.New().String(),
			Status:        "active",
			CreatedBy:     "integration-test-k8s",
			ModifiedBy:    "integration-test-k8s",
		}
		
		_, err := service.CreateVPC(ctx, vpc)
		require.NoError(t, err, "Failed to create VPC")
		
		syncResult, err := service.SyncVPCToCRD(ctx, vpcID)
		require.NoError(t, err, "Failed to sync VPC to CRD")
		require.True(t, syncResult.Success, "CRD sync failed")
		
		// Verify CRD exists before deletion
		retrievedVPC, err := service.GetVPCFromCRD(ctx, fabricID, vpcName, namespace)
		require.NoError(t, err, "CRD should exist before deletion")
		require.NotNil(t, retrievedVPC, "CRD should exist before deletion")
		
		// Delete the CRD from Kubernetes
		err = service.DeleteVPCCRD(ctx, fabricID, vpcName, namespace)
		require.NoError(t, err, "DeleteVPCCRD failed - Kubernetes integration not implemented")
		
		// Verify CRD no longer exists in Kubernetes
		// This should fail or return nil after deletion
		deletedVPC, err := service.GetVPCFromCRD(ctx, fabricID, vpcName, namespace)
		if err == nil {
			require.Nil(t, deletedVPC, "CRD still exists after deletion")
		} else {
			// Error is acceptable if it indicates resource not found
			require.Contains(t, err.Error(), "not found", 
				"Expected 'not found' error after CRD deletion, got: %v", err)
		}
		
		t.Logf("✓ VPC CRD successfully deleted from real Kubernetes: Name=%s, Namespace=%s", 
			vpcName, namespace)
	})
}

// TestVPCServiceValidationReal validates REAL data consistency checks
func TestVPCServiceValidationReal(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	
	TestDatabaseRequired(t)
	
	service := getVPCService(t)
	ctx := context.Background()
	
	t.Run("ValidateVPCConsistency_ChecksRealDataIntegrity", func(t *testing.T) {
		// Create VPC with specific data for consistency checking
		vpcID := uuid.New().String()
		fabricID := "validation-fabric-" + uuid.New().String()
		
		vpc := &VPCEntity{
			ID:            vpcID,
			FabricID:      fabricID,
			Name:          "validation-vpc-" + uuid.New().String(),
			Namespace:     "validation-ns-" + uuid.New().String(),
			VNI:           8000 + int(time.Now().Unix()%1999),
			IPv4Namespace: "validation-" + uuid.New().String(),
			Status:        "active",
			CreatedBy:     "integration-test-validation",
			ModifiedBy:    "integration-test-validation",
		}
		
		// Create VPC in database
		_, err := service.CreateVPC(ctx, vpc)
		require.NoError(t, err, "Failed to create VPC for validation test")
		
		// If K8s integration is available, sync to CRD
		if os.Getenv("FORGE_INTEGRATION_K8S_REQUIRED") == "true" {
			_, err = service.SyncVPCToCRD(ctx, vpcID)
			require.NoError(t, err, "Failed to sync VPC to CRD")
		}
		
		// Validate consistency - this MUST check real data sources
		validationResult, err := service.ValidateVPCConsistency(ctx, vpcID)
		require.NoError(t, err, "ValidateVPCConsistency failed - validation not implemented")
		require.NotNil(t, validationResult, "Validation result is nil")
		
		// Verify validation checks real database existence
		require.True(t, validationResult.DatabaseExists, "Database existence check failed")
		
		// Verify timestamp is recent (validation actually ran)
		timeSinceValidation := time.Since(validationResult.ValidatedAt)
		require.True(t, timeSinceValidation < 10*time.Second, 
			"Validation timestamp too old - validation may not have actually run: %v", timeSinceValidation)
		
		// Log validation results for debugging
		t.Logf("✓ VPC consistency validation completed:")
		t.Logf("  Database exists: %v", validationResult.DatabaseExists)
		t.Logf("  CRD exists: %v", validationResult.CRDExists)
		t.Logf("  Data consistent: %v", validationResult.DataConsistent)
		t.Logf("  Validation errors: %v", validationResult.ValidationErrors)
		t.Logf("  Validated at: %v", validationResult.ValidatedAt)
		
		// If validation found errors, log them but don't fail - they might be expected
		if len(validationResult.ValidationErrors) > 0 {
			t.Logf("Validation errors found: %v", validationResult.ValidationErrors)
		}
	})
}

// GetRealVPCServiceImplementation returns the actual VPC service implementation
// This function MUST return a real implementation that interacts with database and Kubernetes
// DO NOT create a mock implementation - tests must fail until real service exists
func GetRealVPCServiceImplementation() VPCService {
	// This will return nil until the actual VPC service is implemented
	// The tests WILL FAIL with this implementation
	// This is INTENTIONAL - tests must drive real implementation
	
	// TODO: Replace with actual service implementation:
	// return &RealVPCService{
	//     db: database connection,
	//     k8sClient: kubernetes client,
	//     logger: structured logger,
	// }
	
	return nil // Tests WILL FAIL until real service is implemented
}

// Integration test setup helpers

// setupIntegrationTestEnvironment prepares the test environment
func setupIntegrationTestEnvironment(t *testing.T) {
	// Set required environment variables for integration testing
	os.Setenv("FORGE_TEST_MODE", "true")
	os.Setenv("DB_NAME", "cnoc_test")
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "cnoc_test")
	os.Setenv("DB_PASSWORD", "cnoc_test")
}

// cleanupTestData removes test data after tests complete
func cleanupTestData(t *testing.T, db *sql.DB) {
	// Clean up test VPCs to avoid interference between tests
	_, err := db.Exec("DELETE FROM vpcs WHERE created_by LIKE 'integration-test%'")
	if err != nil {
		t.Logf("Warning: Failed to clean up test VPC data: %v", err)
	}
}

// TestIntegrationTestSuite runs the complete integration test suite
func TestIntegrationTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test suite in short mode")
	}
	
	// Setup test environment
	setupIntegrationTestEnvironment(t)
	
	// Verify prerequisites
	TestDatabaseRequired(t)
	
	// Run all integration tests
	t.Run("DatabasePersistence", TestVPCDatabasePersistenceReal)
	if os.Getenv("FORGE_INTEGRATION_K8S_REQUIRED") == "true" {
		t.Run("KubernetesCRDSync", TestKubernetesCRDSynchronizationReal)
	}
	t.Run("ServiceValidation", TestVPCServiceValidationReal)
	
	// Cleanup after all tests
	db := getRealDatabase(t)
	defer db.Close()
	cleanupTestData(t, db)
	
	t.Log("✓ All VPC service integration tests completed")
}