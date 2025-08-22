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
	
	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/stretchr/testify/require"
)

// AGTF Builder/Breaker scoring system
type AGTFScore struct {
	BuilderPoints int // Points for successful validation
	BreakerPoints int // Points for catching failures
	TestName      string
	Details       []string
}

var testScores []AGTFScore

// Helper function to record AGTF scores
func recordAGTFScore(score AGTFScore) {
	testScores = append(testScores, score)
}

// TestVPCTableVNIFieldDisplay validates VNI column shows actual integer values
func TestVPCTableVNIFieldDisplay(t *testing.T) {
	// FORGE Red Phase: Define expected VNI values (tests MUST FAIL until data is fixed)
	expectedVNIs := []int{1000, 2000} // These are the DESIRED values, not current broken state
	
	score := AGTFScore{TestName: "VNI Field Display", Details: []string{}}
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err, "Failed to create web handler")
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	// Make request to VPC list page
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err, "Failed to get VPC list page")
	defer resp.Body.Close()
	
	// Read response body
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err, "Failed to read response body")
	bodyStr := string(bodyBytes)
	
	// Log full response for debugging
	t.Logf("VPC Page Response Length: %d bytes", len(bodyStr))
	
	// Extract VNI values from table
	vniPattern := regexp.MustCompile(`<td[^>]*class="[^"]*vni[^"]*"[^>]*>([^<]*)</td>`)
	vniMatches := vniPattern.FindAllStringSubmatch(bodyStr, -1)
	
	if len(vniMatches) == 0 {
		// Try alternate pattern for VNI data
		vniPattern = regexp.MustCompile(`>(\d{4})<.*(?:badge|vni)`)
		vniMatches = vniPattern.FindAllStringSubmatch(bodyStr, -1)
	}
	
	t.Logf("Found %d VNI matches in page content", len(vniMatches))
	
	actualVNIs := []int{}
	for _, match := range vniMatches {
		if len(match) > 1 {
			vniText := strings.TrimSpace(match[1])
			t.Logf("Raw VNI text found: '%s'", vniText)
			
			if vniText == "" {
				score.BreakerPoints += 20 // Caught empty VNI field
				score.Details = append(score.Details, "Caught empty VNI field (+20 Breaker)")
				t.Errorf("VNI field is empty - CRITICAL DATA ISSUE")
				continue
			}
			
			vni, err := strconv.Atoi(vniText)
			if err != nil {
				score.BreakerPoints += 12 // Caught invalid format
				score.Details = append(score.Details, fmt.Sprintf("Caught invalid VNI format '%s' (+12 Breaker)", vniText))
				t.Errorf("VNI field contains non-integer value: %s", vniText)
				continue
			}
			
			actualVNIs = append(actualVNIs, vni)
			score.BuilderPoints += 10 // Valid VNI data found
			score.Details = append(score.Details, fmt.Sprintf("Valid VNI %d found (+10 Builder)", vni))
		}
	}
	
	// Validate expected VNIs are present
	for _, expectedVNI := range expectedVNIs {
		found := false
		for _, actualVNI := range actualVNIs {
			if actualVNI == expectedVNI {
				found = true
				break
			}
		}
		
		if found {
			score.BuilderPoints += 15 // Expected data correctly found
			score.Details = append(score.Details, fmt.Sprintf("Expected VNI %d correctly found (+15 Builder)", expectedVNI))
		} else {
			score.BreakerPoints += 25 // Missing expected data caught
			score.Details = append(score.Details, fmt.Sprintf("Missing expected VNI %d (+25 Breaker)", expectedVNI))
			t.Errorf("Expected VNI %d not found in table. Found VNIs: %v", expectedVNI, actualVNIs)
		}
	}
	
	recordAGTFScore(score)
	
	// FORGE Evidence Collection: Log what was expected vs actual
	t.Logf("Expected VNIs: %v", expectedVNIs)
	t.Logf("Actual VNIs found: %v", actualVNIs)
	t.Logf("AGTF Score - Builder: %d, Breaker: %d", score.BuilderPoints, score.BreakerPoints)
}

