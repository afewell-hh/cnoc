package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// LiveSystemTest validates actual running CNOC server behavior
// This is COMPREHENSIVE END-TO-END TESTING of the live system
type LiveSystemTest struct {
	baseURL string
	client  *http.Client
}

// NewLiveSystemTest creates a test client for the running CNOC server
func NewLiveSystemTest(baseURL string) *LiveSystemTest {
	return &LiveSystemTest{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// CRDPageTest defines what we expect from each CRD page
type CRDPageTest struct {
	Name                    string
	URL                     string
	ExpectedTitle          string
	ExpectedNavHighlight   string
	MetricIDs              []string
	ShouldHaveTable        bool
	ShouldHaveSidebar      bool
	ExpectedMetricValues   map[string]string // expected values when no data
}

// NavCounterTest validates sidebar counter behavior
type NavCounterTest struct {
	ClickURL        string
	ExpectedCounters map[string]string // nav item -> expected counter value
}

// TestLiveSystemComprehensive performs exhaustive validation of the live system
func TestLiveSystemComprehensive(t *testing.T) {
	lst := NewLiveSystemTest("http://localhost:8080")
	
	// Define all CRD page expectations
	crdPages := []CRDPageTest{
		{
			Name:                 "VPC List",
			URL:                  "/crds/vpcs",
			ExpectedTitle:        "VPCs - CNOC",
			ExpectedNavHighlight: "vpcs",
			MetricIDs:           []string{"total-vpcs", "active-vpcs", "vpc-peerings", "vpc-attachments"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-vpcs":      "0",
				"active-vpcs":     "0", 
				"vpc-peerings":    "0",
				"vpc-attachments": "0",
			},
		},
		{
			Name:                 "Connection List",
			URL:                  "/crds/connections",
			ExpectedTitle:        "Connections - CNOC",
			ExpectedNavHighlight: "connections",
			MetricIDs:           []string{"total-connections", "active-connections", "server-connections", "switch-connections"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-connections":  "0",
				"active-connections": "0",
				"server-connections": "0",
				"switch-connections": "0",
			},
		},
		{
			Name:                 "Switch List",
			URL:                  "/crds/switches",
			ExpectedTitle:        "Switches - CNOC",
			ExpectedNavHighlight: "switches",
			MetricIDs:           []string{"total-switches", "leaf-switches", "spine-switches", "mgmt-ips"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-switches": "0",
				"leaf-switches":  "0",
				"spine-switches": "0",
				"mgmt-ips":       "0",
			},
		},
		{
			Name:                 "Server List", 
			URL:                  "/crds/servers",
			ExpectedTitle:        "Servers - CNOC",
			ExpectedNavHighlight: "servers",
			MetricIDs:           []string{"total-servers", "active-servers", "bmc-connections", "vpc-attachments"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-servers":     "0",
				"active-servers":    "0",
				"bmc-connections":   "0",
				"vpc-attachments":   "0",
			},
		},
		{
			Name:                 "External Systems",
			URL:                  "/crds/external-systems",
			ExpectedTitle:        "External Systems - CNOC",
			ExpectedNavHighlight: "external-systems",
			MetricIDs:           []string{"total-external-systems", "active-external-connections", "bgp-peers", "external-attachments"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-external-systems":      "0",
				"active-external-connections": "0",
				"bgp-peers":                   "0",
				"external-attachments":        "0",
			},
		},
		{
			Name:                 "External Attachments",
			URL:                  "/crds/external-attachments",
			ExpectedTitle:        "External Attachments - CNOC",
			ExpectedNavHighlight: "external-attachments",
			MetricIDs:           []string{"total-external-attachments", "active-external-attachments", "bgp-connections", "static-routes"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-external-attachments":  "0",
				"active-external-attachments": "0",
				"bgp-connections":              "0",
				"static-routes":                "0",
			},
		},
		{
			Name:                 "External Peerings",
			URL:                  "/crds/external-peerings", 
			ExpectedTitle:        "External Peerings - CNOC",
			ExpectedNavHighlight: "external-peerings",
			MetricIDs:           []string{"total-external-peerings", "established-sessions", "routes-received", "routes-advertised"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-external-peerings": "0",
				"established-sessions":    "0",
				"routes-received":         "0",
				"routes-advertised":       "0",
			},
		},
		{
			Name:                 "IPv4 Namespaces",
			URL:                  "/crds/ipv4-namespaces",
			ExpectedTitle:        "IPv4 Namespaces - CNOC",
			ExpectedNavHighlight: "ipv4-namespaces",
			MetricIDs:           []string{"total-ipv4-namespaces", "active-subnets", "ip-allocations", "vpc-assignments"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-ipv4-namespaces": "0",
				"active-subnets":        "0",
				"ip-allocations":        "0",
				"vpc-assignments":       "0",
			},
		},
		{
			Name:                 "VPC Attachments",
			URL:                  "/crds/vpc-attachments",
			ExpectedTitle:        "VPC Attachments - CNOC",
			ExpectedNavHighlight: "vpc-attachments",
			MetricIDs:           []string{"total-vpc-attachments", "active-vpc-attachments", "untagged-attachments", "multi-vpc-servers"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-vpc-attachments":  "0",
				"active-vpc-attachments": "0",
				"untagged-attachments":   "0",
				"multi-vpc-servers":      "0",
			},
		},
		{
			Name:                 "VPC Peerings",
			URL:                  "/crds/vpc-peerings",
			ExpectedTitle:        "VPC Peerings - CNOC",
			ExpectedNavHighlight: "vpc-peerings",
			MetricIDs:           []string{"total-vpc-peerings", "active-vpc-peerings", "cross-fabric-peerings", "routes-exchanged"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-vpc-peerings":      "0",
				"active-vpc-peerings":     "0",
				"cross-fabric-peerings":   "0",
				"routes-exchanged":        "0",
			},
		},
		{
			Name:                 "Switch Groups", 
			URL:                  "/crds/switch-groups",
			ExpectedTitle:        "Switch Groups - CNOC",
			ExpectedNavHighlight: "switch-groups",
			MetricIDs:           []string{"total-switch-groups", "managed-switches", "applied-policies", "config-templates"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-switch-groups": "0",
				"managed-switches":    "0",
				"applied-policies":    "0",
				"config-templates":    "0",
			},
		},
		{
			Name:                 "VLAN Namespaces",
			URL:                  "/crds/vlan-namespaces",
			ExpectedTitle:        "VLAN Namespaces - CNOC",
			ExpectedNavHighlight: "vlan-namespaces",
			MetricIDs:           []string{"total-vlan-namespaces", "allocated-vlans", "available-vlans"},
			ShouldHaveTable:     true,
			ShouldHaveSidebar:   true,
			ExpectedMetricValues: map[string]string{
				"total-vlan-namespaces": "0",
				"allocated-vlans":       "0",
				"available-vlans":       "0",
			},
		},
	}

	// Test each page individually
	for _, page := range crdPages {
		t.Run("Page: "+page.Name, func(t *testing.T) {
			lst.testCRDPage(t, page)
		})
	}

	// Test navigation side effects (the bug you described)
	t.Run("Navigation Side Effects", func(t *testing.T) {
		lst.testNavigationSideEffects(t, crdPages)
	})

	// Test API endpoints 
	t.Run("API Validation", func(t *testing.T) {
		lst.testAPIEndpoints(t)
	})
}

// testCRDPage validates a single CRD page comprehensively
func (lst *LiveSystemTest) testCRDPage(t *testing.T, page CRDPageTest) {
	// Get the page
	resp, err := lst.client.Get(lst.baseURL + page.URL)
	require.NoError(t, err, "Failed to fetch %s", page.URL)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode, "Page %s returned wrong status", page.URL)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err, "Failed to read response body for %s", page.URL)
	bodyStr := string(body)

	// 1. Title validation
	if !strings.Contains(bodyStr, page.ExpectedTitle) {
		t.Errorf("❌ TITLE FAIL: %s should have title '%s' but got different title", page.URL, page.ExpectedTitle)
		// Extract actual title
		titleMatch := regexp.MustCompile(`<title>([^<]+)</title>`).FindStringSubmatch(bodyStr)
		if len(titleMatch) > 1 {
			t.Errorf("   Actual title: '%s'", titleMatch[1])
		}
	}

	// 2. Sidebar validation
	if page.ShouldHaveSidebar {
		hasSidebar := strings.Contains(bodyStr, `<nav class="sidebar"`) && strings.Contains(bodyStr, `</nav>`)
		require.True(t, hasSidebar, "❌ SIDEBAR FAIL: %s missing sidebar", page.URL)
	}

	// 3. Main content validation
	hasMainContent := strings.Contains(bodyStr, `<main class="main-content"`) && strings.Contains(bodyStr, `</main>`)
	require.True(t, hasMainContent, "❌ CONTENT FAIL: %s missing main content", page.URL)

	// 4. Table validation
	if page.ShouldHaveTable {
		hasTable := strings.Contains(bodyStr, `<table`) && strings.Contains(bodyStr, `</table>`)
		require.True(t, hasTable, "❌ TABLE FAIL: %s missing data table", page.URL)
	}

	// 5. Metric validation (the core issue you identified)
	for _, metricID := range page.MetricIDs {
		expectedValue := page.ExpectedMetricValues[metricID]
		actualValue := lst.extractMetricValue(bodyStr, metricID)
		
		if expectedValue != "" && actualValue != expectedValue {
			t.Errorf("❌ METRIC FAIL: %s metric '%s' shows '%s' but should show '%s'", 
				page.URL, metricID, actualValue, expectedValue)
		}
	}

	// 6. Complete HTML validation
	isCompleteHTML := strings.HasPrefix(bodyStr, "<!DOCTYPE html>") && 
					  strings.HasSuffix(strings.TrimSpace(bodyStr), "</html>")
	require.True(t, isCompleteHTML, "❌ HTML FAIL: %s has incomplete HTML structure", page.URL)

	// 7. Navigation highlight validation
	// The nav item for this page should be highlighted/active
	navPattern := fmt.Sprintf(`class="[^"]*active[^"]*"[^>]*href="[^"]*%s"`, regexp.QuoteMeta(page.URL))
	hasActiveNav := regexp.MustCompile(navPattern).MatchString(bodyStr)
	if !hasActiveNav {
		t.Errorf("❌ NAV FAIL: %s nav item not highlighted as active", page.URL)
	}

	t.Logf("✅ Page %s passed all validations", page.URL)
}

