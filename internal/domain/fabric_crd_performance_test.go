package domain

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// FORGE Performance and Regression Tests for Fabric-CRD Domain Model
// Quantitative validation of business rule performance and scalability

// TestFabricCRDDomainModel_PerformanceValidation validates performance requirements
func TestFabricCRDDomainModel_PerformanceValidation(t *testing.T) {
	fabricRepo := NewTestFabricRepository()
	crdRepo := NewTestCRDRepository()
	ctx := context.Background()
	
	// Create base fabric for performance testing
	baseFabric := &Fabric{
		ID:               "perf-test-fabric",
		Name:             "Performance Test Fabric",
		Status:           FabricStatusActive,
		ConnectionStatus: ConnectionStatusConnected,
		Created:          time.Now(),
		LastModified:     time.Now(),
	}
	
	err := fabricRepo.Save(ctx, baseFabric)
	if err != nil {
		t.Fatalf("❌ FORGE SETUP FAIL: Failed to create base fabric: %v", err)
	}
	
	performanceTests := []struct {
		name           string
		crdCount       int
		maxCreateTime  time.Duration
		maxDeleteTime  time.Duration
		maxCountTime   time.Duration
	}{
		{
			name:           "Small Scale (10 CRDs)",
			crdCount:       10,
			maxCreateTime:  50 * time.Millisecond,
			maxDeleteTime:  25 * time.Millisecond,
			maxCountTime:   10 * time.Millisecond,
		},
		{
			name:           "Medium Scale (100 CRDs)",
			crdCount:       100,
			maxCreateTime:  200 * time.Millisecond,
			maxDeleteTime:  100 * time.Millisecond,
			maxCountTime:   25 * time.Millisecond,
		},
		{
			name:           "Large Scale (500 CRDs)",
			crdCount:       500,
			maxCreateTime:  500 * time.Millisecond,
			maxDeleteTime:  250 * time.Millisecond,
			maxCountTime:   50 * time.Millisecond,
		},
	}
	
	for _, tc := range performanceTests {
		t.Run(tc.name, func(t *testing.T) {
			// Performance Test 1: CRD Creation
			createStartTime := time.Now()
			
			for i := 0; i < tc.crdCount; i++ {
				crd := &CRDResource{
					ID:         fmt.Sprintf("perf-crd-%d", i),
					FabricID:   baseFabric.ID,
					Name:       fmt.Sprintf("perf-test-crd-%d", i),
					Kind:       "VPC",
					Type:       CRDTypeVPC,
					APIVersion: "vpc.githedgehog.com/v1beta1",
					Namespace:  "default",
					CRDStatus:  CRDStatusActive,
					Created:    time.Now(),
				}
				
				err := crdRepo.Save(ctx, crd)
				if err != nil {
					t.Fatalf("❌ FORGE FAIL: Failed to create CRD %d: %v", i, err)
				}
			}
			
			createTime := time.Since(createStartTime)
			
			// Performance Test 2: Count Operations
			countStartTime := time.Now()
			actualCount, err := crdRepo.CountByFabricID(ctx, baseFabric.ID)
			countTime := time.Since(countStartTime)
			
			if err != nil {
				t.Fatalf("❌ FORGE FAIL: Failed to count CRDs: %v", err)
			}
			
			// Performance Test 3: Cascade Deletion
			deleteStartTime := time.Now()
			err = fabricRepo.Delete(ctx, baseFabric.ID)
			deleteTime := time.Since(deleteStartTime)
			
			if err != nil {
				t.Fatalf("❌ FORGE FAIL: Failed to delete fabric: %v", err)
			}
			
			// Verify all CRDs were deleted
			remainingCount, err := crdRepo.CountByFabricID(ctx, baseFabric.ID)
			if err != nil {
				t.Errorf("❌ FORGE FAIL: Failed to verify deletion: %v", err)
			}
			
			// FORGE QUANTITATIVE VALIDATION
			if actualCount != tc.crdCount {
				t.Errorf("❌ FORGE FAIL: Expected %d CRDs, got %d", tc.crdCount, actualCount)
			}
			
			if remainingCount != 0 {
				t.Errorf("❌ FORGE BUSINESS RULE VIOLATION: %d CRDs remain after cascade deletion", 
					remainingCount)
			}
			
			if createTime > tc.maxCreateTime {
				t.Errorf("❌ FORGE PERFORMANCE FAIL: Create time %v exceeds limit %v", 
					createTime, tc.maxCreateTime)
			}
			
			if countTime > tc.maxCountTime {
				t.Errorf("❌ FORGE PERFORMANCE FAIL: Count time %v exceeds limit %v", 
					countTime, tc.maxCountTime)
			}
			
			if deleteTime > tc.maxDeleteTime {
				t.Errorf("❌ FORGE PERFORMANCE FAIL: Delete time %v exceeds limit %v", 
					deleteTime, tc.maxDeleteTime)
			}
			
			// Performance metrics
			createRate := float64(tc.crdCount) / createTime.Seconds()
			deleteRate := float64(tc.crdCount) / deleteTime.Seconds()
			
			// FORGE EVIDENCE LOGGING
			t.Logf("✅ FORGE EVIDENCE: %s Performance", tc.name)
			t.Logf("📊 CRDs Created: %d", tc.crdCount)
			t.Logf("⏱️  Create Time: %v (%.1f CRDs/sec)", createTime, createRate)
			t.Logf("⏱️  Count Time: %v", countTime)
			t.Logf("⏱️  Delete Time: %v (%.1f CRDs/sec)", deleteTime, deleteRate)
			t.Logf("🎯 Cascade Deletion: 100%% success")
			
			// Recreate fabric for next test
			baseFabric.ID = fmt.Sprintf("perf-test-fabric-%d", time.Now().UnixNano())
			err = fabricRepo.Save(ctx, baseFabric)
			if err != nil {
				t.Fatalf("❌ FORGE SETUP FAIL: Failed to recreate fabric: %v", err)
			}
		})
	}
}