// TestVNIRangeValidation validates VNI values are in reasonable range
func TestVNIRangeValidation(t *testing.T) {
	// FORGE Red Phase: VNI values should be 1000-9999 range
	minVNI, maxVNI := 1000, 9999
	
	score := AGTFScore{TestName: "VNI Range Validation", Details: []string{}}
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	// Get VPC page
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(bodyBytes)
	
	// Extract all numeric values that could be VNIs
	vniPattern := regexp.MustCompile(`\b(\d{3,4})\b`)
	matches := vniPattern.FindAllStringSubmatch(bodyStr, -1)
	
	for _, match := range matches {
		if len(match) > 1 {
			vni, err := strconv.Atoi(match[1])
			if err != nil {
				continue
			}
			
			// Check if this looks like a VNI (in valid range)
			if vni >= minVNI && vni <= maxVNI {
				score.BuilderPoints += 5 // Valid range VNI found
				score.Details = append(score.Details, fmt.Sprintf("VNI %d in valid range (+5 Builder)", vni))
				t.Logf("Valid VNI found: %d", vni)
			} else if vni < 100 || vni > 99999 {
				// Likely not a VNI, skip
				continue
			} else {
				score.BreakerPoints += 12 // Invalid range VNI caught
				score.Details = append(score.Details, fmt.Sprintf("VNI %d outside valid range (+12 Breaker)", vni))
				t.Errorf("VNI %d outside valid range %d-%d", vni, minVNI, maxVNI)
			}
		}
	}
	
	recordAGTFScore(score)
	t.Logf("AGTF Score - Builder: %d, Breaker: %d", score.BuilderPoints, score.BreakerPoints)
}

// TestVNIEnvironmentBadges validates VNI badges show correct environment indicators
func TestVNIEnvironmentBadges(t *testing.T) {
	// FORGE Red Phase: VNI badges should show environment (Dev/Stage/Prod)
	expectedEnvironments := []string{"Dev", "Stage", "Prod", "Production", "Development"}
	
	score := AGTFScore{TestName: "VNI Environment Badges", Details: []string{}}
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(bodyBytes)
	
	// Look for environment badges associated with VNIs
	badgePattern := regexp.MustCompile(`<span[^>]*class="[^"]*badge[^"]*"[^>]*>([^<]*)</span>`)
	badges := badgePattern.FindAllStringSubmatch(bodyStr, -1)
	
	environmentBadgesFound := 0
	for _, badge := range badges {
		if len(badge) > 1 {
			badgeText := strings.TrimSpace(badge[1])
			for _, env := range expectedEnvironments {
				if strings.Contains(strings.ToLower(badgeText), strings.ToLower(env)) {
					environmentBadgesFound++
					score.BuilderPoints += 8 // Environment badge found
					score.Details = append(score.Details, fmt.Sprintf("Environment badge '%s' found (+8 Builder)", badgeText))
					t.Logf("Environment badge found: %s", badgeText)
					break
				}
			}
		}
	}
	
	if environmentBadgesFound == 0 {
		score.BreakerPoints += 15 // Missing environment badges caught
		score.Details = append(score.Details, "No environment badges found (+15 Breaker)")
		t.Errorf("No environment badges found for VNIs")
	}
	
	recordAGTFScore(score)
	t.Logf("AGTF Score - Builder: %d, Breaker: %d", score.BuilderPoints, score.BreakerPoints)
}

