package web_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE RED PHASE: Test that comprehensive audit documentation exists
// This test SHOULD FAIL initially to drive documentation creation

func TestComprehensiveAuditDocumentationCoverage(t *testing.T) {
	// FORGE Principle: Test-driven documentation
	// These tests define the REQUIRED audit documentation structure
	
	// All CNOC pages that require audit documentation
	requiredPages := []struct{
		name           string
		path           string
		auditDocFile   string
		description    string
	}{
		{"Dashboard", "/", "dashboard_audit_checklist.md", "Main dashboard with overview metrics"},
		{"VPCs", "/crds/vpcs", "vpcs_audit_checklist.md", "VPC list and management interface"},
		{"Connections", "/crds/connections", "connections_audit_checklist.md", "Connection list and management"},
		{"Servers", "/crds/servers", "servers_audit_checklist.md", "Server list and management"},
		{"Switches", "/crds/switches", "switches_audit_checklist.md", "Switch list and management"},
		{"External Systems", "/crds/external-systems", "external_systems_audit_checklist.md", "External system management"},
		{"Switch Groups", "/crds/switch-groups", "switch_groups_audit_checklist.md", "Switch group management"},
		{"VLAN Namespaces", "/crds/vlan-namespaces", "vlan_namespaces_audit_checklist.md", "VLAN namespace management"},
		{"VPC Peerings", "/crds/vpc-peerings", "vpc_peerings_audit_checklist.md", "VPC peering management"},
		{"VPC Attachments", "/crds/vpc-attachments", "vpc_attachments_audit_checklist.md", "VPC attachment management"},
		{"External Attachments", "/crds/external-attachments", "external_attachments_audit_checklist.md", "External attachment management"},
		{"External Peerings", "/crds/external-peerings", "external_peerings_audit_checklist.md", "External peering management"},
		{"IPv4 Namespaces", "/crds/ipv4-namespaces", "ipv4_namespaces_audit_checklist.md", "IPv4 namespace management"},
		{"All CRDs", "/crds", "all_crds_audit_checklist.md", "CRD overview and navigation"},
		{"Fabrics", "/fabrics", "fabrics_audit_checklist.md", "Fabric management interface"},
	}
	
	// Test documentation directory exists
	docsDir := "/home/ubuntu/cc/cnoc/docs/audit-checklists"
	t.Run("Audit Documentation Directory", func(t *testing.T) {
		_, err := os.Stat(docsDir)
		if os.IsNotExist(err) {
			t.Errorf("❌ CRITICAL: Audit documentation directory missing: %s", docsDir)
			t.Error("REQUIRED: Create docs/audit-checklists/ directory structure")
		} else {
			t.Logf("✅ Audit documentation directory exists")
		}
	})
	
	// Test each page has corresponding audit documentation
	missingDocs := []string{}
	incompleteDocs := []string{}
	
	for _, page := range requiredPages {
		t.Run("Audit Documentation for "+page.name, func(t *testing.T) {
			docPath := filepath.Join(docsDir, page.auditDocFile)
			
			// Check if documentation file exists
			_, err := os.Stat(docPath)
			if os.IsNotExist(err) {
				missingDocs = append(missingDocs, page.auditDocFile)
				t.Errorf("❌ MISSING: Audit checklist for %s page (%s)", page.name, page.auditDocFile)
				t.Errorf("   Expected at: %s", docPath)
				t.Errorf("   Page URL: %s", page.path)
				return
			}
			
			// Read and validate documentation content
			content, err := os.ReadFile(docPath)
			if err != nil {
				t.Errorf("❌ ERROR: Cannot read audit checklist: %s", err)
				return
			}
			
			contentStr := string(content)
			
			// Validate required sections exist
			requiredSections := []string{
				"# " + page.name + " Audit Checklist",
				"## Page Overview",
				"## Navigation Elements",
				"## Data Display Elements", 
				"## Interactive Elements",
				"## Visual Design Elements",
				"## Performance Requirements",
				"## Error States",
				"## Test Coverage Mapping",
				"## Element Inventory",
				"## Coverage Gap Analysis",
			}
			
			missingSections := []string{}
			for _, section := range requiredSections {
				if !strings.Contains(contentStr, section) {
					missingSections = append(missingSections, section)
				}
			}
			
			if len(missingSections) > 0 {
				incompleteDocs = append(incompleteDocs, page.auditDocFile)
				t.Errorf("❌ INCOMPLETE: %s missing sections: %v", page.auditDocFile, missingSections)
			} else {
				t.Logf("✅ Complete audit checklist for %s", page.name)
			}
		})
	}
	
	// Test README exists
	t.Run("Audit Documentation README", func(t *testing.T) {
		readmePath := filepath.Join(docsDir, "README.md")
		_, err := os.Stat(readmePath)
		if os.IsNotExist(err) {
			t.Errorf("❌ MISSING: Audit documentation README.md")
			t.Error("REQUIRED: Create comprehensive usage instructions")
		}
	})
	
	// Test coverage summary exists
	t.Run("Audit Coverage Summary", func(t *testing.T) {
		summaryPath := filepath.Join(docsDir, "audit_coverage_summary.md")
		_, err := os.Stat(summaryPath)
		if os.IsNotExist(err) {
			t.Errorf("❌ MISSING: Audit coverage summary document")
			t.Error("REQUIRED: Create overall coverage analysis")
		}
	})
	
	// Overall assessment
	t.Run("Documentation Coverage Assessment", func(t *testing.T) {
		totalPages := len(requiredPages)
		missingCount := len(missingDocs)
		incompleteCount := len(incompleteDocs)
		completeCount := totalPages - missingCount - incompleteCount
		
		coveragePercent := float64(completeCount) / float64(totalPages) * 100
		
		t.Logf("Documentation Coverage: %.1f%% (%d/%d pages)", coveragePercent, completeCount, totalPages)
		
		if missingCount > 0 {
			t.Errorf("❌ CRITICAL: %d pages missing audit documentation: %v", missingCount, missingDocs)
		}
		
		if incompleteCount > 0 {
			t.Errorf("⚠️  WARNING: %d pages have incomplete documentation: %v", incompleteCount, incompleteDocs)
		}
		
		if coveragePercent < 100.0 {
			t.Errorf("❌ COVERAGE FAILURE: Only %.1f%% audit documentation coverage (100%% required)", coveragePercent)
			t.Error("BLOCKING ISSUE: Cannot perform systematic audits without complete documentation")
		} else {
			t.Logf("✅ 100%% audit documentation coverage achieved")
		}
	})
}