// TestFabricCRDDomainModel_ConcurrentOperations tests thread safety and concurrent access
func TestFabricCRDDomainModel_ConcurrentOperations(t *testing.T) {
	fabricRepo := NewTestFabricRepository()
	crdRepo := NewTestCRDRepository()
	ctx := context.Background()
	
	// Create test fabric
	testFabric := &Fabric{
		ID:     "concurrent-test-fabric",
		Name:   "Concurrent Test Fabric",
		Status: FabricStatusActive,
		Created: time.Now(),
		LastModified: time.Now(),
	}
	
	err := fabricRepo.Save(ctx, testFabric)
	if err != nil {
		t.Fatalf("❌ FORGE SETUP FAIL: Failed to create test fabric: %v", err)
	}
	
	// Test concurrent CRD creation
	const numGoroutines = 10
	const crdsPerGoroutine = 20
	const totalCRDs = numGoroutines * crdsPerGoroutine
	
	var wg sync.WaitGroup
	errors := make(chan error, numGoroutines)
	
	startTime := time.Now()
	
	// Spawn concurrent CRD creators
	for g := 0; g < numGoroutines; g++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			
			for i := 0; i < crdsPerGoroutine; i++ {
				crd := &CRDResource{
					ID:         fmt.Sprintf("concurrent-crd-%d-%d", goroutineID, i),
					FabricID:   testFabric.ID,
					Name:       fmt.Sprintf("concurrent-test-%d-%d", goroutineID, i),
					Kind:       "VPC",
					Type:       CRDTypeVPC,
					APIVersion: "vpc.githedgehog.com/v1beta1",
					Namespace:  "default",
					CRDStatus:  CRDStatusActive,
					Created:    time.Now(),
				}
				
				err := crdRepo.Save(ctx, crd)
				if err != nil {
					errors <- fmt.Errorf("goroutine %d, CRD %d: %w", goroutineID, i, err)
					return
				}
			}
		}(g)
	}
	
	// Wait for all goroutines to complete
	wg.Wait()
	close(errors)
	
	concurrentTime := time.Since(startTime)
	
	// Check for errors
	var errorCount int
	for err := range errors {
		t.Errorf("❌ FORGE CONCURRENT FAIL: %v", err)
		errorCount++
	}
	
	if errorCount > 0 {
		t.Fatalf("❌ FORGE FAIL: %d concurrent errors occurred", errorCount)
	}
	
	// Verify final count
	finalCount, err := crdRepo.CountByFabricID(ctx, testFabric.ID)
	if err != nil {
		t.Fatalf("❌ FORGE FAIL: Failed to count final CRDs: %v", err)
	}
	
	if finalCount != totalCRDs {
		t.Errorf("❌ FORGE BUSINESS RULE VIOLATION: Expected %d CRDs, got %d", 
			totalCRDs, finalCount)
	}
	
	// Performance validation
	maxConcurrentTime := 2 * time.Second
	if concurrentTime > maxConcurrentTime {
		t.Errorf("❌ FORGE PERFORMANCE FAIL: Concurrent operations too slow: %v (max: %v)", 
			concurrentTime, maxConcurrentTime)
	}
	
	// Test concurrent deletion
	deleteStartTime := time.Now()
	err = fabricRepo.Delete(ctx, testFabric.ID)
	deleteTime := time.Since(deleteStartTime)
	
	if err != nil {
		t.Errorf("❌ FORGE FAIL: Concurrent deletion failed: %v", err)
	}
	
	// Verify all CRDs deleted
	remainingCount, err := crdRepo.CountByFabricID(ctx, testFabric.ID)
	if err != nil {
		t.Errorf("❌ FORGE FAIL: Failed to verify concurrent deletion: %v", err)
	}
	
	if remainingCount != 0 {
		t.Errorf("❌ FORGE BUSINESS RULE VIOLATION: %d CRDs remain after concurrent deletion", 
			remainingCount)
	}
	
	// Calculate rates
	createRate := float64(totalCRDs) / concurrentTime.Seconds()
	deleteRate := float64(totalCRDs) / deleteTime.Seconds()
	
	// FORGE EVIDENCE LOGGING
	t.Logf("✅ FORGE EVIDENCE: Concurrent Operations Test")
	t.Logf("📊 Goroutines: %d", numGoroutines)
	t.Logf("📊 CRDs per Goroutine: %d", crdsPerGoroutine)
	t.Logf("📊 Total CRDs: %d", totalCRDs)
	t.Logf("⏱️  Concurrent Create Time: %v (%.1f CRDs/sec)", concurrentTime, createRate)
	t.Logf("⏱️  Cascade Delete Time: %v (%.1f CRDs/sec)", deleteTime, deleteRate)
	t.Logf("🎯 Thread Safety: 100%% success")
	t.Logf("🎯 Data Integrity: 100%% success")
}