// TestIPv4NamespaceFieldDisplay validates IPv4 namespace column shows actual namespace names
func TestIPv4NamespaceFieldDisplay(t *testing.T) {
	// FORGE Red Phase: IPv4 namespace should show actual names
	expectedNamespacePatterns := []string{"production", "dev", "staging", "network", "namespace"}
	
	score := AGTFScore{TestName: "IPv4 Namespace Display", Details: []string{}}
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(bodyBytes)
	
	// Look for IPv4 namespace column data
	namespacePattern := regexp.MustCompile(`<td[^>]*class="[^"]*namespace[^"]*"[^>]*>([^<]*)</td>`)
	namespaceMatches := namespacePattern.FindAllStringSubmatch(bodyStr, -1)
	
	if len(namespaceMatches) == 0 {
		// Try alternate patterns
		namespacePattern = regexp.MustCompile(`IPv4.*?:\s*([a-zA-Z0-9-_]+)`)
		namespaceMatches = namespacePattern.FindAllStringSubmatch(bodyStr, -1)
	}
	
	namespacesFound := []string{}
	for _, match := range namespaceMatches {
		if len(match) > 1 {
			namespaceText := strings.TrimSpace(match[1])
			t.Logf("Namespace text found: '%s'", namespaceText)
			
			if namespaceText == "" {
				score.BreakerPoints += 20 // Caught empty namespace field
				score.Details = append(score.Details, "Caught empty namespace field (+20 Breaker)")
				t.Errorf("IPv4 Namespace field is empty - CRITICAL DATA ISSUE")
				continue
			}
			
			namespacesFound = append(namespacesFound, namespaceText)
			score.BuilderPoints += 10 // Valid namespace data found
			score.Details = append(score.Details, fmt.Sprintf("Valid namespace '%s' found (+10 Builder)", namespaceText))
		}
	}
	
	// Validate expected namespace patterns are present
	patternsFound := 0
	for _, pattern := range expectedNamespacePatterns {
		for _, namespace := range namespacesFound {
			if strings.Contains(strings.ToLower(namespace), pattern) {
				patternsFound++
				score.BuilderPoints += 8 // Expected pattern found
				score.Details = append(score.Details, fmt.Sprintf("Expected pattern '%s' found in '%s' (+8 Builder)", pattern, namespace))
				break
			}
		}
	}
	
	if patternsFound == 0 {
		score.BreakerPoints += 25 // Missing expected patterns caught
		score.Details = append(score.Details, "No expected namespace patterns found (+25 Breaker)")
		t.Errorf("No expected namespace patterns found. Found namespaces: %v", namespacesFound)
	}
	
	recordAGTFScore(score)
	t.Logf("Expected namespace patterns: %v", expectedNamespacePatterns)
	t.Logf("Actual namespaces found: %v", namespacesFound)
	t.Logf("AGTF Score - Builder: %d, Breaker: %d", score.BuilderPoints, score.BreakerPoints)
}

// TestFabricFieldDisplay validates Fabric column shows actual fabric names/IDs
func TestFabricFieldDisplay(t *testing.T) {
	// FORGE Red Phase: Fabric field should show actual fabric names
	expectedFabricNames := []string{"Main Fabric", "Production Fabric", "fabric-1", "prod-fabric"}
	
	score := AGTFScore{TestName: "Fabric Field Display", Details: []string{}}
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(bodyBytes)
	
	// Look for fabric column data
	fabricPattern := regexp.MustCompile(`<td[^>]*class="[^"]*fabric[^"]*"[^>]*>([^<]*)</td>`)
	fabricMatches := fabricPattern.FindAllStringSubmatch(bodyStr, -1)
	
	if len(fabricMatches) == 0 {
		// Try alternate patterns for fabric links
		fabricPattern = regexp.MustCompile(`<a[^>]*href="[^"]*fabric[^"]*"[^>]*>([^<]*)</a>`)
		fabricMatches = fabricPattern.FindAllStringSubmatch(bodyStr, -1)
	}
	
	fabricsFound := []string{}
	for _, match := range fabricMatches {
		if len(match) > 1 {
			fabricText := strings.TrimSpace(match[1])
			t.Logf("Fabric text found: '%s'", fabricText)
			
			if fabricText == "" {
				score.BreakerPoints += 20 // Caught empty fabric field
				score.Details = append(score.Details, "Caught empty fabric field (+20 Breaker)")
				t.Errorf("Fabric field is empty - CRITICAL DATA ISSUE")
				continue
			}
			
			fabricsFound = append(fabricsFound, fabricText)
			score.BuilderPoints += 10 // Valid fabric data found
			score.Details = append(score.Details, fmt.Sprintf("Valid fabric '%s' found (+10 Builder)", fabricText))
		}
	}
	
	// Validate expected fabric names are present
	expectedFound := 0
	for _, expectedFabric := range expectedFabricNames {
		for _, actualFabric := range fabricsFound {
			if strings.Contains(actualFabric, expectedFabric) {
				expectedFound++
				score.BuilderPoints += 15 // Expected fabric found
				score.Details = append(score.Details, fmt.Sprintf("Expected fabric '%s' found (+15 Builder)", expectedFabric))
				break
			}
		}
	}
	
	if expectedFound == 0 {
		score.BreakerPoints += 25 // Missing expected fabrics caught
		score.Details = append(score.Details, "No expected fabric names found (+25 Breaker)")
		t.Errorf("No expected fabric names found. Found fabrics: %v", fabricsFound)
	}
	
	recordAGTFScore(score)
	t.Logf("Expected fabric names: %v", expectedFabricNames)
	t.Logf("Actual fabrics found: %v", fabricsFound)
	t.Logf("AGTF Score - Builder: %d, Breaker: %d", score.BuilderPoints, score.BreakerPoints)
}