// TestAuditDocumentationQuality validates the quality and completeness of audit documentation
func TestAuditDocumentationQuality(t *testing.T) {
	// FORGE Quality Gates: Test documentation meets standards
	
	docsDir := "/home/ubuntu/cc/cnoc/docs/audit-checklists"
	
	// Skip if docs don't exist yet (will be handled by coverage test)
	if _, err := os.Stat(docsDir); os.IsNotExist(err) {
		t.Skip("Audit documentation directory does not exist yet")
		return
	}
	
	// Test each audit checklist for quality requirements
	files, err := filepath.Glob(filepath.Join(docsDir, "*_audit_checklist.md"))
	require.NoError(t, err)
	
	for _, file := range files {
		t.Run("Quality check: "+filepath.Base(file), func(t *testing.T) {
			content, err := os.ReadFile(file)
			require.NoError(t, err)
			
			contentStr := string(content)
			
			// Quality requirements
			qualityChecks := []struct{
				name string
				check func(string) bool
				failure string
			}{
				{
					"Has element inventory",
					func(s string) bool { return strings.Contains(s, "| Element") && strings.Contains(s, "| Expected State") },
					"Must include table with Element inventory and Expected State columns",
				},
				{
					"Has test coverage mapping",
					func(s string) bool { return strings.Contains(s, "Test File:") || strings.Contains(s, "Coverage:") },
					"Must map each element to specific test files and functions",
				},
				{
					"Has pass/fail criteria",
					func(s string) bool { return strings.Contains(s, "✅") && strings.Contains(s, "❌") },
					"Must include clear pass/fail criteria with checkmarks",
				},
				{
					"Has gap identification",
					func(s string) bool { return strings.Contains(s, "Gap:") || strings.Contains(s, "Missing:") },
					"Must identify specific testing gaps",
				},
				{
					"Sufficient detail",
					func(s string) bool { return len(s) > 2000 },
					"Documentation must be comprehensive (>2000 characters)",
				},
			}
			
			for _, check := range qualityChecks {
				if !check.check(contentStr) {
					t.Errorf("❌ QUALITY FAILURE: %s - %s", check.name, check.failure)
				}
			}
		})
	}
}

