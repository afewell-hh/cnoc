package testing

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/api/rest"
	"github.com/hedgehog/cnoc/internal/application/services"
	"github.com/hedgehog/cnoc/internal/domain"
	"github.com/hedgehog/cnoc/internal/infrastructure/database"
	"github.com/hedgehog/cnoc/internal/infrastructure/persistence/postgresql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

// ComprehensiveIntegrationTestSuite tests the complete CNOC system
// This includes Fabric and CRD management with full API integration
// Part of ruv-swarm coordinated FORGE methodology testing
type ComprehensiveIntegrationTestSuite struct {
	suite.Suite
	db                *sql.DB
	fabricRepository  *postgresql.FabricRepository
	crdRepository     *postgresql.CRDRepository
	fabricService     *services.FabricService
	fabricController  *rest.FabricControllerEnhanced
	crdController     *rest.CRDController
	router            *mux.Router
	testFabricID      string
	testCRDID         string
}

// SetupSuite initializes the test environment
func (suite *ComprehensiveIntegrationTestSuite) SetupSuite() {
	// Initialize test database
	dbFactory := database.NewDatabaseFactory()
	config := database.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		Database: "cnoc_test",
		Username: "postgres",
		Password: "password",
		SSLMode:  "disable",
	}
	
	db, err := dbFactory.CreatePostgreSQLConnection(config)
	if err != nil {
		suite.T().Skipf("Skipping integration tests: cannot connect to test database: %v", err)
		return
	}
	suite.db = db

	// Initialize repositories
	suite.fabricRepository = postgresql.NewFabricRepository(db)
	suite.crdRepository = postgresql.NewCRDRepository(db)

	// Initialize services
	gitOpsService := services.NewMockGitOpsService()
	kubernetesService := services.NewMockKubernetesService()
	suite.fabricService = services.NewFabricService(suite.fabricRepository, gitOpsService, kubernetesService)

	// Initialize controllers
	suite.fabricController = rest.NewFabricControllerEnhanced(suite.fabricRepository)
	suite.crdController = rest.NewCRDController(suite.crdRepository)

	// Setup router
	suite.router = mux.NewRouter()
	suite.fabricController.RegisterFabricRoutes(suite.router)
	suite.crdController.RegisterCRDRoutes(suite.router)

	// Run database migrations
	suite.runMigrations()

	// Setup test data
	suite.setupTestData()
}

// TearDownSuite cleans up the test environment
func (suite *ComprehensiveIntegrationTestSuite) TearDownSuite() {
	if suite.db != nil {
		suite.cleanupTestData()
		suite.db.Close()
	}
}

// runMigrations runs database migrations for testing
func (suite *ComprehensiveIntegrationTestSuite) runMigrations() {
	// Create fabrics table
	fabricMigration := `
	CREATE TABLE IF NOT EXISTS fabrics (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(100) UNIQUE NOT NULL,
		description TEXT,
		status VARCHAR(20) NOT NULL DEFAULT 'planned',
		connection_status VARCHAR(20) NOT NULL DEFAULT 'unknown',
		sync_status VARCHAR(20) NOT NULL DEFAULT 'never_synced',
		kubernetes_server TEXT,
		git_repository TEXT,
		gitops_directory TEXT,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);`
	
	_, err := suite.db.Exec(fabricMigration)
	suite.Require().NoError(err, "Failed to create fabrics table")

	// Create CRD resources table
	crdMigration := `
	CREATE TABLE IF NOT EXISTS crd_resources (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		fabric_id UUID NOT NULL REFERENCES fabrics(id) ON DELETE CASCADE,
		name VARCHAR(255) NOT NULL,
		kind VARCHAR(100) NOT NULL,
		type VARCHAR(50) NOT NULL CHECK (type IN (
			'vpc', 'external', 'external-attachment', 'external-peering',
			'ipv4-namespace', 'vpc-attachment', 'vpc-peering',
			'connection', 'switch', 'server', 'switch-group', 'vlan-namespace'
		)),
		api_version VARCHAR(100) NOT NULL DEFAULT 'vpc.githedgehog.com/v1beta1',
		namespace VARCHAR(253) DEFAULT 'default',
		labels JSONB DEFAULT '{}',
		spec JSONB NOT NULL DEFAULT '{}',
		status JSONB DEFAULT '{}',
		crd_status VARCHAR(20) NOT NULL DEFAULT 'pending',
		validation_status VARCHAR(20) DEFAULT 'pending',
		error_message TEXT,
		git_file_path TEXT,
		git_commit_hash VARCHAR(40),
		last_synced_from VARCHAR(20) DEFAULT 'manual',
		last_sync_time TIMESTAMP DEFAULT NOW(),
		created TIMESTAMP DEFAULT NOW(),
		last_modified TIMESTAMP DEFAULT NOW(),
		created_by VARCHAR(100) DEFAULT 'test',
		modified_by VARCHAR(100) DEFAULT 'test',
		UNIQUE(fabric_id, name, type)
	);`
	
	_, err = suite.db.Exec(crdMigration)
	suite.Require().NoError(err, "Failed to create crd_resources table")
}