// TestFabricLinkFunctionality validates fabric links are clickable and valid
func TestFabricLinkFunctionality(t *testing.T) {
	// FORGE Red Phase: Fabric links should be functional
	score := AGTFScore{TestName: "Fabric Link Functionality", Details: []string{}}
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(bodyBytes)
	
	// Look for fabric links
	linkPattern := regexp.MustCompile(`<a[^>]*href="([^"]*fabric[^"]*)"[^>]*>([^<]*)</a>`)
	linkMatches := linkPattern.FindAllStringSubmatch(bodyStr, -1)
	
	validLinksFound := 0
	for _, match := range linkMatches {
		if len(match) > 2 {
			linkURL := match[1]
			linkText := strings.TrimSpace(match[2])
			
			t.Logf("Fabric link found: %s -> %s", linkText, linkURL)
			
			if linkURL == "" {
				score.BreakerPoints += 15 // Caught broken link
				score.Details = append(score.Details, fmt.Sprintf("Caught broken link for '%s' (+15 Breaker)", linkText))
				t.Errorf("Fabric link has empty URL: %s", linkText)
				continue
			}
			
			// Test if link is accessible (basic validation)
			if strings.HasPrefix(linkURL, "/") && !strings.Contains(linkURL, "#") {
				validLinksFound++
				score.BuilderPoints += 8 // Valid link found
				score.Details = append(score.Details, fmt.Sprintf("Valid fabric link found '%s' (+8 Builder)", linkText))
			}
		}
	}
	
	if validLinksFound == 0 {
		score.BreakerPoints += 20 // No valid links caught
		score.Details = append(score.Details, "No valid fabric links found (+20 Breaker)")
		t.Errorf("No valid fabric links found")
	}
	
	recordAGTFScore(score)
	t.Logf("Valid fabric links found: %d", validLinksFound)
	t.Logf("AGTF Score - Builder: %d, Breaker: %d", score.BuilderPoints, score.BreakerPoints)
}

// TestVPCCountAccuracy validates VPC count statistics match actual table row count
func TestVPCCountAccuracy(t *testing.T) {
	// FORGE Red Phase: VPC count should match actual table rows
	score := AGTFScore{TestName: "VPC Count Accuracy", Details: []string{}}
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(bodyBytes)
	
	// Count actual VPC table rows
	rowPattern := regexp.MustCompile(`<tr[^>]*>.*?vpc.*?</tr>`)
	rowMatches := rowPattern.FindAllString(bodyStr, -1)
	actualRowCount := len(rowMatches)
	
	// Alternative counting method - look for VPC IDs
	if actualRowCount == 0 {
		vpcIdPattern := regexp.MustCompile(`vpc-\d+`)
		vpcIdMatches := vpcIdPattern.FindAllString(bodyStr, -1)
		actualRowCount = len(vpcIdMatches)
	}
	
	t.Logf("Actual VPC rows found in table: %d", actualRowCount)
	
	// Find displayed VPC count statistics
	statsPattern := regexp.MustCompile(`(?i)(?:total\s+)?vpcs?[^0-9]*(\d+)`)
	statsMatches := statsPattern.FindAllStringSubmatch(bodyStr, -1)
	
	for _, match := range statsMatches {
		if len(match) > 1 {
			displayedCount, err := strconv.Atoi(match[1])
			if err != nil {
				continue
			}
			
			t.Logf("Displayed VPC count: %d", displayedCount)
			
			if displayedCount == actualRowCount {
				score.BuilderPoints += 15 // Accurate count found
				score.Details = append(score.Details, fmt.Sprintf("Accurate VPC count %d matches table rows (+15 Builder)", displayedCount))
			} else {
				score.BreakerPoints += 25 // Count mismatch caught
				score.Details = append(score.Details, fmt.Sprintf("VPC count mismatch: displayed %d vs actual %d (+25 Breaker)", displayedCount, actualRowCount))
				t.Errorf("VPC count mismatch: displayed %d, actual table rows %d", displayedCount, actualRowCount)
			}
		}
	}
	
	recordAGTFScore(score)
	t.Logf("AGTF Score - Builder: %d, Breaker: %d", score.BuilderPoints, score.BreakerPoints)
}

