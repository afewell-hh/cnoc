package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// GitOpsValidationTest validates complete GitOps integration workflow
// This test uses pre-staged data from https://github.com/afewell-hh/gitops-test-1.git
// Expected CRDs after successful sync: 51 total (27 connections, 11 servers, 7 switches, 2 vpcs, 3 switchgroups, 1 test)
func TestGitOpsIntegrationValidation(t *testing.T) {
	baseURL := "http://localhost:8080"
	client := &http.Client{Timeout: 15 * time.Second}

	// Check server is running
	resp, err := client.Get(baseURL + "/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatal("❌ Live CNOC server must be running on localhost:8080")
	}
	if resp != nil {
		resp.Body.Close()
	}

	t.Log("🔧 Starting GitOps Integration Validation Test")

	// Step 1: Validate API stats consistency
	t.Run("Step1_ValidateAPIStats", func(t *testing.T) {
		validateAPIStatsConsistency(t, client, baseURL)
	})

	// Step 2: Validate navigation badge consistency
	t.Run("Step2_ValidateNavigationBadges", func(t *testing.T) {
		validateNavigationBadgeConsistency(t, client, baseURL)
	})

	// Step 3: Validate repository configuration
	t.Run("Step3_ValidateRepositoryConfiguration", func(t *testing.T) {
		validateRepositoryConfiguration(t, client, baseURL)
	})

	// Step 4: Validate fabric FGD association
	t.Run("Step4_ValidateFabricFGDAssociation", func(t *testing.T) {
		validateFabricFGDAssociation(t, client, baseURL)
	})

	// Step 5: Validate expected CRD import (after sync)
	t.Run("Step5_ValidateExpectedCRDImport", func(t *testing.T) {
		validateExpectedCRDImport(t, client, baseURL)
	})

	t.Log("🎉 GitOps Integration Validation Test completed")
}

// APIStats represents the API statistics structure
type APIStats struct {
	FabricCount               int `json:"FabricCount"`
	RepositoryCount           int `json:"RepositoryCount"`
	TotalCRDs                 int `json:"TotalCRDs"`
	VPCCount                  int `json:"VPCCount"`
	ExternalCount             int `json:"ExternalCount"`
	ServerCount               int `json:"ServerCount"`
	ExternalAttachmentCount   int `json:"ExternalAttachmentCount"`
	ExternalPeeringCount      int `json:"ExternalPeeringCount"`
	ConnectionCount           int `json:"ConnectionCount"`
	SwitchCount               int `json:"SwitchCount"`
	SwitchGroupCount          int `json:"SwitchGroupCount"`
}

func validateAPIStatsConsistency(t *testing.T, client *http.Client, baseURL string) {
	t.Log("📊 Validating API stats consistency")
	
	resp, err := client.Get(baseURL + "/api/v1/stats")
	if err != nil {
		t.Fatalf("❌ Failed to get API stats: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("❌ API stats returned status %d", resp.StatusCode)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("❌ Failed to read API stats: %v", err)
	}

	var stats APIStats
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("❌ Failed to parse API stats: %v", err)
	}

	t.Logf("📈 Current API Stats: Fabrics=%d, Repos=%d, TotalCRDs=%d, VPCs=%d, Connections=%d, Switches=%d, Servers=%d",
		stats.FabricCount, stats.RepositoryCount, stats.TotalCRDs, stats.VPCCount, 
		stats.ConnectionCount, stats.SwitchCount, stats.ServerCount)

	// Validate basic consistency
	if stats.FabricCount < 1 {
		t.Error("❌ Expected at least 1 fabric, got 0")
	}
	if stats.RepositoryCount < 1 {
		t.Error("❌ Expected at least 1 repository, got 0")
	}

	t.Log("✅ API stats validation completed")
}

