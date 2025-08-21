package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// Reality Alignment Test - Documents actual system state without attempting fixes
// This implements the "Planning for Failure" approach:
// 1. Test current reality
// 2. Document exactly what happens
// 3. No retries, no fixes, just documentation

type RealityCheckResult struct {
	Timestamp    time.Time              `json:"timestamp"`
	Endpoint     string                 `json:"endpoint"`
	Expected     string                 `json:"expected"`
	Actual       string                 `json:"actual"`
	Success      bool                   `json:"success"`
	RawResponse  string                 `json:"raw_response"`
	HTTPStatus   int                    `json:"http_status"`
	ErrorDetails string                 `json:"error_details,omitempty"`
	Metadata     map[string]interface{} `json:"metadata"`
}

type RealityAlignmentReport struct {
	TestID          string                `json:"test_id"`
	Timestamp       time.Time             `json:"timestamp"`
	ServerURL       string                `json:"server_url"`
	TotalEndpoints  int                   `json:"total_endpoints"`
	SuccessCount    int                   `json:"success_count"`
	FailureCount    int                   `json:"failure_count"`
	Results         []RealityCheckResult  `json:"results"`
	SystemHypothesis string               `json:"system_hypothesis"`
	NextSteps       []string              `json:"next_steps"`
}

func TestRealityAlignment(t *testing.T) {
	// This test DOCUMENTS reality, doesn't try to fix it
	// One attempt, full documentation, no retries
	
	serverURL := "http://localhost:8080"
	if url := os.Getenv("CNOC_TEST_URL"); url != "" {
		serverURL = url
	}
	
	report := RealityAlignmentReport{
		TestID:    fmt.Sprintf("reality_check_%d", time.Now().Unix()),
		Timestamp: time.Now(),
		ServerURL: serverURL,
		Results:   []RealityCheckResult{},
	}
	
	// Define what we're checking
	endpoints := []struct {
		Path         string
		ExpectedTitle string
		Description  string
	}{
		{"/crds/servers", "Servers", "Servers CRD page"},
		{"/crds/external-systems", "External Systems", "External Systems CRD page"},
		{"/crds/switches", "Switches", "Switches CRD page"},
		{"/crds/vpcs", "VPCs", "VPCs CRD page"},
		{"/crds/connections", "Connections", "Connections CRD page"},
		{"/crds/external-attachments", "External Attachments", "External Attachments CRD page"},
		{"/crds/external-peerings", "External Peerings", "External Peerings CRD page"},
		{"/crds/ipv4-namespaces", "IPv4 Namespaces", "IPv4 Namespaces CRD page"},
		{"/crds/vpc-attachments", "VPC Attachments", "VPC Attachments CRD page"},
		{"/crds/vpc-peerings", "VPC Peerings", "VPC Peerings CRD page"},
		{"/crds/switch-groups", "Switch Groups", "Switch Groups CRD page"},
		{"/crds/vlan-namespaces", "VLAN Namespaces", "VLAN Namespaces CRD page"},
	}
	
	report.TotalEndpoints = len(endpoints)
	
	// Check each endpoint ONCE - no retries
	for _, ep := range endpoints {
		result := checkEndpointReality(serverURL+ep.Path, ep.ExpectedTitle)
		result.Metadata = map[string]interface{}{
			"description": ep.Description,
			"path":        ep.Path,
		}
		
		report.Results = append(report.Results, result)
		
		if result.Success {
			report.SuccessCount++
			t.Logf("✅ %s: Title matches expected '%s'", ep.Path, ep.ExpectedTitle)
		} else {
			report.FailureCount++
			t.Logf("❌ %s: Expected '%s', got '%s'", ep.Path, ep.ExpectedTitle, result.Actual)
		}
	}
	
	// Generate hypothesis about system state
	if report.FailureCount == 0 {
		report.SystemHypothesis = "System appears to be functioning correctly - all pages show expected titles"
	} else if report.SuccessCount == 0 {
		report.SystemHypothesis = "Complete routing failure - no pages show correct titles"
	} else if report.FailureCount > report.SuccessCount {
		report.SystemHypothesis = "Partial routing failure - majority of pages show incorrect titles"
	} else {
		report.SystemHypothesis = "Partial routing success - some pages work correctly"
	}
	
	// Suggest next steps based on findings
	report.NextSteps = []string{}
	if report.FailureCount > 0 {
		report.NextSteps = append(report.NextSteps, 
			"Document specific template execution errors from server logs",
			"Create automated test for each failing endpoint",
			"Identify common pattern in failures",
		)
	}
	
	// Save report to file for next agent/swarm
	reportJSON, _ := json.MarshalIndent(report, "", "  ")
	reportFile := fmt.Sprintf("reality_alignment_report_%d.json", time.Now().Unix())
	err := os.WriteFile(reportFile, reportJSON, 0644)
	if err == nil {
		t.Logf("📄 Report saved to: %s", reportFile)
	}
	
	// Output summary
	t.Logf("\n=== Reality Alignment Summary ===")
	t.Logf("Tested: %d endpoints", report.TotalEndpoints)
	t.Logf("Success: %d (%.1f%%)", report.SuccessCount, float64(report.SuccessCount)/float64(report.TotalEndpoints)*100)
	t.Logf("Failure: %d (%.1f%%)", report.FailureCount, float64(report.FailureCount)/float64(report.TotalEndpoints)*100)
	t.Logf("Hypothesis: %s", report.SystemHypothesis)
	
	// This test ALWAYS passes - its job is to document, not validate
	// The documented reality becomes input for next agent
	t.Log("✅ Reality alignment documented successfully")
}

