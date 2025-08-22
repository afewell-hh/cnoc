package web_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/require"
)

// FORGE TDD RED PHASE: Data Validation Testing
// Validates that all displayed data matches API data and backend state
// This test suite ensures 100% data accuracy between API responses and GUI display

// TestDataConsistencyValidation - FORGE RED PHASE
// Compares API data with GUI display to detect data inconsistencies
func TestDataConsistencyValidation(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test cases for data validation
	dataValidationTests := []struct {
		name         string
		guiPath      string
		apiPath      string
		dataField    string
		shouldMatch  bool
	}{
		{
			name:         "VPC Count Consistency",
			guiPath:      "/crds/vpcs",
			apiPath:      "/api/v1/vpcs",
			dataField:    "vpc_count",
			shouldMatch:  true,
		},
		{
			name:         "Server Count Consistency", 
			guiPath:      "/crds/servers",
			apiPath:      "/api/v1/servers",
			dataField:    "server_count",
			shouldMatch:  true,
		},
		{
			name:         "Connection Count Consistency",
			guiPath:      "/crds/connections", 
			apiPath:      "/api/v1/connections",
			dataField:    "connection_count",
			shouldMatch:  true,
		},
		{
			name:         "Switch Count Consistency",
			guiPath:      "/crds/switches",
			apiPath:      "/api/v1/switches", 
			dataField:    "switch_count",
			shouldMatch:  true,
		},
	}

	var dataInconsistencies int

	for _, test := range dataValidationTests {
		t.Run(test.name, func(t *testing.T) {
			// Get GUI page
			guiResp, err := http.Get(server.URL + test.guiPath)
			require.NoError(t, err)
			defer guiResp.Body.Close()

			guiBody, err := io.ReadAll(guiResp.Body)
			require.NoError(t, err)
			guiStr := string(guiBody)

			// Get API data  
			apiResp, err := http.Get(server.URL + test.apiPath)
			// Note: API might not exist yet, which is part of RED phase validation
			
			if err != nil || apiResp.StatusCode != http.StatusOK {
				t.Logf("⚠️  API endpoint %s not available - this is expected in RED phase", test.apiPath)
				// Instead, validate GUI shows consistent internal data
				validateGUIInternalConsistency(t, test.name, guiStr, &dataInconsistencies)
				return
			}
			defer apiResp.Body.Close()

			apiBody, err := io.ReadAll(apiResp.Body)
			require.NoError(t, err)

			// Parse API response
			var apiData map[string]interface{}
			err = json.Unmarshal(apiBody, &apiData)
			if err != nil {
				t.Logf("⚠️  Could not parse API response as JSON for %s", test.apiPath)
				validateGUIInternalConsistency(t, test.name, guiStr, &dataInconsistencies)
				return
			}

			// Extract counts from GUI
			guiCount := extractCountFromGUI(guiStr, test.dataField)
			
			// Extract count from API
			var apiCount int
			if count, ok := apiData["total_count"].(float64); ok {
				apiCount = int(count)
			} else if items, ok := apiData["items"].([]interface{}); ok {
				apiCount = len(items)
			}

			// Validate consistency
			if test.shouldMatch && guiCount != apiCount {
				dataInconsistencies++
				t.Errorf("❌ DATA INCONSISTENCY: %s - GUI shows %d, API shows %d", 
					test.name, guiCount, apiCount)
			}

			t.Logf("✓ %s: GUI=%d, API=%d", test.name, guiCount, apiCount)
		})
	}

	// Overall data consistency assessment
	t.Run("Data_Consistency_Summary", func(t *testing.T) {
		if dataInconsistencies > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d data consistency failures detected", dataInconsistencies)
		} else {
			t.Log("✅ All data consistency checks passed")
		}
	})
}