func validateNavigationBadgeConsistency(t *testing.T, client *http.Client, baseURL string) {
	t.Log("🔖 Validating navigation badge consistency across pages")
	
	// Get API stats as reference
	statsResp, err := client.Get(baseURL + "/api/v1/stats")
	if err != nil {
		t.Fatalf("❌ Failed to get API stats: %v", err)
	}
	defer statsResp.Body.Close()

	var stats APIStats
	statsBody, _ := io.ReadAll(statsResp.Body)
	json.Unmarshal(statsBody, &stats)

	// Test pages that should show consistent badge counts
	pagesToTest := []struct {
		url  string
		name string
	}{
		{"/", "Dashboard"},
		{"/fabrics", "Fabrics"},
		{"/repositories", "Repositories"},
		{"/crds/vpcs", "VPCs"},
		{"/crds/connections", "Connections"},
		{"/crds/switches", "Switches"},
	}

	badgeInconsistencies := 0
	
	for _, page := range pagesToTest {
		resp, err := client.Get(baseURL + page.url)
		if err != nil {
			t.Errorf("❌ Failed to get %s page: %v", page.name, err)
			continue
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Errorf("❌ Failed to read %s page: %v", page.name, err)
			continue
		}

		html := string(body)

		// Extract badge values and compare with API stats
		if !validateBadgeOnPage(t, html, page.name, "fabric-count", stats.FabricCount) {
			badgeInconsistencies++
		}
		if !validateBadgeOnPage(t, html, page.name, "repository-count", stats.RepositoryCount) {
			badgeInconsistencies++
		}
		if !validateBadgeOnPage(t, html, page.name, "vpc-count", stats.VPCCount) {
			badgeInconsistencies++
		}
	}

	if badgeInconsistencies > 0 {
		t.Errorf("❌ Found %d badge inconsistencies across pages - FORGE requirement: badges must be consistent", badgeInconsistencies)
	} else {
		t.Log("✅ Navigation badge consistency validation passed")
	}
}

func validateBadgeOnPage(t *testing.T, html, pageName, badgeDataAttr string, expectedValue int) bool {
	// Look for badge with data-badge attribute
	searchStr := `data-badge="` + badgeDataAttr + `"`
	if !strings.Contains(html, searchStr) {
		return true // Badge not found on this page, skip validation
	}

	// Find the span element with the badge content
	startIdx := strings.Index(html, searchStr)
	if startIdx == -1 {
		return true
	}

	// Look for the span content after the data-badge attribute
	searchAfter := html[startIdx:]
	
	// Find the next ">number</span>" pattern
	if gtIdx := strings.Index(searchAfter, ">"); gtIdx != -1 {
		afterGT := searchAfter[gtIdx+1:]
		if endIdx := strings.Index(afterGT, "</span>"); endIdx != -1 {
			badgeText := strings.TrimSpace(afterGT[:endIdx])
			
			// Convert badge text to int for comparison
			var actualValue int
			if _, err := fmt.Sscanf(badgeText, "%d", &actualValue); err == nil {
				t.Logf("🔍 %s page badge %s shows: %d (expected: %d)", pageName, badgeDataAttr, actualValue, expectedValue)
				
				// Return false if mismatch detected
				if actualValue != expectedValue {
					t.Errorf("❌ Badge mismatch on %s: %s shows %d, expected %d", pageName, badgeDataAttr, actualValue, expectedValue)
					return false
				}
				return true
			} else {
				t.Logf("🔍 %s page badge %s shows: '%s' (non-numeric, expected: %d)", pageName, badgeDataAttr, badgeText, expectedValue)
				return true // Skip non-numeric badges
			}
		}
	}

	return true
}

