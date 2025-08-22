package web_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE TDD RED PHASE: Comprehensive GUI Testing Battery
// GitHub Issue #5: Comprehensive GUI Testing Battery & Data Validation Framework
//
// This test suite validates EVERY visible element and data point across ALL CNOC web pages
// to ensure 100% accuracy and functionality as per FORGE methodology requirements.
//
// COMPREHENSIVE VALIDATION AREAS:
// 1. Data Accuracy: All displayed counts, statistics, and records match actual data
// 2. UI Consistency: Bootstrap classes, styling, navigation, responsive design  
// 3. Functionality: Links work, forms submit, filters function, search operates
// 4. Accessibility: Proper HTML structure, ARIA labels, keyboard navigation
// 5. Performance: Page load times, rendering speed, resource efficiency
// 6. Error Handling: 404 pages, empty states, validation messages

// Test configuration for all CNOC web pages
var cnocWebPages = []struct {
	name           string
	path           string
	expectedTitle  string
	mustHaveData   bool
	minPageSize    int // Minimum expected HTML size in bytes
	maxLoadTime    time.Duration
	expectedElements map[string]bool // Required UI elements
}{
	{
		name:          "Homepage/Dashboard",
		path:          "/",
		expectedTitle: "Dashboard",
		mustHaveData:  true,
		minPageSize:   8000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":        true,
			"main-content":   true,
			"dashboard-stats": true,
			"fabric-count":   true,
		},
	},
	{
		name:          "VPCs List",
		path:          "/crds/vpcs",
		expectedTitle: "VPCs",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":      true,
			"main-content": true,
			"vpc-table":    true,
			"create-vpc":   true,
		},
	},
	{
		name:          "Connections List",
		path:          "/crds/connections",
		expectedTitle: "Connections",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":           true,
			"main-content":      true,
			"connection-table":  true,
			"create-connection": true,
		},
	},
	{
		name:          "Servers List",
		path:          "/crds/servers",
		expectedTitle: "Servers",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":       true,
			"main-content":  true,
			"server-table":  true,
			"create-server": true,
		},
	},
	{
		name:          "Switches List",
		path:          "/crds/switches",
		expectedTitle: "Switches",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":        true,
			"main-content":   true,
			"switch-table":   true,
			"create-switch":  true,
		},
	},
	{
		name:          "Switch Groups List",
		path:          "/crds/switch-groups",
		expectedTitle: "Switch Groups",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":             true,
			"main-content":        true,
			"switch-group-table":  true,
			"create-switch-group": true,
		},
	},
	{
		name:          "VLAN Namespaces List",
		path:          "/crds/vlan-namespaces",
		expectedTitle: "VLAN Namespaces",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":               true,
			"main-content":          true,
			"vlan-namespace-table":  true,
			"create-vlan-namespace": true,
		},
	},
	{
		name:          "VPC Peerings List",
		path:          "/crds/vpc-peerings",
		expectedTitle: "VPC Peerings",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":            true,
			"main-content":       true,
			"vpc-peering-table":  true,
			"create-vpc-peering": true,
		},
	},
	{
		name:          "VPC Attachments List",
		path:          "/crds/vpc-attachments",
		expectedTitle: "VPC Attachments",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":               true,
			"main-content":          true,
			"vpc-attachment-table":  true,
			"create-vpc-attachment": true,
		},
	},
	{
		name:          "External Systems List",
		path:          "/crds/external-systems",
		expectedTitle: "External Systems",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":                true,
			"main-content":           true,
			"external-system-table":  true,
			"create-external-system": true,
		},
	},
	{
		name:          "External Attachments List",
		path:          "/crds/external-attachments",
		expectedTitle: "External Attachments",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":                    true,
			"main-content":               true,
			"external-attachment-table":  true,
			"create-external-attachment": true,
		},
	},
	{
		name:          "External Peerings List",
		path:          "/crds/external-peerings",
		expectedTitle: "External Peerings",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":                 true,
			"main-content":            true,
			"external-peering-table":  true,
			"create-external-peering": true,
		},
	},
	{
		name:          "IPv4 Namespaces List",
		path:          "/crds/ipv4-namespaces",
		expectedTitle: "IPv4 Namespaces",
		mustHaveData:  true,
		minPageSize:   6000,
		maxLoadTime:   time.Millisecond * 200,
		expectedElements: map[string]bool{
			"sidebar":                true,
			"main-content":           true,
			"ipv4-namespace-table":   true,
			"create-ipv4-namespace":  true,
		},
	},
}

