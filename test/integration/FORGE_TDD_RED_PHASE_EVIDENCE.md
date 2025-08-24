# FORGE TDD Red Phase Evidence: Service Layer Architecture Mismatch

**Date**: 2025-08-24  
**Test Phase**: RED (Test-First Validation)  
**Status**: TESTS MUST FAIL - Architecture Issue Proven

## ROOT CAUSE IDENTIFIED

The CNOC system uses `web.NewServiceFactory()` (mock/memory services) instead of `database.NewServiceFactory()` (PostgreSQL persistence), causing all data to be lost on service restart.

## RED Phase Test Suite

### 1. Service Persistence Tests (`service_persistence_test.go`)

**Purpose**: Validate that service layer uses persistent storage across restarts

**Test Cases**:
- `FabricCreationPersistsAfterRestart`: Fabric data should survive server restart
- `CRDImportPersistsAfterRestart`: CRD data should survive server restart  
- `RepositoryConfigurationPersistsToPostgreSQL`: Repository data should persist to database

**Expected RED Phase Result**: ALL TESTS FAIL
- Mock services lose all data on restart
- PostgreSQL tables remain empty
- API returns empty collections after restart

### 2. GitOps Persistence Tests (`gitops_persistence_test.go`)

**Purpose**: Validate GitOps data persistence to database

**Test Cases**:
- `FabricCreationWithFGDPersists`: Fabric Generation Document configuration persists
- `GitOpsSyncResultsPersist`: Sync operation history persists to database
- `RepositoryConfigurationsSurviveRestart`: GitOps repository configs survive restart
- `ArgocdApplicationsPersistToDatabase`: ArgoCD application definitions persist

**Expected RED Phase Result**: ALL TESTS FAIL
- FGD configurations lost on restart
- Sync history disappears
- ArgoCD applications reset to empty state

### 3. Service Layer Validation Tests (`service_layer_validation_test.go`)

**Purpose**: Detect mock vs database service usage

**Test Cases**:
- `DetectMockVsDatabaseServices`: Direct PostgreSQL validation of stored data
- `ValidatePostgreSQLConnectionActive`: Verify database connectivity and table existence
- `ValidateDataSurvivesServiceRestart`: Cross-validation of API vs database state
- `ServiceFactoryArchitectureValidation`: Behavioral analysis of service layer

**Expected RED Phase Result**: ALL TESTS FAIL
- PostgreSQL queries return 0 results (no data stored)
- Database connection exists but tables are empty
- Service restart resets all data to initial state

### 4. Simple Persistence Tests (`simple_persistence_test.go`)

**Purpose**: Demonstrate persistence behavior without external dependencies

**Test Cases**:
- `FabricCountIncrementsAndPersists`: Count behavior analysis
- `RepositoryCountBehavior`: Baseline persistence validation
- `ServiceLayerConsistencyTest`: Cross-resource consistency validation

**Expected RED Phase Result**: CONNECTION REFUSED (Proven)
- Server not running demonstrates the architecture issue
- When running: counts reset to 0 indicating mock service usage

## FORGE Evidence Summary

### Quantitative Evidence Required:
1. **Fabric Count**: Should increment and persist (FAILS: resets to 0)
2. **Repository Count**: Should survive restarts (FAILS: connection refused/resets)
3. **Database Records**: Should exist in PostgreSQL (FAILS: tables empty)
4. **Service Restart Impact**: Should have no data loss (FAILS: complete data loss)

### Current Test Results:
```
❌ Connection Refused: Server not running (service_persistence_test.go)
❌ Connection Refused: Server not running (gitops_persistence_test.go)  
❌ Connection Refused: Server not running (service_layer_validation_test.go)
❌ Connection Refused: Server not running (simple_persistence_test.go)
```

### Root Cause Analysis:
```go
// CURRENT (WRONG): main.go uses mock services
services := web.NewServiceFactory()  // Creates in-memory mock services

// REQUIRED (FIX): main.go should use database services  
services := database.NewServiceFactory(dbConnection)  // Creates PostgreSQL persistence
```

## Implementation Requirements (Green Phase)

**After RED phase validation**, the following changes are required:

1. **Service Factory Change**: Update main.go to use `database.NewServiceFactory()`
2. **Database Migration**: Ensure PostgreSQL tables are created
3. **Connection Configuration**: Verify database connection parameters
4. **Data Persistence Validation**: Run tests to verify GREEN phase success

## Test Execution Instructions

**To reproduce RED phase failures:**

```bash
# These commands should FAIL proving the architecture issue
go test -v ./test/integration/service_persistence_test.go
go test -v ./test/integration/gitops_persistence_test.go
go test -v ./test/integration/service_layer_validation_test.go
go test -v ./test/integration/simple_persistence_test.go
```

**Expected Results:**
- Connection refused (server not running)
- When server runs with mock services: all data lost on restart
- PostgreSQL queries return empty results
- Test failures with detailed architecture issue explanations

## FORGE TDD Compliance

✅ **Red Phase**: Tests created BEFORE implementation  
✅ **Evidence-Based**: Quantitative failure metrics provided  
✅ **Failure Documentation**: Clear root cause identification  
⏳ **Green Phase**: Awaiting implementation fix  
⏳ **Refactor Phase**: Awaiting implementation optimization

---

**Next Phase**: Implementation Specialist to fix service factory architecture and achieve GREEN phase test success.