// setupTestData creates test data for integration tests
func (suite *ComprehensiveIntegrationTestSuite) setupTestData() {
	// Create test fabric
	testFabric := &domain.Fabric{
		Name:              "integration-test-fabric",
		Description:       "Test fabric for integration tests",
		Status:            domain.FabricStatusPlanned,
		ConnectionStatus:  domain.ConnectionStatusUnknown,
		SyncStatus:        domain.SyncStatusNeverSynced,
		KubernetesServer:  "https://test-k8s.example.com",
		GitRepository:     "https://github.com/test/fabric-config",
		GitOpsDirectory:   "test/fabric/",
	}

	err := suite.fabricRepository.Create(testFabric)
	suite.Require().NoError(err, "Failed to create test fabric")
	suite.testFabricID = testFabric.ID

	// Create test CRD
	testCRD := &domain.CRDResource{
		FabricID:         suite.testFabricID,
		Name:             "test-vpc",
		Kind:             "VPC",
		Type:             domain.CRDTypeVPC,
		APIVersion:       "vpc.githedgehog.com/v1beta1",
		Namespace:        "default",
		Labels:           map[string]string{"test": "integration"},
		Spec:             json.RawMessage(`{"vni": 1000, "ipv4Namespace": "default"}`),
		CRDStatus:        domain.CRDStatusPending,
		ValidationStatus: "pending",
		LastSyncedFrom:   "test",
		CreatedBy:        "integration-test",
		ModifiedBy:       "integration-test",
	}

	err = suite.crdRepository.CreateCRD(testCRD)
	suite.Require().NoError(err, "Failed to create test CRD")
	suite.testCRDID = testCRD.ID
}

// cleanupTestData removes test data after tests
func (suite *ComprehensiveIntegrationTestSuite) cleanupTestData() {
	suite.db.Exec("DELETE FROM crd_resources WHERE created_by = 'integration-test'")
	suite.db.Exec("DELETE FROM fabrics WHERE name LIKE '%test%'")
}

