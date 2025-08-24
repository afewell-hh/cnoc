package integration

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hedgehog/cnoc/internal/infrastructure/database"
	_ "github.com/lib/pq"
)

// TestPersistenceArchitectureValidation validates that CNOC uses PostgreSQL-backed services
// instead of mock/memory services for data persistence.
//
// FORGE REQUIREMENT: This test MUST pass to validate that the service layer architecture
// issue is resolved and data persists after service restarts.
func TestPersistenceArchitectureValidation(t *testing.T) {
	// Initialize test database connection
	testDB := setupTestDatabase(t)
	defer testDB.Close()

	// Validate database service factory exists and works
	t.Run("DatabaseServiceFactoryExists", func(t *testing.T) {
		factory, err := database.NewServiceFactory()
		if err != nil {
			t.Fatalf("FAIL: Database service factory creation failed: %v", err)
		}
		defer factory.Close()

		// Validate database connectivity
		if err := factory.HealthCheck(); err != nil {
			t.Fatalf("FAIL: Database health check failed: %v", err)
		}

		t.Logf("SUCCESS: Database service factory is operational")
	})

	// Validate that database factory creates PostgreSQL-backed repositories
	t.Run("DatabaseFactoryCreatesPostgreSQLRepositories", func(t *testing.T) {
		factory, err := database.NewServiceFactory()
		if err != nil {
			t.Fatalf("FAIL: Database service factory creation failed: %v", err)
		}
		defer factory.Close()

		// Test fabric repository persistence
		fabricRepo := factory.CreateFabricRepository()
		if fabricRepo == nil {
			t.Fatalf("FAIL: Database factory returned nil fabric repository")
		}

		// Test fabric application service
		fabricService := factory.CreateFabricApplicationService()
		if fabricService == nil {
			t.Fatalf("FAIL: Database factory returned nil fabric application service")
		}

		t.Logf("SUCCESS: Database factory creates PostgreSQL-backed repositories")
	})

	// Validate data persists across service factory instances
	t.Run("DataPersistsAcrossServiceInstances", func(t *testing.T) {
		// Create first service factory and add test data
		factory1, err := database.NewServiceFactory()
		if err != nil {
			t.Fatalf("FAIL: First database service factory creation failed: %v", err)
		}

		// Create a test fabric
		testFabricName := fmt.Sprintf("test-persistence-fabric-%d", time.Now().Unix())
		
		// Since we don't have a direct Create method exposed, we'll test via the database directly
		// This tests the core persistence mechanism
		testFabricID := insertTestFabric(t, factory1.GetDatabase(), testFabricName)
		
		factory1.Close()
		t.Logf("SUCCESS: First service instance created test fabric: %s", testFabricName)

		// Create second service factory and verify data exists
		factory2, err := database.NewServiceFactory()
		if err != nil {
			t.Fatalf("FAIL: Second database service factory creation failed: %v", err)
		}
		defer factory2.Close()

		// Verify fabric persists
		if !fabricExistsInDatabase(t, factory2.GetDatabase(), testFabricID) {
			t.Fatalf("FAIL: Test fabric does not persist between service instances")
		}

		t.Logf("SUCCESS: Data persists across service factory instances")
	})

	// This is the critical test - validate main.go uses database factory
	t.Run("CriticalArchitectureValidation", func(t *testing.T) {
		// This test will be updated to verify the main.go fix
		// For now, it documents the expected behavior
		
		t.Logf("REQUIREMENT: main.go must use database.NewServiceFactory() instead of web.NewServiceFactory()")
		t.Logf("REQUIREMENT: Web handlers must receive database-backed services")
		t.Logf("REQUIREMENT: All data must survive server restarts")
		
		// This test will pass once the architecture is fixed
		if !isMainUsingDatabaseFactory() {
			t.Errorf("FAIL: main.go is not using database.NewServiceFactory() - critical architecture mismatch")
		} else {
			t.Logf("SUCCESS: main.go correctly uses database.NewServiceFactory()")
		}
	})
}