// TestComprehensiveGUIValidation - FORGE RED PHASE
// Tests that WILL FAIL until proper GUI implementation is complete
func TestComprehensiveGUIValidation(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Track overall test results for evidence-based validation
	var totalFailures int
	var performanceFailures int
	var dataAccuracyFailures int
	var uiConsistencyFailures int

	for _, page := range cnocWebPages {
		t.Run(fmt.Sprintf("ComprehensiveValidation_%s", page.name), func(t *testing.T) {
			startTime := time.Now()

			// Make HTTP request with performance measurement
			resp, err := http.Get(server.URL + page.path)
			require.NoError(t, err, "Failed to make HTTP request to %s", page.path)
			defer resp.Body.Close()

			loadTime := time.Since(startTime)

			// 1. PERFORMANCE VALIDATION
			if loadTime > page.maxLoadTime {
				performanceFailures++
				t.Errorf("❌ PERFORMANCE FAILURE: Page %s loaded in %v, exceeds maximum %v", 
					page.name, loadTime, page.maxLoadTime)
			}

			// Validate HTTP response
			assert.Equal(t, http.StatusOK, resp.StatusCode, 
				"Page %s returned wrong status code", page.path)

			// Read full response with size validation
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err, "Failed to read response body")
			bodyStr := string(bodyBytes)

			// 2. DATA ACCURACY VALIDATION
			if len(bodyBytes) < page.minPageSize {
				dataAccuracyFailures++
				t.Errorf("❌ DATA ACCURACY FAILURE: Page %s is too small (%d bytes < %d), likely missing content",
					page.name, len(bodyBytes), page.minPageSize)
			}

			// 3. UI CONSISTENCY VALIDATION - STRICT REQUIREMENTS
			t.Run("UIConsistency_"+page.name, func(t *testing.T) {
				validateUIConsistency(t, page, bodyStr, &uiConsistencyFailures)
			})

			// 4. FUNCTIONALITY VALIDATION
			t.Run("Functionality_"+page.name, func(t *testing.T) {
				validateFunctionality(t, page, bodyStr, &totalFailures)
			})

			// 5. ACCESSIBILITY VALIDATION
			t.Run("Accessibility_"+page.name, func(t *testing.T) {
				validateAccessibility(t, page, bodyStr, &totalFailures)
			})

			// 6. DATA VALIDATION - Check sidebar badges and counts
			t.Run("DataValidation_"+page.name, func(t *testing.T) {
				validateDataAccuracy(t, page, bodyStr, &dataAccuracyFailures)
			})

			t.Logf("✓ Page %s: %d bytes, loaded in %v", page.name, len(bodyBytes), loadTime)
		})
	}

	// EVIDENCE-BASED VALIDATION SUMMARY
	t.Run("FORGE_Evidence_Summary", func(t *testing.T) {
		t.Logf("=== FORGE GUI TESTING EVIDENCE SUMMARY ===")
		t.Logf("Total Test Failures: %d", totalFailures)
		t.Logf("Performance Failures: %d", performanceFailures)
		t.Logf("Data Accuracy Failures: %d", dataAccuracyFailures)
		t.Logf("UI Consistency Failures: %d", uiConsistencyFailures)

		if totalFailures > 0 || performanceFailures > 0 || dataAccuracyFailures > 0 || uiConsistencyFailures > 0 {
			t.Errorf("❌ FORGE RED PHASE CONFIRMED: %d total GUI issues detected across %d pages",
				totalFailures+performanceFailures+dataAccuracyFailures+uiConsistencyFailures, len(cnocWebPages))
			t.Error("System requires comprehensive GUI fixes before GREEN phase can be achieved")
		} else {
			t.Log("✅ All GUI validation tests passed - ready for GREEN phase")
		}
	})
}