// TestFabricAPIIntegration tests the complete Fabric API functionality
func (suite *ComprehensiveIntegrationTestSuite) TestFabricAPIIntegration() {
	suite.T().Log("Testing complete Fabric API integration")

	// Test 1: List fabrics
	req := httptest.NewRequest("GET", "/api/v1/fabrics", nil)
	rr := httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "List fabrics should return 200 OK")

	var fabricList struct {
		Fabrics    []rest.FabricResponse `json:"fabrics"`
		TotalCount int                   `json:"total_count"`
	}
	err := json.Unmarshal(rr.Body.Bytes(), &fabricList)
	suite.NoError(err, "Should be able to parse fabric list response")
	suite.Greater(fabricList.TotalCount, 0, "Should have at least one fabric")

	// Test 2: Get specific fabric
	req = httptest.NewRequest("GET", "/api/v1/fabrics/"+suite.testFabricID, nil)
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Get fabric should return 200 OK")

	var fabric rest.FabricResponse
	err = json.Unmarshal(rr.Body.Bytes(), &fabric)
	suite.NoError(err, "Should be able to parse fabric response")
	suite.Equal("integration-test-fabric", fabric.Name, "Should return correct fabric name")

	// Test 3: Update fabric
	updateData := rest.CreateFabricRequest{
		Name:        "integration-test-fabric-updated",
		Description: "Updated test fabric",
		Status:      string(domain.FabricStatusActive),
	}

	updateJSON, _ := json.Marshal(updateData)
	req = httptest.NewRequest("PUT", "/api/v1/fabrics/"+suite.testFabricID, bytes.NewBuffer(updateJSON))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Update fabric should return 200 OK")

	// Test 4: Test fabric connection
	req = httptest.NewRequest("POST", "/api/v1/fabrics/"+suite.testFabricID+"/test", bytes.NewBuffer([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Test fabric connection should return 200 OK")
}

// TestCRDAPIIntegration tests the complete CRD API functionality
func (suite *ComprehensiveIntegrationTestSuite) TestCRDAPIIntegration() {
	suite.T().Log("Testing complete CRD API integration")

	// Test 1: List CRDs for fabric
	req := httptest.NewRequest("GET", "/api/v1/fabrics/"+suite.testFabricID+"/crds", nil)
	rr := httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "List CRDs should return 200 OK")

	var crdList rest.CRDListResponse
	err := json.Unmarshal(rr.Body.Bytes(), &crdList)
	suite.NoError(err, "Should be able to parse CRD list response")
	suite.Greater(crdList.TotalCount, 0, "Should have at least one CRD")

	// Test 2: Get specific CRD
	req = httptest.NewRequest("GET", "/api/v1/fabrics/"+suite.testFabricID+"/crds/"+suite.testCRDID, nil)
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Get CRD should return 200 OK")

	var crd rest.CRDResponse
	err = json.Unmarshal(rr.Body.Bytes(), &crd)
	suite.NoError(err, "Should be able to parse CRD response")
	suite.Equal("test-vpc", crd.Name, "Should return correct CRD name")
	suite.Equal("vpc", crd.Type, "Should return correct CRD type")

	// Test 3: Create new CRD
	newCRDData := rest.CreateCRDRequest{
		Name: "test-connection",
		Kind: "Connection",
		Type: "connection",
		Spec: map[string]interface{}{
			"switch": "switch-01",
			"port":   "GigEthernet1/0/1",
			"server": "server-01",
		},
	}

	crdJSON, _ := json.Marshal(newCRDData)
	req = httptest.NewRequest("POST", "/api/v1/fabrics/"+suite.testFabricID+"/crds", bytes.NewBuffer(crdJSON))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusCreated, rr.Code, "Create CRD should return 201 Created")

	var createdCRD rest.CRDResponse
	err = json.Unmarshal(rr.Body.Bytes(), &createdCRD)
	suite.NoError(err, "Should be able to parse created CRD response")
	suite.Equal("test-connection", createdCRD.Name, "Should return correct CRD name")

	// Test 4: Update CRD
	updateCRDData := rest.CreateCRDRequest{
		Name: "test-vpc-updated",
		Spec: map[string]interface{}{
			"vni":            2000,
			"ipv4Namespace":  "updated",
			"description":    "Updated test VPC",
		},
	}

	updateJSON, _ := json.Marshal(updateCRDData)
	req = httptest.NewRequest("PUT", "/api/v1/fabrics/"+suite.testFabricID+"/crds/"+suite.testCRDID, bytes.NewBuffer(updateJSON))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Update CRD should return 200 OK")

	// Test 5: Validate CRD
	req = httptest.NewRequest("POST", "/api/v1/fabrics/"+suite.testFabricID+"/crds/"+suite.testCRDID+"/validate", bytes.NewBuffer([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Validate CRD should return 200 OK")

	var validationResult map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &validationResult)
	suite.NoError(err, "Should be able to parse validation response")
	suite.Equal(true, validationResult["valid"], "CRD should be valid")

	// Test 6: Get CRD summary
	req = httptest.NewRequest("GET", "/api/v1/fabrics/"+suite.testFabricID+"/crds/summary", nil)
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Get CRD summary should return 200 OK")

	var summary map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &summary)
	suite.NoError(err, "Should be able to parse summary response")
	suite.Greater(summary["total_crds"].(float64), 0.0, "Should have at least one CRD in summary")
}

// TestCRDTypeSpecificEndpoints tests all 12 HNP CRD types
func (suite *ComprehensiveIntegrationTestSuite) TestCRDTypeSpecificEndpoints() {
	suite.T().Log("Testing type-specific CRD endpoints for all 12 HNP types")

	crdTypes := []string{
		"vpcs", "externals", "external-attachments", "external-peerings",
		"ipv4-namespaces", "vpc-attachments", "vpc-peerings",
		"connections", "switches", "servers", "switch-groups", "vlan-namespaces",
	}

	for _, crdType := range crdTypes {
		suite.T().Run(fmt.Sprintf("TestCRDType_%s", crdType), func(t *testing.T) {
			// Test listing CRDs of specific type
			req := httptest.NewRequest("GET", "/api/v1/crds/"+crdType, nil)
			rr := httptest.NewRecorder()
			suite.router.ServeHTTP(rr, req)

			assert.Equal(t, http.StatusOK, rr.Code, "Should be able to list CRDs of type %s", crdType)

			var crdList rest.CRDListResponse
			err := json.Unmarshal(rr.Body.Bytes(), &crdList)
			assert.NoError(t, err, "Should be able to parse CRD list for type %s", crdType)
		})
	}
}

// TestCRDMetadataEndpoint tests the CRD metadata endpoint
func (suite *ComprehensiveIntegrationTestSuite) TestCRDMetadataEndpoint() {
	suite.T().Log("Testing CRD metadata endpoint")

	req := httptest.NewRequest("GET", "/api/v1/crds/metadata", nil)
	rr := httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Get CRD metadata should return 200 OK")

	var metadata map[string]interface{}
	err := json.Unmarshal(rr.Body.Bytes(), &metadata)
	suite.NoError(err, "Should be able to parse metadata response")

	suite.Equal(float64(12), metadata["total_types"], "Should report 12 total CRD types")

	categories := metadata["categories"].(map[string]interface{})
	suite.Contains(categories, "vpc-api", "Should contain vpc-api category")
	suite.Contains(categories, "wiring-api", "Should contain wiring-api category")

	vpcTypes := categories["vpc-api"].([]interface{})
	suite.Len(vpcTypes, 7, "VPC API should have 7 types")

	wiringTypes := categories["wiring-api"].([]interface{})
	suite.Len(wiringTypes, 5, "Wiring API should have 5 types")
}

// TestErrorHandling tests error handling across the API
func (suite *ComprehensiveIntegrationTestSuite) TestErrorHandling() {
	suite.T().Log("Testing API error handling")

	// Test 1: Get non-existent fabric
	req := httptest.NewRequest("GET", "/api/v1/fabrics/non-existent-id", nil)
	rr := httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusNotFound, rr.Code, "Should return 404 for non-existent fabric")

	// Test 2: Get non-existent CRD
	req = httptest.NewRequest("GET", "/api/v1/fabrics/"+suite.testFabricID+"/crds/non-existent-id", nil)
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusNotFound, rr.Code, "Should return 404 for non-existent CRD")

	// Test 3: Create CRD with invalid JSON
	invalidJSON := `{"name": "test", "invalid": json}`
	req = httptest.NewRequest("POST", "/api/v1/fabrics/"+suite.testFabricID+"/crds", bytes.NewBufferString(invalidJSON))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusBadRequest, rr.Code, "Should return 400 for invalid JSON")

	// Test 4: Create CRD with missing required fields
	incompleteData := rest.CreateCRDRequest{
		Name: "incomplete-crd",
		// Missing Kind and Type
	}

	incompleteJSON, _ := json.Marshal(incompleteData)
	req = httptest.NewRequest("POST", "/api/v1/fabrics/"+suite.testFabricID+"/crds", bytes.NewBuffer(incompleteJSON))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusBadRequest, rr.Code, "Should return 400 for missing required fields")
}