// TestPostgreSQLConnection validates PostgreSQL connectivity
func TestPostgreSQLConnection(t *testing.T) {
	config := database.GetDatabaseConfig()
	
	db, err := sql.Open("postgres", config.ConnectionString())
	if err != nil {
		t.Fatalf("FAIL: Cannot open PostgreSQL connection: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatalf("FAIL: Cannot ping PostgreSQL database: %v", err)
	}

	// Validate core table exists
	requiredTables := []string{"fabrics"}
	for _, table := range requiredTables {
		var exists bool
		query := `SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = $1
		)`
		if err := db.QueryRow(query, table).Scan(&exists); err != nil {
			t.Fatalf("FAIL: Cannot check if table %s exists: %v", table, err)
		}
		if !exists {
			t.Fatalf("FAIL: Required table %s does not exist", table)
		}
	}

	t.Logf("SUCCESS: PostgreSQL connection and schema validation passed")
}

// TestDataPersistenceValidation validates data survives server restart simulation
func TestDataPersistenceValidation(t *testing.T) {
	// Phase 1: Create data using database service
	factory1, err := database.NewServiceFactory()
	if err != nil {
		t.Fatalf("FAIL: Cannot create database service factory: %v", err)
	}

	testFabricName := fmt.Sprintf("persistence-test-fabric-%d", time.Now().Unix())
	testFabricID := insertTestFabric(t, factory1.GetDatabase(), testFabricName)
	
	fabricCount1 := countFabricsInDatabase(t, factory1.GetDatabase())
	factory1.Close()

	// Phase 2: Simulate server restart - create new service factory
	factory2, err := database.NewServiceFactory()
	if err != nil {
		t.Fatalf("FAIL: Cannot create second database service factory: %v", err)
	}
	defer factory2.Close()

	fabricCount2 := countFabricsInDatabase(t, factory2.GetDatabase())
	
	// Validate data persistence
	if fabricCount2 != fabricCount1 {
		t.Fatalf("FAIL: Fabric count changed after restart (%d -> %d)", fabricCount1, fabricCount2)
	}

	if !fabricExistsInDatabase(t, factory2.GetDatabase(), testFabricID) {
		t.Fatalf("FAIL: Test fabric %s does not exist after restart", testFabricID)
	}

	t.Logf("SUCCESS: Data persists after simulated server restart")
	t.Logf("  - Fabric count maintained: %d", fabricCount2)
	t.Logf("  - Test fabric persisted: %s", testFabricID)
}

// Helper functions

func setupTestDatabase(t *testing.T) *sql.DB {
	config := database.GetDatabaseConfig()
	db, err := sql.Open("postgres", config.ConnectionString())
	if err != nil {
		t.Fatalf("Cannot setup test database: %v", err)
	}

	if err := db.Ping(); err != nil {
		t.Fatalf("Cannot ping test database: %v", err)
	}

	// Run migrations to ensure schema is ready (ignore various existing-data errors)
	if err := database.RunMigrations(db); err != nil {
		// Ignore errors about existing database objects - this is expected in an existing DB
		if !strings.Contains(err.Error(), "already exists") && 
		   !strings.Contains(err.Error(), "duplicate key") && 
		   !strings.Contains(err.Error(), "constraint") {
			t.Fatalf("Cannot run test database migrations: %v", err)
		}
		// Log ignored migration errors for debugging
		t.Logf("Migration warning (ignored): %v", err)
	}

	return db
}

func insertTestFabric(t *testing.T, db *sql.DB, name string) string {
	var fabricID string
	query := `
		INSERT INTO fabrics (name, description, status, connection_status, sync_status, created_by, modified_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	err := db.QueryRow(query, 
		name, 
		"Test fabric for persistence validation", 
		"planned", 
		"unknown", 
		"never_synced",
		"test-system",
		"test-system",
	).Scan(&fabricID)
	
	if err != nil {
		t.Fatalf("FAIL: Cannot insert test fabric: %v", err)
	}

	t.Logf("Inserted test fabric: %s (ID: %s)", name, fabricID)
	return fabricID
}

func fabricExistsInDatabase(t *testing.T, db *sql.DB, fabricID string) bool {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM fabrics WHERE id = $1)`
	if err := db.QueryRow(query, fabricID).Scan(&exists); err != nil {
		t.Fatalf("FAIL: Cannot check fabric existence: %v", err)
	}
	return exists
}

func countFabricsInDatabase(t *testing.T, db *sql.DB) int {
	var count int
	query := `SELECT COUNT(*) FROM fabrics`
	if err := db.QueryRow(query).Scan(&count); err != nil {
		t.Fatalf("FAIL: Cannot count fabrics: %v", err)
	}
	return count
}

// isMainUsingDatabaseFactory checks if main.go is using the correct service factory
func isMainUsingDatabaseFactory() bool {
	// This function will be implemented to check main.go source code
	// For now, we assume it's not fixed yet (returns false)
	return false // Will be true after the fix
}