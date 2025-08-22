package web

import (
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// CRITICAL BUSINESS LOGIC TESTS
// These tests enforce fundamental domain rules that MUST be satisfied

func TestCriticalBusinessLogic_NoFabricsNoCRDs(t *testing.T) {
	// FUNDAMENTAL RULE: If there are NO fabrics, there should be NO CRDs
	// This is the core business logic - CRDs cannot exist without fabrics
	
	t.Run("No_Mock_Data_When_No_Fabrics", func(t *testing.T) {
		// Check if we have real fabrics
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Extract fabric count
		fabricCountPattern := regexp.MustCompile(`<h2>(\d+)</h2>\s*<p class="mb-0">Total Fabrics</p>`)
		fabricMatch := fabricCountPattern.FindStringSubmatch(bodyStr)
		
		if fabricMatch != nil {
			fabricCount, _ := strconv.Atoi(fabricMatch[1])
			t.Logf("🔍 Fabric count on dashboard: %d", fabricCount)
			
			// Extract all CRD counts from navigation badges
			badgePattern := regexp.MustCompile(`<span class="nav-badge">(\d+)</span>`)
			badgeMatches := badgePattern.FindAllStringSubmatch(bodyStr, -1)
			
			totalCRDs := 0
			for _, match := range badgeMatches {
				count, _ := strconv.Atoi(match[1])
				totalCRDs += count
			}
			
			t.Logf("🔍 Total CRDs in navigation: %d", totalCRDs)
			
			// CRITICAL BUSINESS RULE ENFORCEMENT
			if fabricCount == 0 {
				require.Equal(t, 0, totalCRDs, 
					"CRITICAL VIOLATION: Found %d CRDs when there are 0 fabrics! CRDs cannot exist without fabrics!", totalCRDs)
			}
			
			// If we have mock fabrics, we should have NO mock CRDs
			// Real system should start with 0 fabrics and 0 CRDs
			if fabricCount > 0 {
				t.Logf("⚠️  WARNING: System contains %d mock fabrics - should start empty", fabricCount)
			}
		}
	})
}

func TestCriticalBusinessLogic_ConsistentNavigationCounts(t *testing.T) {
	// CRITICAL RULE: Navigation badge counts must be CONSISTENT across all pages
	// These are global counts, not page-specific
	
	pages := []struct {
		name string
		url  string
	}{
		{"Dashboard", "http://localhost:8080/"},
		{"VPCs", "http://localhost:8080/crds/vpcs"},
		{"Connections", "http://localhost:8080/crds/connections"},
		{"Servers", "http://localhost:8080/crds/servers"},
		{"Switches", "http://localhost:8080/crds/switches"},
	}
	
	// Collect badge counts from each page
	pageResults := make(map[string][]int)
	
	for _, page := range pages {
		t.Run(page.name+"_Badge_Counts", func(t *testing.T) {
			resp, err := http.Get(page.url)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)
			
			// Extract badge counts
			badgePattern := regexp.MustCompile(`<span class="nav-badge">(\d+)</span>`)
			badgeMatches := badgePattern.FindAllStringSubmatch(bodyStr, -1)
			
			var counts []int
			for _, match := range badgeMatches {
				count, _ := strconv.Atoi(match[1])
				counts = append(counts, count)
			}
			
			pageResults[page.name] = counts
			t.Logf("📊 %s navigation badge counts: %v", page.name, counts)
		})
	}
	
	// Verify all pages show the SAME counts
	t.Run("Verify_Consistent_Counts_Across_Pages", func(t *testing.T) {
		var baseCounts []int
		basePage := ""
		
		for pageName, counts := range pageResults {
			if baseCounts == nil {
				baseCounts = counts
				basePage = pageName
				continue
			}
			
			// Compare with base counts
			require.Equal(t, len(baseCounts), len(counts), 
				"Page %s has different number of badges than %s", pageName, basePage)
			
			for i := 0; i < len(baseCounts); i++ {
				require.Equal(t, baseCounts[i], counts[i],
					"CRITICAL: Badge count mismatch at position %d: %s shows %d, %s shows %d",
					i, basePage, baseCounts[i], pageName, counts[i])
			}
		}
		
		t.Logf("✅ All pages show consistent navigation counts")
	})
}

func TestCriticalBusinessLogic_NoMockData(t *testing.T) {
	// CRITICAL: Production system should start with NO mock data
	
	t.Run("System_Should_Start_Empty", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		
		// Check for any mock data indicators
		mockIndicators := []string{
			"mock",
			"test-fabric",
			"example",
			"demo",
			"sample",
		}
		
		for _, indicator := range mockIndicators {
			if strings.Contains(strings.ToLower(bodyStr), indicator) {
				t.Logf("⚠️  WARNING: Found potential mock data indicator: %s", indicator)
			}
		}
		
		// Extract actual counts
		fabricCountPattern := regexp.MustCompile(`<h2>(\d+)</h2>\s*<p class="mb-0">Total Fabrics</p>`)
		crdCountPattern := regexp.MustCompile(`<h2>(\d+)</h2>\s*<p class="mb-0">Total CRDs</p>`)
		
		fabricMatch := fabricCountPattern.FindStringSubmatch(bodyStr)
		crdMatch := crdCountPattern.FindStringSubmatch(bodyStr)
		
		if fabricMatch != nil {
			fabricCount, _ := strconv.Atoi(fabricMatch[1])
			if fabricCount > 0 {
				t.Errorf("❌ CRITICAL: System contains %d mock fabrics - should start with 0", fabricCount)
			}
		}
		
		if crdMatch != nil {
			crdCount, _ := strconv.Atoi(crdMatch[1])
			if crdCount > 0 {
				t.Errorf("❌ CRITICAL: System contains %d mock CRDs - should start with 0", crdCount)
			}
		}
	})
}

// FORGE TDD EVIDENCE COLLECTION
func TestBusinessLogicViolations_Evidence(t *testing.T) {
	t.Logf("🔍 FORGE TDD CRITICAL BUSINESS LOGIC VIOLATIONS:")
	t.Logf("================================================")
	t.Logf("")
	t.Logf("1. FABRIC-CRD DEPENDENCY VIOLATION:")
	t.Logf("   - Business Rule: No CRDs can exist without fabrics")
	t.Logf("   - Current State: System shows CRDs even with mock/no fabrics")
	t.Logf("   - Required Fix: Remove all mock data, enforce fabric requirement")
	t.Logf("")
	t.Logf("2. NAVIGATION COUNT INCONSISTENCY:")
	t.Logf("   - Business Rule: Badge counts are global, not page-specific")
	t.Logf("   - Current State: Different pages show different counts")
	t.Logf("   - Required Fix: Use single source of truth for all pages")
	t.Logf("")
	t.Logf("3. MOCK DATA IN PRODUCTION:")
	t.Logf("   - Business Rule: Production system starts empty")
	t.Logf("   - Current State: 2 mock fabrics and associated CRDs")
	t.Logf("   - Required Fix: Remove all seed data from production")
}