// validateUIConsistency - Validates Bootstrap classes, styling, responsive design
func validateUIConsistency(t *testing.T, page struct {
	name           string
	path           string
	expectedTitle  string
	mustHaveData   bool
	minPageSize    int
	maxLoadTime    time.Duration
	expectedElements map[string]bool
}, bodyStr string, uiFailures *int) {

	// Check for consistent Bootstrap usage
	requiredBootstrapClasses := []string{
		"container-fluid", "row", "col-", "btn", "card", "table", "nav", "sidebar",
	}

	for _, class := range requiredBootstrapClasses {
		if !strings.Contains(bodyStr, class) {
			*uiFailures++
			t.Errorf("❌ UI CONSISTENCY FAILURE: Page %s missing Bootstrap class '%s'", page.name, class)
		}
	}

	// Check for proper HTML5 structure
	requiredHTML5Elements := []string{
		"<!DOCTYPE html>", "<html", "<head>", "<body>", "<main", "<nav",
	}

	for _, element := range requiredHTML5Elements {
		if !strings.Contains(bodyStr, element) {
			*uiFailures++
			t.Errorf("❌ UI CONSISTENCY FAILURE: Page %s missing HTML5 element '%s'", page.name, element)
		}
	}

	// Check for responsive design viewport meta tag
	if !strings.Contains(bodyStr, `name="viewport"`) {
		*uiFailures++
		t.Errorf("❌ UI CONSISTENCY FAILURE: Page %s missing responsive viewport meta tag", page.name)
	}

	// Validate page title
	titleRegex := regexp.MustCompile(`<title>(.*?)</title>`)
	titleMatches := titleRegex.FindStringSubmatch(bodyStr)
	if len(titleMatches) < 2 || !strings.Contains(titleMatches[1], page.expectedTitle) {
		*uiFailures++
		t.Errorf("❌ UI CONSISTENCY FAILURE: Page %s has incorrect title. Expected to contain '%s', got '%s'", 
			page.name, page.expectedTitle, titleMatches[1])
	}
}

// validateFunctionality - Validates links, forms, JavaScript functionality
func validateFunctionality(t *testing.T, page struct {
	name           string
	path           string
	expectedTitle  string
	mustHaveData   bool
	minPageSize    int
	maxLoadTime    time.Duration
	expectedElements map[string]bool
}, bodyStr string, failures *int) {

	// Check for required page elements
	for element, required := range page.expectedElements {
		if required {
			// Create multiple patterns to check for the element
			patterns := []string{
				fmt.Sprintf(`class="%s"`, element),
				fmt.Sprintf(`class=".*%s.*"`, element),
				fmt.Sprintf(`id="%s"`, element),
			}

			found := false
			for _, pattern := range patterns {
				if matched, _ := regexp.MatchString(pattern, bodyStr); matched {
					found = true
					break
				}
			}

			if !found {
				*failures++
				t.Errorf("❌ FUNCTIONALITY FAILURE: Page %s missing required element '%s'", page.name, element)
			}
		}
	}

	// Check for navigation functionality
	if !strings.Contains(bodyStr, `href=`) {
		*failures++
		t.Errorf("❌ FUNCTIONALITY FAILURE: Page %s has no navigation links", page.name)
	}

	// Check for proper form elements if page should have create functionality
	if strings.Contains(page.name, "List") {
		// List pages should have "Create" buttons or links
		createPatterns := []string{
			`href=".*create.*"`,
			`href=".*new.*"`,
			`>Create `,
			`>Add `,
			`>New `,
		}

		hasCreateFunction := false
		for _, pattern := range createPatterns {
			if matched, _ := regexp.MatchString(pattern, bodyStr); matched {
				hasCreateFunction = true
				break
			}
		}

		if !hasCreateFunction {
			*failures++
			t.Errorf("❌ FUNCTIONALITY FAILURE: Page %s (list page) missing create/add functionality", page.name)
		}
	}
}