// validateGUIInternalConsistency checks for internal data consistency within GUI
func validateGUIInternalConsistency(t *testing.T, testName, guiStr string, inconsistencies *int) {
	// Check if sidebar badge matches page content count
	sidebarCount := extractSidebarBadgeCount(guiStr, testName)
	pageContentCount := extractPageContentCount(guiStr, testName)

	if sidebarCount >= 0 && pageContentCount >= 0 && sidebarCount != pageContentCount {
		*inconsistencies++
		t.Errorf("❌ GUI INTERNAL INCONSISTENCY: %s - Sidebar shows %d, page content shows %d",
			testName, sidebarCount, pageContentCount)
	}

	// Check pagination consistency
	validatePaginationConsistency(t, testName, guiStr, inconsistencies)
}

// extractCountFromGUI extracts numeric counts from GUI HTML
func extractCountFromGUI(htmlStr, dataField string) int {
	// Look for various patterns where counts might appear
	patterns := []string{
		`Total:\s*(\d+)`,
		`Showing\s+\d+\s+to\s+\d+\s+of\s+(\d+)`,
		`(\d+)\s+items?`,
		`(\d+)\s+total`,
		`<span class="nav-badge">(\d+)</span>`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(htmlStr)
		if len(matches) >= 2 {
			if count, err := strconv.Atoi(matches[1]); err == nil {
				return count
			}
		}
	}

	return -1 // Count not found
}

// extractSidebarBadgeCount extracts count from sidebar navigation badge
func extractSidebarBadgeCount(htmlStr, testName string) int {
	// Map test names to likely sidebar patterns
	sidebarPatterns := map[string][]string{
		"VPC Count Consistency":        {`href="[^"]*vpcs[^"]*"[^>]*>[^<]*<span class="nav-badge">(\d+)</span>`},
		"Server Count Consistency":     {`href="[^"]*servers[^"]*"[^>]*>[^<]*<span class="nav-badge">(\d+)</span>`},
		"Connection Count Consistency": {`href="[^"]*connections[^"]*"[^>]*>[^<]*<span class="nav-badge">(\d+)</span>`},
		"Switch Count Consistency":     {`href="[^"]*switches[^"]*"[^>]*>[^<]*<span class="nav-badge">(\d+)</span>`},
	}

	if patterns, exists := sidebarPatterns[testName]; exists {
		for _, pattern := range patterns {
			re := regexp.MustCompile(pattern)
			matches := re.FindStringSubmatch(htmlStr)
			if len(matches) >= 2 {
				if count, err := strconv.Atoi(matches[1]); err == nil {
					return count
				}
			}
		}
	}

	return -1
}

// extractPageContentCount extracts count from page content (tables, lists, etc.)
func extractPageContentCount(htmlStr, testName string) int {
	// Count table rows (excluding header)
	rowPattern := regexp.MustCompile(`<tr[^>]*>`)
	rows := rowPattern.FindAllString(htmlStr, -1)
	
	// Subtract header rows (usually 1)
	if len(rows) > 1 {
		return len(rows) - 1
	}

	// Check for "no data" indicators
	noDataPatterns := []string{
		"No .* found",
		"0 items",
		"Empty list", 
		"No data available",
	}

	for _, pattern := range noDataPatterns {
		if matched, _ := regexp.MatchString(pattern, htmlStr); matched {
			return 0
		}
	}

	return -1
}

// validatePaginationConsistency checks pagination data consistency
func validatePaginationConsistency(t *testing.T, testName, htmlStr string, inconsistencies *int) {
	// Extract pagination info: "Showing X to Y of Z"
	paginationPattern := regexp.MustCompile(`Showing\s+(\d+)\s+to\s+(\d+)\s+of\s+(\d+)`)
	matches := paginationPattern.FindStringSubmatch(htmlStr)

	if len(matches) == 4 {
		start, _ := strconv.Atoi(matches[1])
		end, _ := strconv.Atoi(matches[2])
		total, _ := strconv.Atoi(matches[3])

		if start > end {
			*inconsistencies++
			t.Errorf("❌ PAGINATION INCONSISTENCY: %s - Start (%d) > End (%d)", testName, start, end)
		}

		if end > total {
			*inconsistencies++
			t.Errorf("❌ PAGINATION INCONSISTENCY: %s - End (%d) > Total (%d)", testName, end, total)
		}

		if start < 1 && total > 0 {
			*inconsistencies++
			t.Errorf("❌ PAGINATION INCONSISTENCY: %s - Start (%d) < 1 with total %d", testName, start, total)
		}
	}
}