// TestPerformanceRequirements tests that API responses meet performance requirements
func (suite *ComprehensiveIntegrationTestSuite) TestPerformanceRequirements() {
	suite.T().Log("Testing API performance requirements (<200ms)")

	testCases := []struct {
		name   string
		method string
		url    string
	}{
		{"List Fabrics", "GET", "/api/v1/fabrics"},
		{"Get Fabric", "GET", "/api/v1/fabrics/" + suite.testFabricID},
		{"List CRDs", "GET", "/api/v1/fabrics/" + suite.testFabricID + "/crds"},
		{"Get CRD", "GET", "/api/v1/fabrics/" + suite.testFabricID + "/crds/" + suite.testCRDID},
		{"CRD Metadata", "GET", "/api/v1/crds/metadata"},
		{"CRD Summary", "GET", "/api/v1/fabrics/" + suite.testFabricID + "/crds/summary"},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			start := time.Now()

			req := httptest.NewRequest(tc.method, tc.url, nil)
			rr := httptest.NewRecorder()
			suite.router.ServeHTTP(rr, req)

			duration := time.Since(start)

			assert.Equal(t, http.StatusOK, rr.Code, "Request should succeed")
			assert.Less(t, duration, 200*time.Millisecond, "Response time should be under 200ms for %s", tc.name)

			t.Logf("%s completed in %v", tc.name, duration)
		})
	}
}