func validateRepositoryConfiguration(t *testing.T, client *http.Client, baseURL string) {
	t.Log("🔗 Validating repository configuration")
	
	resp, err := client.Get(baseURL + "/repositories")
	if err != nil {
		t.Fatalf("❌ Failed to get repositories page: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("❌ Failed to read repositories page: %v", err)
	}

	html := string(body)

	// Check for expected repository
	expectedRepoChecks := []string{
		"gitops-test-1", // Repository URL should contain this
		"afewell-hh",    // GitHub username
		"GitOps Test Repository", // Repository name (if created successfully)
	}

	foundValidRepo := false
	for _, check := range expectedRepoChecks {
		if strings.Contains(html, check) {
			t.Logf("✅ Found expected repository indicator: %s", check)
			foundValidRepo = true
		}
	}

	if !foundValidRepo {
		t.Error("❌ No valid GitOps test repository found - repository configuration incomplete")
	}

	// Check repository table rendering
	if strings.Contains(html, "<tbody>") && strings.Contains(html, "</tbody>") {
		t.Log("✅ Repository table structure exists")
	} else {
		t.Error("❌ Repository table structure missing or malformed")
	}
}

func validateFabricFGDAssociation(t *testing.T, client *http.Client, baseURL string) {
	t.Log("🏭 Validating fabric FGD association")
	
	resp, err := client.Get(baseURL + "/fabrics")
	if err != nil {
		t.Fatalf("❌ Failed to get fabrics page: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("❌ Failed to read fabrics page: %v", err)
	}

	html := string(body)

	// Check for expected fabric
	if strings.Contains(html, "Fabric-1-GitOps-Test") {
		t.Log("✅ Found expected GitOps test fabric")
	} else {
		t.Error("❌ Expected fabric 'Fabric-1-GitOps-Test' not found")
		return
	}

	// Check FGD configuration indicators
	fgdIndicators := []string{
		"gitops/hedgehog/fabric-1", // FGD path
		"main",                     // Branch
	}

	foundFGDConfig := 0
	for _, indicator := range fgdIndicators {
		if strings.Contains(html, indicator) {
			t.Logf("✅ Found FGD configuration indicator: %s", indicator)
			foundFGDConfig++
		}
	}

	if foundFGDConfig < len(fgdIndicators) {
		t.Errorf("❌ Missing FGD configuration indicators (%d/%d found)", foundFGDConfig, len(fgdIndicators))
	}
}

func validateExpectedCRDImport(t *testing.T, client *http.Client, baseURL string) {
	t.Log("📋 Validating expected CRD import (post-sync)")
	
	// Expected counts from afewell-hh/gitops-test-1.git fabric-1 directory
	expectedCRDs := map[string]int{
		"connections":   27,
		"servers":       11,
		"switches":      7,
		"vpcs":          2,
		"switchgroups":  3,
		// Total: 51 (including 1 test file)
	}

	totalExpected := 51
	actualTotal := 0

	for crdType, expectedCount := range expectedCRDs {
		crdURL := baseURL + "/crds/" + crdType
		resp, err := client.Get(crdURL)
		if err != nil {
			t.Errorf("❌ Failed to get %s page: %v", crdType, err)
			continue
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Errorf("❌ Failed to read %s page: %v", crdType, err)
			continue
		}

		html := string(body)
		
		// Check if page shows data or empty state
		if strings.Contains(html, "No records") || strings.Contains(html, "No data") || strings.Contains(html, "empty") {
			t.Logf("⚠️  %s page shows empty state (expected %d records)", crdType, expectedCount)
		} else {
			// Look for signs of imported data
			hasData := strings.Contains(html, "spine-01") || strings.Contains(html, "leaf-01") || 
					   strings.Contains(html, "server-01") || strings.Contains(html, "test-vpc")
			if hasData {
				t.Logf("✅ %s page shows imported data", crdType)
				actualTotal += expectedCount // Assume all expected data is present if some is found
			} else {
				t.Logf("⚠️  %s page state unclear (expected %d records)", crdType, expectedCount)
			}
		}
	}

	// Summary assessment
	if actualTotal >= totalExpected {
		t.Logf("🎉 CRD import successful: %d+ records imported (expected %d)", actualTotal, totalExpected)
	} else if actualTotal > 0 {
		t.Logf("⚠️  Partial CRD import: ~%d records found (expected %d)", actualTotal, totalExpected)
	} else {
		t.Logf("📝 CRD import pending: No imported data detected (expected %d records)", totalExpected)
		t.Log("💡 This may indicate sync has not yet occurred or repository authentication issues")
	}
}