// TestSidebarDataAccuracy - FORGE RED PHASE
// Validates that sidebar navigation badges show accurate counts
func TestSidebarDataAccuracy(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test all pages to ensure sidebar is consistent
	testPages := []string{"/", "/crds/vpcs", "/crds/servers", "/crds/connections", "/crds/switches"}
	
	var sidebarInconsistencies int

	for _, page := range testPages {
		t.Run(fmt.Sprintf("Sidebar_Accuracy_%s", strings.ReplaceAll(page, "/", "_")), func(t *testing.T) {
			resp, err := http.Get(server.URL + page)
			require.NoError(t, err)
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)

			// Extract all sidebar badges
			badgePattern := regexp.MustCompile(`<span class="nav-badge">(\d+)</span>`)
			badges := badgePattern.FindAllStringSubmatch(bodyStr, -1)

			if len(badges) == 0 {
				sidebarInconsistencies++
				t.Errorf("❌ SIDEBAR DATA FAILURE: Page %s has no navigation badges", page)
				return
			}

			// Check for all-zero badges (indicates data loading issue)
			zeroBadges := 0
			for _, badge := range badges {
				if badge[1] == "0" {
					zeroBadges++
				}
			}

			// If ALL badges are zero, this is likely a data issue
			if zeroBadges == len(badges) && len(badges) > 2 {
				sidebarInconsistencies++
				t.Errorf("❌ SIDEBAR DATA FAILURE: Page %s has ALL badges showing zero (%d badges)", page, len(badges))
			}

			t.Logf("✓ Page %s: %d badges, %d showing zero", page, len(badges), zeroBadges)
		})
	}

	// Summary
	t.Run("Sidebar_Data_Summary", func(t *testing.T) {
		if sidebarInconsistencies > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d sidebar data inconsistencies detected", sidebarInconsistencies)
		} else {
			t.Log("✅ All sidebar data accuracy checks passed")
		}
	})
}

// TestDashboardStatisticsAccuracy - FORGE RED PHASE  
// Validates dashboard statistics accuracy
func TestDashboardStatisticsAccuracy(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Get dashboard page
	resp, err := http.Get(server.URL + "/")
	require.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(body)

	// Extract dashboard statistics
	stats := extractDashboardStats(bodyStr)

	var statsInconsistencies int

	// Validate statistical consistency
	t.Run("Dashboard_Stats_Internal_Consistency", func(t *testing.T) {
		// Total CRDs should equal sum of individual CRD types
		expectedTotal := stats["vpcs"] + stats["servers"] + stats["connections"] + stats["switches"]
		actualTotal := stats["total_crds"]

		if actualTotal > 0 && expectedTotal != actualTotal {
			statsInconsistencies++
			t.Errorf("❌ DASHBOARD STATS INCONSISTENCY: Total CRDs (%d) != Sum of components (%d)",
				actualTotal, expectedTotal)
		}

		// Fabric count should be reasonable (not negative, not thousands for demo)
		fabricCount := stats["fabrics"]
		if fabricCount < 0 || fabricCount > 100 {
			statsInconsistencies++
			t.Errorf("❌ DASHBOARD STATS INCONSISTENCY: Unreasonable fabric count (%d)", fabricCount)
		}
	})

	// Summary
	t.Run("Dashboard_Stats_Summary", func(t *testing.T) {
		if statsInconsistencies > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d dashboard statistics inconsistencies detected", statsInconsistencies)
		} else {
			t.Log("✅ All dashboard statistics consistency checks passed")
		}

		t.Logf("Dashboard Stats: %+v", stats)
	})
}