// testNavigationSideEffects validates the complex interaction bug you described  
func (lst *LiveSystemTest) testNavigationSideEffects(t *testing.T, pages []CRDPageTest) {
	// Navigate through each page and validate that:
	// 1. Only the correct page content is shown
	// 2. Only the correct nav item is highlighted
	// 3. Metrics don't change unexpectedly
	// 4. No cross-page contamination

	for i, page := range pages {
		t.Run(fmt.Sprintf("Navigation_%d_%s", i, page.Name), func(t *testing.T) {
			// Get the page
			resp, err := lst.client.Get(lst.baseURL + page.URL)
			require.NoError(t, err)
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)

			// Validate this page isn't showing content from other pages
			for _, otherPage := range pages {
				if otherPage.URL == page.URL {
					continue // Skip self
				}

				// Check that this page doesn't have the wrong title
				if strings.Contains(bodyStr, otherPage.ExpectedTitle) {
					t.Errorf("❌ CONTAMINATION: %s shows title from %s", page.URL, otherPage.URL)
				}

				// Check that other pages' nav items aren't highlighted  
				otherNavPattern := fmt.Sprintf(`class="[^"]*active[^"]*"[^>]*href="[^"]*%s"`, regexp.QuoteMeta(otherPage.URL))
				if regexp.MustCompile(otherNavPattern).MatchString(bodyStr) {
					t.Errorf("❌ NAV CONTAMINATION: %s has %s nav item highlighted", page.URL, otherPage.URL)
				}
			}

			// Extract all nav counters on this page
			navCounters := lst.extractNavCounters(bodyStr)
			t.Logf("Page %s nav counters: %v", page.URL, navCounters)
			
			// All counters should be zero when no data is configured
			for navItem, counter := range navCounters {
				if counter != "0" && counter != "" {
					t.Errorf("❌ COUNTER FAIL: %s shows nav counter %s='%s' but should be '0'", 
						page.URL, navItem, counter)
				}
			}
		})
	}
}

