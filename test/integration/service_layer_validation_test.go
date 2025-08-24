package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// TestServiceLayerValidation detects whether system uses mock or database services
// FORGE TDD: RED PHASE - These tests MUST FAIL to prove current service layer mismatch
func TestServiceLayerValidation(t *testing.T) {
	serverURL := "http://localhost:9000"
	
	t.Run("DetectMockVsDatabaseServices", func(t *testing.T) {
		// FORGE Evidence: Test that determines if system uses real vs mock services
		fabricName := fmt.Sprintf("service-test-%d", time.Now().Unix())
		
		// Step 1: Create fabric via API
		fabricPayload := map[string]interface{}{
			"name":        fabricName,
			"description": "FORGE TDD service layer detection test",
			"location":    "test-datacenter",
		}
		
		payloadBytes, err := json.Marshal(fabricPayload)
		require.NoError(t, err, "Failed to marshal fabric payload")
		
		createResp, err := http.Post(
			fmt.Sprintf("%s/api/fabrics", serverURL),
			"application/json",
			bytes.NewBuffer(payloadBytes),
		)
		require.NoError(t, err, "Failed to create fabric")
		require.Equal(t, http.StatusCreated, createResp.StatusCode)
		createResp.Body.Close()
		
		// Step 2: Check if data exists in PostgreSQL database directly
		db, err := sql.Open("postgres", 
			"host=localhost port=5432 user=cnoc dbname=cnoc_db password=cnoc_password sslmode=disable")
		if err != nil {
			t.Skip("PostgreSQL not available - skipping database validation test")
			return
		}
		defer db.Close()
		
		// Test database connection
		err = db.Ping()
		if err != nil {
			t.Skip("PostgreSQL connection failed - skipping database validation test")
			return
		}
		
		// Step 3: Query fabrics table directly from PostgreSQL
		var fabricCount int
		err = db.QueryRow("SELECT COUNT(*) FROM fabrics WHERE name = $1", fabricName).Scan(&fabricCount)
		
		// FORGE EVIDENCE: This test MUST FAIL if system uses mock services
		// Mock services don't write to PostgreSQL, so count will be 0
		require.NoError(t, err, "Failed to query fabrics table")
		require.Equal(t, 1, fabricCount,
			"FORGE TDD FAILURE: Fabric '%s' should exist in PostgreSQL database. "+
				"Found count: %d. CURRENT ISSUE: System uses web.NewServiceFactory() (mock services) "+
				"instead of database.NewServiceFactory() (PostgreSQL persistence)",
			fabricName, fabricCount)
	})
	
	t.Run("ValidatePostgreSQLConnectionActive", func(t *testing.T) {
		// FORGE Evidence: Test that validates PostgreSQL connection is active in service layer
		
		// Step 1: Try to connect to PostgreSQL directly
		db, err := sql.Open("postgres", 
			"host=localhost port=5432 user=cnoc dbname=cnoc_db password=cnoc_password sslmode=disable")
		if err != nil {
			t.Skip("PostgreSQL not available - skipping connection validation test")
			return
		}
		defer db.Close()
		
		err = db.Ping()
		if err != nil {
			t.Skip("PostgreSQL connection failed - skipping connection validation test")
			return
		}
		
		// Step 2: Check if CNOC tables exist (they should if database services are used)
		tableQueries := []struct {
			table    string
			expected bool
		}{
			{"fabrics", true},
			{"repositories", true},
			{"crds", true},
			{"sync_history", true},
		}
		
		for _, tq := range tableQueries {
			var exists bool
			query := `SELECT EXISTS (
				SELECT FROM information_schema.tables 
				WHERE table_schema = 'public' AND table_name = $1
			)`
			err = db.QueryRow(query, tq.table).Scan(&exists)
			require.NoError(t, err, "Failed to check table existence: %s", tq.table)
			
			if tq.expected {
				require.True(t, exists, "Table '%s' should exist in PostgreSQL if database services are used", tq.table)
			}
		}
		
		// Step 3: Check if any CNOC data exists in database tables
		var totalRecords int
		
		// Count records across all main tables
		countQueries := []string{
			"SELECT COUNT(*) FROM fabrics",
			"SELECT COUNT(*) FROM repositories", 
			"SELECT COUNT(*) FROM crds",
		}
		
		for _, query := range countQueries {
			var count int
			err = db.QueryRow(query).Scan(&count)
			require.NoError(t, err, "Failed to count records: %s", query)
			totalRecords += count
		}
		
		// Step 4: Create some test data via API to see if it appears in database
		testData := []struct {
			endpoint string
			payload  map[string]interface{}
		}{
			{
				endpoint: "/api/fabrics",
				payload: map[string]interface{}{
					"name":        fmt.Sprintf("db-test-%d", time.Now().Unix()),
					"description": "Database service validation test",
					"location":    "test-location",
				},
			},
			{
				endpoint: "/api/repositories",
				payload: map[string]interface{}{
					"name":        fmt.Sprintf("db-repo-%d", time.Now().Unix()),
					"url":         "https://github.com/test/db-test.git",
					"branch":      "main",
					"description": "Database persistence test repository",
				},
			},
		}
		
		initialTotalRecords := totalRecords
		
		for _, td := range testData {
			payloadBytes, err := json.Marshal(td.payload)
			require.NoError(t, err, "Failed to marshal test payload")
			
			resp, err := http.Post(
				fmt.Sprintf("%s%s", serverURL, td.endpoint),
				"application/json",
				bytes.NewBuffer(payloadBytes),
			)
			require.NoError(t, err, "Failed to create test data")
			require.Equal(t, http.StatusCreated, resp.StatusCode)
			resp.Body.Close()
		}
		
		// Wait for data to be persisted
		time.Sleep(1 * time.Second)
		
		// Step 5: Re-count database records
		var newTotalRecords int
		for _, query := range countQueries {
			var count int
			err = db.QueryRow(query).Scan(&count)
			require.NoError(t, err, "Failed to count records after API calls: %s", query)
			newTotalRecords += count
		}
		
		// FORGE EVIDENCE: This test MUST FAIL if mock services are used
		// Mock services don't write to database, so record counts won't change
		require.Greater(t, newTotalRecords, initialTotalRecords,
			"FORGE TDD FAILURE: Database record count should increase after API calls. "+
				"Before: %d, After: %d. CURRENT ISSUE: System uses mock services that don't persist to PostgreSQL",
			initialTotalRecords, newTotalRecords)
	})
	
	t.Run("ValidateDataSurvivesServiceRestart", func(t *testing.T) {
		// FORGE Evidence: Test that verifies data survives service restarts (database vs memory)
		testName := fmt.Sprintf("restart-test-%d", time.Now().Unix())
		
		// Step 1: Create test fabric
		fabricPayload := map[string]interface{}{
			"name":        testName,
			"description": "FORGE TDD restart persistence test",
			"location":    "restart-test-location",
		}
		
		payloadBytes, err := json.Marshal(fabricPayload)
		require.NoError(t, err, "Failed to marshal restart test fabric payload")
		
		createResp, err := http.Post(
			fmt.Sprintf("%s/api/fabrics", serverURL),
			"application/json",
			bytes.NewBuffer(payloadBytes),
		)
		require.NoError(t, err, "Failed to create restart test fabric")
		require.Equal(t, http.StatusCreated, createResp.StatusCode)
		createResp.Body.Close()
		
		// Step 2: Verify fabric exists via API
		getResp, err := http.Get(fmt.Sprintf("%s/api/fabrics", serverURL))
		require.NoError(t, err, "Failed to get fabrics before restart")
		require.Equal(t, http.StatusOK, getResp.StatusCode)
		
		var fabricsBefore []map[string]interface{}
		err = json.NewDecoder(getResp.Body).Decode(&fabricsBefore)
		require.NoError(t, err, "Failed to decode fabrics before restart")
		getResp.Body.Close()
		
		fabricExistsBefore := false
		for _, fabric := range fabricsBefore {
			if fabric["name"] == testName {
				fabricExistsBefore = true
				break
			}
		}
		require.True(t, fabricExistsBefore, "Fabric should exist before restart")
		
		// Step 3: Check PostgreSQL directly before restart
		db, err := sql.Open("postgres", 
			"host=localhost port=5432 user=cnoc dbname=cnoc_db password=cnoc_password sslmode=disable")
		if err != nil {
			t.Skip("PostgreSQL not available - skipping restart persistence test")
			return
		}
		defer db.Close()
		
		err = db.Ping()
		if err != nil {
			t.Skip("PostgreSQL connection failed - skipping restart persistence test")
			return
		}
		
		var dbCountBefore int
		err = db.QueryRow("SELECT COUNT(*) FROM fabrics WHERE name = $1", testName).Scan(&dbCountBefore)
		require.NoError(t, err, "Failed to count fabrics in database before restart")
		
		// Step 4: Restart CNOC server
		t.Log("Restarting CNOC server to test data persistence...")
		err = restartCNOCServer()
		require.NoError(t, err, "Failed to restart CNOC server")
		time.Sleep(3 * time.Second)
		
		// Step 5: Check PostgreSQL directly after restart
		var dbCountAfter int
		err = db.QueryRow("SELECT COUNT(*) FROM fabrics WHERE name = $1", testName).Scan(&dbCountAfter)
		require.NoError(t, err, "Failed to count fabrics in database after restart")
		
		// Step 6: Verify fabric exists via API after restart
		getAfterResp, err := http.Get(fmt.Sprintf("%s/api/fabrics", serverURL))
		require.NoError(t, err, "Failed to get fabrics after restart")
		require.Equal(t, http.StatusOK, getAfterResp.StatusCode)
		
		var fabricsAfter []map[string]interface{}
		err = json.NewDecoder(getAfterResp.Body).Decode(&fabricsAfter)
		require.NoError(t, err, "Failed to decode fabrics after restart")
		getAfterResp.Body.Close()
		
		fabricExistsAfter := false
		for _, fabric := range fabricsAfter {
			if fabric["name"] == testName {
				fabricExistsAfter = true
				break
			}
		}
		
		// FORGE EVIDENCE: These tests MUST FAIL with mock services
		// Mock services: dbCountBefore = 0, dbCountAfter = 0, fabricExistsAfter = false
		// Database services: dbCountBefore = 1, dbCountAfter = 1, fabricExistsAfter = true
		
		require.Equal(t, dbCountBefore, dbCountAfter,
			"FORGE TDD FAILURE: Database fabric count should remain consistent across restart. "+
				"Before: %d, After: %d. CURRENT ISSUE: Mock services don't write to database",
			dbCountBefore, dbCountAfter)
		
		require.True(t, fabricExistsAfter,
			"FORGE TDD FAILURE: Fabric should exist in API after restart. "+
				"CURRENT ISSUE: Mock services lose all data on restart")
		
		// Additional validation: If database services are properly used, both should be > 0
		require.Greater(t, dbCountAfter, 0,
			"FORGE TDD FAILURE: Fabric should exist in PostgreSQL database. "+
				"Database count: %d. ROOT CAUSE: System uses web.NewServiceFactory() (mock) "+
				"instead of database.NewServiceFactory() (PostgreSQL persistence)",
			dbCountAfter)
	})
	
	t.Run("ServiceFactoryArchitectureValidation", func(t *testing.T) {
		// FORGE Evidence: Validate service factory architecture through behavioral testing
		
		// Step 1: Create multiple types of resources to test service layer consistency
		testResources := []struct {
			resourceType string
			endpoint     string
			payload      map[string]interface{}
		}{
			{
				resourceType: "fabric",
				endpoint:     "/api/fabrics",
				payload: map[string]interface{}{
					"name":        fmt.Sprintf("factory-test-fabric-%d", time.Now().Unix()),
					"description": "Service factory validation test",
					"location":    "factory-test",
				},
			},
			{
				resourceType: "repository",
				endpoint:     "/api/repositories",
				payload: map[string]interface{}{
					"name":        fmt.Sprintf("factory-test-repo-%d", time.Now().Unix()),
					"url":         "https://github.com/test/factory-test.git",
					"branch":      "main",
					"description": "Service factory validation repository",
				},
			},
		}
		
		resourceCounts := make(map[string]int)
		
		// Step 2: Create resources and track counts
		for _, resource := range testResources {
			payloadBytes, err := json.Marshal(resource.payload)
			require.NoError(t, err, "Failed to marshal %s payload", resource.resourceType)
			
			createResp, err := http.Post(
				fmt.Sprintf("%s%s", serverURL, resource.endpoint),
				"application/json",
				bytes.NewBuffer(payloadBytes),
			)
			require.NoError(t, err, "Failed to create %s", resource.resourceType)
			require.Equal(t, http.StatusCreated, createResp.StatusCode)
			createResp.Body.Close()
			
			// Get count of this resource type
			listResp, err := http.Get(fmt.Sprintf("%s%s", serverURL, resource.endpoint))
			require.NoError(t, err, "Failed to list %s", resource.resourceType)
			require.Equal(t, http.StatusOK, listResp.StatusCode)
			
			var items []map[string]interface{}
			err = json.NewDecoder(listResp.Body).Decode(&items)
			require.NoError(t, err, "Failed to decode %s list", resource.resourceType)
			listResp.Body.Close()
			
			resourceCounts[resource.resourceType] = len(items)
		}
		
		// Step 3: Restart server to test service layer behavior
		err := restartCNOCServer()
		require.NoError(t, err, "Failed to restart CNOC server")
		time.Sleep(3 * time.Second)
		
		// Step 4: Check resource counts after restart
		for _, resource := range testResources {
			listResp, err := http.Get(fmt.Sprintf("%s%s", serverURL, resource.endpoint))
			require.NoError(t, err, "Failed to list %s after restart", resource.resourceType)
			require.Equal(t, http.StatusOK, listResp.StatusCode)
			
			var items []map[string]interface{}
			err = json.NewDecoder(listResp.Body).Decode(&items)
			require.NoError(t, err, "Failed to decode %s list after restart", resource.resourceType)
			listResp.Body.Close()
			
			countAfterRestart := len(items)
			countBeforeRestart := resourceCounts[resource.resourceType]
			
			// FORGE EVIDENCE: This test MUST FAIL with mock services
			// Mock services reset to empty state on restart
			require.Equal(t, countBeforeRestart, countAfterRestart,
				"FORGE TDD FAILURE: %s count should persist across restart. "+
					"Before: %d, After: %d. ROOT CAUSE ANALYSIS:\n"+
					"- Current: web.NewServiceFactory() creates mock/memory services\n"+
					"- Required: database.NewServiceFactory() creates PostgreSQL services\n"+
					"- Impact: All data lost on service restart\n"+
					"- Location: main.go service factory initialization",
				resource.resourceType, countBeforeRestart, countAfterRestart)
		}
	})
}

// Helper function to restart CNOC server for testing
func restartCNOCServer() error {
	// Find CNOC server process
	findCmd := exec.Command("pgrep", "-f", "cnoc-server")
	output, err := findCmd.Output()
	if err != nil {
		return fmt.Errorf("failed to find CNOC server process: %v", err)
	}
	
	if len(output) > 0 {
		// Kill existing process
		killCmd := exec.Command("pkill", "-f", "cnoc-server")
		err = killCmd.Run()
		if err != nil {
			return fmt.Errorf("failed to kill CNOC server: %v", err)
		}
		
		// Wait for process to terminate
		time.Sleep(2 * time.Second)
	}
	
	// Start new server process in background
	startCmd := exec.Command("./cnoc-server")
	startCmd.Dir = "/home/ubuntu/cc/cnoc"
	startCmd.Env = append(os.Environ(), "PORT=9000")
	
	err = startCmd.Start()
	if err != nil {
		return fmt.Errorf("failed to start CNOC server: %v", err)
	}
	
	// Wait for server to be ready
	time.Sleep(2 * time.Second)
	
	return nil
}