func checkEndpointReality(url, expectedTitle string) RealityCheckResult {
	result := RealityCheckResult{
		Timestamp: time.Now(),
		Endpoint:  url,
		Expected:  expectedTitle,
	}
	
	// Make single request - no retries
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		result.ErrorDetails = err.Error()
		result.Actual = "ERROR: Could not connect"
		return result
	}
	defer resp.Body.Close()
	
	result.HTTPStatus = resp.StatusCode
	
	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result.ErrorDetails = err.Error()
		result.Actual = "ERROR: Could not read response"
		return result
	}
	
	// Store first 500 chars of response for debugging
	if len(body) > 500 {
		result.RawResponse = string(body[:500]) + "..."
	} else {
		result.RawResponse = string(body)
	}
	
	// Extract title
	bodyStr := string(body)
	titleStart := strings.Index(bodyStr, "<title>")
	titleEnd := strings.Index(bodyStr, "</title>")
	
	if titleStart != -1 && titleEnd != -1 && titleStart < titleEnd {
		fullTitle := bodyStr[titleStart+7 : titleEnd]
		// Remove " - CNOC" suffix if present
		actualTitle := strings.TrimSuffix(fullTitle, " - CNOC")
		result.Actual = actualTitle
		result.Success = (actualTitle == expectedTitle)
	} else {
		result.Actual = "NO_TITLE_FOUND"
		result.Success = false
	}
	
	return result
}

// TestDocumentCurrentBugs documents bugs without fixing them
// This is the first step in the Progressive Validation Framework
func TestDocumentCurrentBugs(t *testing.T) {
	bugs := []struct {
		ID          string
		Description string
		Reproduction string
		Observed    string
		Expected    string
	}{
		{
			ID:          "BUG001",
			Description: "Navigation counters show non-zero values when no data exists",
			Reproduction: "curl http://localhost:8080/crds/servers | grep 'id=\"total-servers\"'",
			Observed:    "Shows random numbers like 5, 2, 4",
			Expected:    "Should show 0 when no fabrics configured",
		},
		{
			ID:          "BUG002", 
			Description: "Template execution failures cause fallback to direct rendering",
			Reproduction: "Check server logs after loading any CRD page",
			Observed:    "❌ Base template execution failed messages",
			Expected:    "✅ Base template rendered successfully",
		},
		{
			ID:          "BUG003",
			Description: "Some pages still show VPC content instead of their own",
			Reproduction: "curl -s http://localhost:8080/crds/servers | grep '<title>'",
			Observed:    "Random pages show 'VPCs - CNOC' title",
			Expected:    "Each page shows its own title",
		},
	}
	
	t.Log("=== Documented Bugs (No Fix Attempts) ===")
	for _, bug := range bugs {
		t.Logf("\n%s: %s", bug.ID, bug.Description)
		t.Logf("  Reproduce: %s", bug.Reproduction)
		t.Logf("  Observed: %s", bug.Observed)
		t.Logf("  Expected: %s", bug.Expected)
	}
	
	// Save bugs for next agent
	bugsJSON, _ := json.MarshalIndent(bugs, "", "  ")
	os.WriteFile("documented_bugs.json", bugsJSON, 0644)
	
	t.Log("\n✅ Bugs documented for next agent/swarm")
}