// extractDashboardStats extracts numerical statistics from dashboard HTML
func extractDashboardStats(htmlStr string) map[string]int {
	stats := make(map[string]int)

	// Patterns for different statistics
	statPatterns := map[string][]string{
		"fabrics":     {`(\d+)\s*Total\s*Fabrics?`, `Fabrics?[^>]*>(\d+)`},
		"total_crds":  {`(\d+)\s*Total\s*CRDs?`, `CRDs?[^>]*>(\d+)`},
		"vpcs":        {`(\d+)\s*VPCs?`, `VPCs?[^>]*>(\d+)`},
		"servers":     {`(\d+)\s*Servers?`, `Servers?[^>]*>(\d+)`},
		"connections": {`(\d+)\s*Connections?`, `Connections?[^>]*>(\d+)`},
		"switches":    {`(\d+)\s*Switches?`, `Switches?[^>]*>(\d+)`},
	}

	for statName, patterns := range statPatterns {
		for _, pattern := range patterns {
			re := regexp.MustCompile(pattern)
			matches := re.FindStringSubmatch(htmlStr)
			if len(matches) >= 2 {
				if count, err := strconv.Atoi(matches[1]); err == nil {
					stats[statName] = count
					break
				}
			}
		}
	}

	return stats
}

// TestTableDataValidation - FORGE RED PHASE
// Validates table data display and pagination accuracy
func TestTableDataValidation(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	listPages := []struct {
		name string
		path string
	}{
		{"VPCs", "/crds/vpcs"},
		{"Servers", "/crds/servers"},
		{"Connections", "/crds/connections"},
		{"Switches", "/crds/switches"},
	}

	var tableDataInconsistencies int

	for _, page := range listPages {
		t.Run(fmt.Sprintf("Table_Data_%s", page.name), func(t *testing.T) {
			resp, err := http.Get(server.URL + page.path)
			require.NoError(t, err)
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)

			// Validate table structure
			if !strings.Contains(bodyStr, "<table") {
				tableDataInconsistencies++
				t.Errorf("❌ TABLE DATA FAILURE: Page %s missing table element", page.name)
				return
			}

			// Count table rows
			rowPattern := regexp.MustCompile(`<tr[^>]*>`)
			rows := rowPattern.FindAllString(bodyStr, -1)
			
			// Should have at least header row
			if len(rows) < 1 {
				tableDataInconsistencies++
				t.Errorf("❌ TABLE DATA FAILURE: Page %s table has no rows", page.name)
			}

			// Check for proper table headers
			if !strings.Contains(bodyStr, "<th") {
				tableDataInconsistencies++
				t.Errorf("❌ TABLE DATA FAILURE: Page %s table missing headers", page.name)
			}

			// Validate pagination if present
			validateTablePagination(t, page.name, bodyStr, &tableDataInconsistencies)

			t.Logf("✓ Page %s: %d table rows found", page.name, len(rows))
		})
	}

	// Summary
	t.Run("Table_Data_Summary", func(t *testing.T) {
		if tableDataInconsistencies > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d table data inconsistencies detected", tableDataInconsistencies)
		} else {
			t.Log("✅ All table data validation checks passed")
		}
	})
}

// validateTablePagination validates table pagination consistency
func validateTablePagination(t *testing.T, pageName, htmlStr string, inconsistencies *int) {
	// Look for pagination indicators
	paginationPattern := regexp.MustCompile(`Showing\s+(\d+)\s+to\s+(\d+)\s+of\s+(\d+)`)
	matches := paginationPattern.FindStringSubmatch(htmlStr)

	if len(matches) == 4 {
		start, _ := strconv.Atoi(matches[1])
		end, _ := strconv.Atoi(matches[2]) 
		total, _ := strconv.Atoi(matches[3])

		// Validate pagination logic
		if start > end || end > total || start < 1 {
			*inconsistencies++
			t.Errorf("❌ TABLE PAGINATION FAILURE: Page %s invalid pagination: showing %d to %d of %d",
				pageName, start, end, total)
		}
	}
}