// TestStatsVsTableConsistency validates statistics are consistent with table content
func TestStatsVsTableConsistency(t *testing.T) {
	// FORGE Red Phase: All stats should match actual table data
	score := AGTFScore{TestName: "Stats vs Table Consistency", Details: []string{}}
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(bodyBytes)
	
	// Count active vs inactive VPCs in table
	activePattern := regexp.MustCompile(`(?i)status.*?active`)
	activeMatches := activePattern.FindAllString(bodyStr, -1)
	actualActiveCount := len(activeMatches)
	
	// Find all VPCs and subtract active to get inactive
	totalVPCPattern := regexp.MustCompile(`vpc-\d+`)
	totalVPCs := totalVPCPattern.FindAllString(bodyStr, -1)
	actualTotalCount := len(totalVPCs)
	actualInactiveCount := actualTotalCount - actualActiveCount
	
	t.Logf("Actual counts - Total: %d, Active: %d, Inactive: %d", actualTotalCount, actualActiveCount, actualInactiveCount)
	
	// Find displayed statistics
	statsPattern := regexp.MustCompile(`(?i)(?:active|total).*?(\d+)`)
	statsMatches := statsPattern.FindAllStringSubmatch(bodyStr, -1)
	
	consistencyErrors := 0
	for _, match := range statsMatches {
		if len(match) > 1 {
			displayedStat, err := strconv.Atoi(match[1])
			if err != nil {
				continue
			}
			
			// Check if displayed stat matches any of our actual counts
			if displayedStat == actualTotalCount || displayedStat == actualActiveCount || displayedStat == actualInactiveCount {
				score.BuilderPoints += 10 // Consistent stat found
				score.Details = append(score.Details, fmt.Sprintf("Consistent stat %d found (+10 Builder)", displayedStat))
			} else {
				consistencyErrors++
				score.BreakerPoints += 12 // Inconsistent stat caught
				score.Details = append(score.Details, fmt.Sprintf("Inconsistent stat %d caught (+12 Breaker)", displayedStat))
			}
		}
	}
	
	if consistencyErrors > 0 {
		t.Errorf("Found %d statistics inconsistencies with actual table data", consistencyErrors)
	} else {
		score.BuilderPoints += 20 // All stats consistent
		score.Details = append(score.Details, "All statistics consistent with table data (+20 Builder)")
	}
	
	recordAGTFScore(score)
	t.Logf("AGTF Score - Builder: %d, Breaker: %d", score.BuilderPoints, score.BreakerPoints)
}

// TestAGTFScoreReporting generates final AGTF score report
func TestAGTFScoreReporting(t *testing.T) {
	// This test runs last and reports all AGTF scores
	totalBuilder := 0
	totalBreaker := 0
	
	t.Log("\n=== AGTF BUILDER/BREAKER SCORE REPORT ===")
	t.Log("Test Name | Builder Points | Breaker Points | Details")
	t.Log("----------|----------------|----------------|---------")
	
	for _, score := range testScores {
		t.Logf("%-20s | %8d | %8d | %s", score.TestName, score.BuilderPoints, score.BreakerPoints, strings.Join(score.Details, ", "))
		totalBuilder += score.BuilderPoints
		totalBreaker += score.BreakerPoints
	}
	
	t.Log("----------|----------------|----------------|")
	t.Logf("%-20s | %8d | %8d |", "TOTAL", totalBuilder, totalBreaker)
	
	// Calculate effectiveness score
	totalScore := totalBuilder + totalBreaker
	if totalScore > 0 {
		builderRatio := float64(totalBuilder) / float64(totalScore) * 100
		breakerRatio := float64(totalBreaker) / float64(totalScore) * 100
		t.Logf("\nEffectiveness: %.1f%% Builder, %.1f%% Breaker", builderRatio, breakerRatio)
		
		if breakerRatio > 60 {
			t.Log("RESULT: High failure detection - VPC data issues confirmed")
		} else if builderRatio > 70 {
			t.Log("RESULT: High validation success - VPC data mostly working")
		} else {
			t.Log("RESULT: Mixed results - VPC data partially functional")
		}
	}
	
	t.Log("=== END AGTF REPORT ===\n")
}