// TestTestCoverageMapping validates that documented test coverage actually exists
func TestTestCoverageMapping(t *testing.T) {
	// FORGE Validation: Ensure documented test coverage is real
	
	docsDir := "/home/ubuntu/cc/cnoc/docs/audit-checklists"
	testDir := "/home/ubuntu/cc/cnoc/test"
	
	// Skip if docs don't exist yet
	if _, err := os.Stat(docsDir); os.IsNotExist(err) {
		t.Skip("Audit documentation directory does not exist yet")
		return
	}
	
	// Read all audit documentation
	files, err := filepath.Glob(filepath.Join(docsDir, "*_audit_checklist.md"))
	require.NoError(t, err)
	
	referencedTestFiles := make(map[string]bool)
	
	for _, file := range files {
		content, err := os.ReadFile(file)
		require.NoError(t, err)
		
		contentStr := string(content)
		
		// Extract test file references
		lines := strings.Split(contentStr, "\n")
		for _, line := range lines {
			if strings.Contains(line, "Test File:") || strings.Contains(line, "test/") {
				// Extract test file paths mentioned in documentation
				if strings.Contains(line, "test/web/") {
					// Simple extraction - in real implementation would be more sophisticated
					parts := strings.Split(line, "test/web/")
					if len(parts) > 1 {
						testFile := strings.Split(parts[1], " ")[0]
						testFile = strings.TrimRight(testFile, ".,;:")
						if strings.HasSuffix(testFile, ".go") {
							referencedTestFiles[filepath.Join(testDir, "web", testFile)] = true
						}
					}
				}
			}
		}
	}
	
	// Validate that referenced test files actually exist
	t.Run("Referenced Test Files Exist", func(t *testing.T) {
		missingFiles := []string{}
		
		for testFile := range referencedTestFiles {
			if _, err := os.Stat(testFile); os.IsNotExist(err) {
				missingFiles = append(missingFiles, testFile)
			}
		}
		
		if len(missingFiles) > 0 {
			t.Errorf("❌ COVERAGE MAPPING ERROR: Referenced test files do not exist: %v", missingFiles)
			t.Error("Documentation references non-existent tests - update documentation or create missing tests")
		} else if len(referencedTestFiles) > 0 {
			t.Logf("✅ All %d referenced test files exist", len(referencedTestFiles))
		}
	})
}

// TestPageElementExhaustiveness validates that audit documentation covers all actual page elements
func TestPageElementExhaustiveness(t *testing.T) {
	// FORGE Completeness: Ensure audit docs cover ALL page elements
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	testPages := []struct{
		name string
		path string
		expectedElements []string // Common elements that MUST be documented
	}{
		{
			"VPCs Page",
			"/crds/vpcs",
			[]string{"Create VPC", "Filter", "Search", "Export", "table", "pagination", "status", "actions"},
		},
		{
			"Dashboard",
			"/",
			[]string{"metrics", "cards", "navigation", "sidebar", "footer", "stats"},
		},
	}
	
	for _, page := range testPages {
		t.Run("Element Coverage: "+page.name, func(t *testing.T) {
			// Get actual page content
			resp, err := http.Get(server.URL + page.path)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(bodyBytes)
			
			// Extract elements from page
			actualElements := extractPageElements(bodyStr)
			
			// Check if audit documentation would cover these elements
			docPath := fmt.Sprintf("/home/ubuntu/cc/cnoc/docs/audit-checklists/%s_audit_checklist.md", 
				strings.ReplaceAll(strings.ToLower(page.name), " ", "_"))
			
			if _, err := os.Stat(docPath); os.IsNotExist(err) {
				t.Logf("⚠️  Documentation not yet created: %s", docPath)
				t.Logf("📝 When created, must document these %d elements: %v", len(actualElements), actualElements[:min(10, len(actualElements))])
				return
			}
			
			// Read documentation and check coverage
			docContent, err := os.ReadFile(docPath)
			if err != nil {
				t.Errorf("Cannot read documentation: %s", err)
				return
			}
			
			docStr := string(docContent)
			uncoveredElements := []string{}
			
			for _, element := range page.expectedElements {
				if !strings.Contains(docStr, element) && !strings.Contains(strings.ToLower(docStr), strings.ToLower(element)) {
					uncoveredElements = append(uncoveredElements, element)
				}
			}
			
			if len(uncoveredElements) > 0 {
				t.Errorf("❌ INCOMPLETE COVERAGE: Documentation missing elements: %v", uncoveredElements)
			} else {
				t.Logf("✅ Documentation covers all expected elements for %s", page.name)
			}
		})
	}
}

// Helper function to extract elements from HTML (simplified)
func extractPageElements(html string) []string {
	elements := []string{}
	
	// Simple element extraction - in real implementation would be more sophisticated
	commonElements := []string{
		"button", "input", "select", "table", "nav", "form", "modal", "card", "badge", "alert",
		"pagination", "dropdown", "tooltip", "collapse", "tab", "breadcrumb",
	}
	
	for _, element := range commonElements {
		if strings.Contains(strings.ToLower(html), element) {
			elements = append(elements, element)
		}
	}
	
	return elements
}

// min helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}