// testAPIEndpoints validates backend API consistency
func (lst *LiveSystemTest) testAPIEndpoints(t *testing.T) {
	// Test dashboard API
	resp, err := lst.client.Get(lst.baseURL + "/api/v1/dashboard/stats")
	require.NoError(t, err)
	defer resp.Body.Close()

	var stats map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&stats)
	require.NoError(t, err)

	// All counts should be zero when no data exists
	expectedZeroFields := []string{
		"fabric_count", "crd_count", "in_sync_count", "drift_count",
		"vpc_count", "switch_count", "connection_count",
	}

	for _, field := range expectedZeroFields {
		if value, exists := stats[field]; exists {
			var numValue float64
			switch v := value.(type) {
			case float64:
				numValue = v
			case int:
				numValue = float64(v)
			}
			
			if numValue != 0 {
				t.Errorf("❌ API FAIL: dashboard field '%s' shows %.0f but should be 0", field, numValue)
			}
		}
	}
}

// extractMetricValue extracts a metric value from HTML by ID
func (lst *LiveSystemTest) extractMetricValue(html, metricID string) string {
	pattern := `id="` + regexp.QuoteMeta(metricID) + `"[^>]*>([^<]+)<`
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(html)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}

// extractNavCounters extracts all navigation counters from the sidebar
func (lst *LiveSystemTest) extractNavCounters(html string) map[string]string {
	counters := make(map[string]string)
	
	// Look for nav badge patterns like <span class="nav-badge">5</span>
	badgePattern := `<span[^>]*class="[^"]*nav-badge[^"]*"[^>]*>([^<]+)</span>`
	_ = regexp.MustCompile(badgePattern) // For future use
	
	// Also look for nav items with hrefs to associate counters
	navPattern := `href="([^"]*crds/[^"]*)"[^>]*>.*?<span[^>]*class="[^"]*nav-badge[^"]*"[^>]*>([^<]+)</span>`
	navRe := regexp.MustCompile(navPattern)
	navMatches := navRe.FindAllStringSubmatch(html, -1)
	
	for _, match := range navMatches {
		if len(match) >= 3 {
			url := match[1]
			counter := strings.TrimSpace(match[2])
			counters[url] = counter
		}
	}
	
	return counters
}

// Helper function to run this test against a live server
func TestLiveSystemIntegration(t *testing.T) {
	// Skip if no server is running
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://localhost:8080/health")
	if err != nil {
		t.Skip("No CNOC server running on localhost:8080")
		return
	}
	resp.Body.Close()
	
	// Run comprehensive validation
	TestLiveSystemComprehensive(t)
}