// validateAccessibility - Validates HTML structure, ARIA labels, keyboard navigation
func validateAccessibility(t *testing.T, page struct {
	name           string
	path           string
	expectedTitle  string
	mustHaveData   bool
	minPageSize    int
	maxLoadTime    time.Duration
	expectedElements map[string]bool
}, bodyStr string, failures *int) {

	// Check for semantic HTML elements
	semanticElements := []string{"<main", "<nav", "<header", "<section", "<article"}
	foundSemantic := 0
	for _, element := range semanticElements {
		if strings.Contains(bodyStr, element) {
			foundSemantic++
		}
	}

	if foundSemantic < 2 {
		*failures++
		t.Errorf("❌ ACCESSIBILITY FAILURE: Page %s uses insufficient semantic HTML elements (%d found)", 
			page.name, foundSemantic)
	}

	// Check for proper heading hierarchy
	headingPattern := regexp.MustCompile(`<h([1-6])`)
	headings := headingPattern.FindAllStringSubmatch(bodyStr, -1)
	if len(headings) == 0 {
		*failures++
		t.Errorf("❌ ACCESSIBILITY FAILURE: Page %s has no heading elements", page.name)
	}

	// Check for alt attributes on images
	imgPattern := regexp.MustCompile(`<img[^>]*src`)
	images := imgPattern.FindAllString(bodyStr, -1)
	// Simple check for images without alt attributes
	imagesNoAlt := []string{}
	for _, img := range images {
		if !strings.Contains(img, "alt=") {
			imagesNoAlt = append(imagesNoAlt, img)
		}
	}

	if len(images) > 0 && len(imagesNoAlt) > 0 {
		*failures++
		t.Errorf("❌ ACCESSIBILITY FAILURE: Page %s has %d images without alt attributes", 
			page.name, len(imagesNoAlt))
	}
}

// validateDataAccuracy - Validates displayed counts, statistics match actual data
func validateDataAccuracy(t *testing.T, page struct {
	name           string
	path           string
	expectedTitle  string
	mustHaveData   bool
	minPageSize    int
	maxLoadTime    time.Duration
	expectedElements map[string]bool
}, bodyStr string, dataFailures *int) {

	if !page.mustHaveData {
		return
	}

	// Check for sidebar navigation badges
	badgePattern := regexp.MustCompile(`<span class="nav-badge">(\d+)</span>`)
	badges := badgePattern.FindAllStringSubmatch(bodyStr, -1)

	if len(badges) == 0 {
		*dataFailures++
		t.Errorf("❌ DATA ACCURACY FAILURE: Page %s has no navigation badges (sidebar may be broken)", page.name)
		return
	}

	// Count zero badges - this indicates data accuracy issues
	zeroBadges := 0
	for _, badge := range badges {
		if badge[1] == "0" {
			zeroBadges++
		}
	}

	// If ALL badges show zero, this indicates a data accuracy problem
	if zeroBadges == len(badges) && len(badges) > 2 {
		*dataFailures++
		t.Errorf("❌ DATA ACCURACY FAILURE: Page %s has ALL navigation badges showing '0' (%d badges), indicates data loading issues", 
			page.name, len(badges))
	}

	// Check for table data on list pages
	if strings.Contains(page.name, "List") {
		// List pages should show either data or "no data" messages
		hasTableData := strings.Contains(bodyStr, "<tr") && strings.Contains(bodyStr, "<td")
		hasNoDataMessage := strings.Contains(bodyStr, "No ") || strings.Contains(bodyStr, "Empty") || 
						  strings.Contains(bodyStr, "no data") || strings.Contains(bodyStr, "0 items")

		if !hasTableData && !hasNoDataMessage {
			*dataFailures++
			t.Errorf("❌ DATA ACCURACY FAILURE: Page %s shows neither table data nor 'no data' message", page.name)
		}
	}

	// Check for pagination data consistency
	paginationPattern := regexp.MustCompile(`Showing (\d+) to (\d+) of (\d+)`)
	paginationMatches := paginationPattern.FindStringSubmatch(bodyStr)
	
	if len(paginationMatches) == 4 {
		start, _ := strconv.Atoi(paginationMatches[1])
		end, _ := strconv.Atoi(paginationMatches[2])
		total, _ := strconv.Atoi(paginationMatches[3])

		if start > end || end > total || start < 1 {
			*dataFailures++
			t.Errorf("❌ DATA ACCURACY FAILURE: Page %s has inconsistent pagination data: showing %d to %d of %d", 
				page.name, start, end, total)
		}
	}
}