// TestConcurrentOperations tests concurrent API operations
func (suite *ComprehensiveIntegrationTestSuite) TestConcurrentOperations() {
	suite.T().Log("Testing concurrent API operations")

	const concurrentRequests = 10
	done := make(chan bool, concurrentRequests)
	errors := make(chan error, concurrentRequests)

	// Launch concurrent requests
	for i := 0; i < concurrentRequests; i++ {
		go func(id int) {
			defer func() { done <- true }()

			// Each goroutine makes multiple API calls
			endpoints := []string{
				"/api/v1/fabrics",
				"/api/v1/fabrics/" + suite.testFabricID,
				"/api/v1/fabrics/" + suite.testFabricID + "/crds",
				"/api/v1/crds/metadata",
			}

			for _, endpoint := range endpoints {
				req := httptest.NewRequest("GET", endpoint, nil)
				rr := httptest.NewRecorder()
				suite.router.ServeHTTP(rr, req)

				if rr.Code != http.StatusOK {
					errors <- fmt.Errorf("goroutine %d: endpoint %s returned %d", id, endpoint, rr.Code)
					return
				}
			}
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < concurrentRequests; i++ {
		select {
		case <-done:
			// Goroutine completed successfully
		case err := <-errors:
			suite.Fail(fmt.Sprintf("Concurrent operation failed: %v", err))
		case <-time.After(10 * time.Second):
			suite.Fail("Concurrent operations timed out")
		}
	}
}

// TestDataConsistency tests data consistency across operations
func (suite *ComprehensiveIntegrationTestSuite) TestDataConsistency() {
	suite.T().Log("Testing data consistency across operations")

	// Create a CRD and verify it appears in all relevant endpoints
	newCRDData := rest.CreateCRDRequest{
		Name: "consistency-test-vpc",
		Kind: "VPC",
		Type: "vpc",
		Spec: map[string]interface{}{
			"vni":           3000,
			"ipv4Namespace": "consistency-test",
		},
	}

	crdJSON, _ := json.Marshal(newCRDData)
	req := httptest.NewRequest("POST", "/api/v1/fabrics/"+suite.testFabricID+"/crds", bytes.NewBuffer(crdJSON))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusCreated, rr.Code, "Should create CRD successfully")

	var createdCRD rest.CRDResponse
	err := json.Unmarshal(rr.Body.Bytes(), &createdCRD)
	suite.NoError(err, "Should parse created CRD response")

	// Verify the CRD appears in fabric CRD list
	req = httptest.NewRequest("GET", "/api/v1/fabrics/"+suite.testFabricID+"/crds", nil)
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Should list fabric CRDs")

	var crdList rest.CRDListResponse
	err = json.Unmarshal(rr.Body.Bytes(), &crdList)
	suite.NoError(err, "Should parse CRD list")

	found := false
	for _, crd := range crdList.CRDs {
		if crd.ID == createdCRD.ID {
			found = true
			suite.Equal("consistency-test-vpc", crd.Name, "CRD name should match")
			suite.Equal("vpc", crd.Type, "CRD type should match")
			break
		}
	}
	suite.True(found, "Created CRD should appear in fabric CRD list")

	// Verify the CRD appears in type-specific endpoint
	req = httptest.NewRequest("GET", "/api/v1/crds/vpcs", nil)
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Should list VPC type CRDs")

	err = json.Unmarshal(rr.Body.Bytes(), &crdList)
	suite.NoError(err, "Should parse VPC CRD list")

	found = false
	for _, crd := range crdList.CRDs {
		if crd.ID == createdCRD.ID {
			found = true
			break
		}
	}
	suite.True(found, "Created CRD should appear in VPC type list")

	// Update the CRD and verify changes are reflected
	updateData := rest.CreateCRDRequest{
		Name: "consistency-test-vpc-updated",
		Spec: map[string]interface{}{
			"vni":           3001,
			"ipv4Namespace": "consistency-test-updated",
		},
	}

	updateJSON, _ := json.Marshal(updateData)
	req = httptest.NewRequest("PUT", "/api/v1/fabrics/"+suite.testFabricID+"/crds/"+createdCRD.ID, bytes.NewBuffer(updateJSON))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Should update CRD successfully")

	// Verify updated data appears consistently
	req = httptest.NewRequest("GET", "/api/v1/fabrics/"+suite.testFabricID+"/crds/"+createdCRD.ID, nil)
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)

	suite.Equal(http.StatusOK, rr.Code, "Should get updated CRD")

	var updatedCRD rest.CRDResponse
	err = json.Unmarshal(rr.Body.Bytes(), &updatedCRD)
	suite.NoError(err, "Should parse updated CRD")
	suite.Equal("consistency-test-vpc-updated", updatedCRD.Name, "Updated name should be reflected")

	// Clean up
	req = httptest.NewRequest("DELETE", "/api/v1/fabrics/"+suite.testFabricID+"/crds/"+createdCRD.ID, nil)
	rr = httptest.NewRecorder()
	suite.router.ServeHTTP(rr, req)
	suite.Equal(http.StatusNoContent, rr.Code, "Should delete CRD successfully")
}

// TestComprehensiveIntegrationTestSuite runs the integration test suite
func TestComprehensiveIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(ComprehensiveIntegrationTestSuite))
}

// Benchmark tests for performance validation
func BenchmarkFabricAPIPerformance(b *testing.B) {
	// This benchmark would be run separately to validate performance requirements
	// Implementation would mirror the main test setup but focus on performance metrics
	b.Skip("Benchmark tests require separate performance environment")
}

func BenchmarkCRDAPIPerformance(b *testing.B) {
	// This benchmark would validate CRD API performance
	b.Skip("Benchmark tests require separate performance environment")
}