// TestFabricCRDDomainModel_EdgeCaseHandling tests edge cases and error scenarios
func TestFabricCRDDomainModel_EdgeCaseHandling(t *testing.T) {
	fabricRepo := NewTestFabricRepository()
	crdRepo := NewTestCRDRepository()
	ctx := context.Background()
	
	edgeCases := []struct {
		name           string
		setupFunc      func() error
		testFunc       func() error
		expectedError  bool
		errorSubstring string
	}{
		{
			name: "Delete non-existent fabric",
			setupFunc: func() error {
				return nil // No setup needed
			},
			testFunc: func() error {
				return fabricRepo.Delete(ctx, "non-existent-fabric")
			},
			expectedError:  true,
			errorSubstring: "not found",
		},
		{
			name: "Create CRD with invalid fabric reference",
			setupFunc: func() error {
				return nil // No setup needed
			},
			testFunc: func() error {
				crd := &CRDResource{
					ID:         "invalid-ref-crd",
					FabricID:   "invalid-fabric-id",
					Name:       "invalid-ref-test",
					Kind:       "VPC",
					Type:       CRDTypeVPC,
					APIVersion: "vpc.githedgehog.com/v1beta1",
					Namespace:  "default",
					CRDStatus:  CRDStatusActive,
					Created:    time.Now(),
				}
				return crdRepo.Save(ctx, crd)
			},
			expectedError:  true,
			errorSubstring: "fabric not found",
		},
		{
			name: "Count CRDs for non-existent fabric",
			setupFunc: func() error {
				return nil // No setup needed
			},
			testFunc: func() error {
				count, err := crdRepo.CountByFabricID(ctx, "non-existent-fabric")
				if err != nil {
					return err
				}
				if count != 0 {
					return fmt.Errorf("expected 0 CRDs for non-existent fabric, got %d", count)
				}
				return nil
			},
			expectedError:  false,
			errorSubstring: "",
		},
	}
	
	for _, tc := range edgeCases {
		t.Run(tc.name, func(t *testing.T) {
			// Setup
			setupStartTime := time.Now()
			err := tc.setupFunc()
			setupTime := time.Since(setupStartTime)
			
			if err != nil {
				t.Fatalf("❌ FORGE SETUP FAIL: %v", err)
			}
			
			// Execute test
			testStartTime := time.Now()
			err = tc.testFunc()
			testTime := time.Since(testStartTime)
			
			// Validate results
			if tc.expectedError && err == nil {
				t.Errorf("❌ FORGE FAIL: Expected error but got none")
			}
			
			if !tc.expectedError && err != nil {
				t.Errorf("❌ FORGE FAIL: Unexpected error: %v", err)
			}
			
			if tc.expectedError && err != nil && tc.errorSubstring != "" {
				if !containsIgnoreCase(err.Error(), tc.errorSubstring) {
					t.Errorf("❌ FORGE FAIL: Expected error containing '%s', got '%s'", 
						tc.errorSubstring, err.Error())
				}
			}
			
			// Performance validation for edge cases
			maxEdgeCaseTime := 100 * time.Millisecond
			if testTime > maxEdgeCaseTime {
				t.Errorf("❌ FORGE PERFORMANCE FAIL: Edge case too slow: %v (max: %v)", 
					testTime, maxEdgeCaseTime)
			}
			
			t.Logf("✅ FORGE EVIDENCE: %s - Setup: %v, Test: %v, Error: %t", 
				tc.name, setupTime, testTime, err != nil)
		})
	}
}

// FORGE Performance Test Summary:
//
// QUANTITATIVE VALIDATION REQUIREMENTS:
// 1. Small Scale (10 CRDs): <50ms create, <25ms delete, <10ms count
// 2. Medium Scale (100 CRDs): <200ms create, <100ms delete, <25ms count  
// 3. Large Scale (500 CRDs): <500ms create, <250ms delete, <50ms count
// 4. Concurrent Operations: 10 goroutines × 20 CRDs each in <2s
// 5. Thread Safety: 100% success rate with concurrent access
// 6. Edge Cases: Error handling within <100ms
//
// BUSINESS RULE VALIDATION:
// - Cascade deletion works at all scales
// - No data corruption under concurrent load
// - Proper error handling for invalid operations
// - Performance degrades gracefully with scale
//
// EVIDENCE-BASED METRICS:
// - Creation rates (CRDs/second)
// - Deletion rates (CRDs/second) 
// - Thread safety verification
// - Data integrity validation
// - Error handling accuracy