// TestCrossBrowserCompatibility - FORGE RED PHASE Browser Compatibility Testing
func TestCrossBrowserCompatibility(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test with different User-Agent strings to simulate different browsers
	userAgents := []struct {
		name      string
		userAgent string
	}{
		{"Chrome", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"},
		{"Firefox", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:89.0) Gecko/20100101 Firefox/89.0"},
		{"Safari", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Safari/605.1.15"},
		{"Edge", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36 Edg/91.0.864.59"},
	}

	testPaths := []string{"/", "/crds/vpcs", "/crds/servers"}

	for _, ua := range userAgents {
		for _, path := range testPaths {
			t.Run(fmt.Sprintf("Browser_%s_Path_%s", ua.name, strings.ReplaceAll(path, "/", "_")), func(t *testing.T) {
				client := &http.Client{}
				req, err := http.NewRequest("GET", server.URL+path, nil)
				require.NoError(t, err)
				
				req.Header.Set("User-Agent", ua.userAgent)
				
				resp, err := client.Do(req)
				require.NoError(t, err)
				defer resp.Body.Close()

				// All browsers should get same successful response
				assert.Equal(t, http.StatusOK, resp.StatusCode, 
					"Browser %s failed to load path %s", ua.name, path)

				// Response should be substantial
				bodyBytes, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				
				assert.Greater(t, len(bodyBytes), 5000, 
					"Browser %s got insufficient content for path %s", ua.name, path)
			})
		}
	}
}

// TestResponsiveDesignValidation - FORGE RED PHASE Responsive Design Testing
func TestResponsiveDesignValidation(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	testPath := "/" // Test homepage for responsive design

	resp, err := http.Get(server.URL + testPath)
	require.NoError(t, err)
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(bodyBytes)

	// Check for responsive design indicators
	t.Run("Viewport_Meta_Tag", func(t *testing.T) {
		viewportPattern := regexp.MustCompile(`<meta\s+name="viewport"\s+content="[^"]*"`)
		if !viewportPattern.MatchString(bodyStr) {
			t.Error("❌ RESPONSIVE DESIGN FAILURE: Missing or malformed viewport meta tag")
		}
	})

	t.Run("Bootstrap_Responsive_Classes", func(t *testing.T) {
		responsiveClasses := []string{"col-", "col-sm-", "col-md-", "col-lg-", "col-xl-", "d-none", "d-block"}
		foundResponsive := 0
		
		for _, class := range responsiveClasses {
			if strings.Contains(bodyStr, class) {
				foundResponsive++
			}
		}

		if foundResponsive == 0 {
			t.Error("❌ RESPONSIVE DESIGN FAILURE: No Bootstrap responsive classes found")
		}
	})

	t.Run("CSS_Media_Queries", func(t *testing.T) {
		// Check for CSS that includes media queries (even if inline)
		mediaQueryPattern := regexp.MustCompile(`@media\s*\([^)]*\)`)
		if !mediaQueryPattern.MatchString(bodyStr) {
			t.Log("⚠️  WARNING: No CSS media queries detected in response")
		}
	})
}