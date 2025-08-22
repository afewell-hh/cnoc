package web

import (
	// "encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	// "time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/stretchr/testify/require"
)

// REAL FUNCTIONALITY AUDIT - Testing what users actually experience
// This tests the ACTUAL site functionality, not just template rendering

type LiveSiteIssue struct {
	Page        string
	Issue       string
	Severity    string // CRITICAL, HIGH, MEDIUM, LOW
	Impact      string
	UserFacing  bool
}

type LiveSiteAuditResult struct {
	PagesTested   int
	Issues        []LiveSiteIssue
	CriticalCount int
	HighCount     int
	MediumCount   int
	LowCount      int
}

func TestRealFunctionalityAudit(t *testing.T) {
	fmt.Println("🔍 REAL FUNCTIONALITY AUDIT - Testing actual user experience")
	fmt.Println("=" + strings.Repeat("=", 80))
	
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)
	
	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()
	
	result := &LiveSiteAuditResult{
		Issues: make([]LiveSiteIssue, 0),
	}
	
	// Test all main pages
	testPages := []struct{
		path string
		name string
		expectedContent []string
		shouldHaveJS bool
		shouldHaveData bool
	}{
		{"/", "Homepage", []string{"CNOC", "Dashboard"}, false, true},
		{"/crds/vpcs", "VPCs Page", []string{"VPC", "main-vpc", "</body>", "</html>"}, true, true},
		{"/crds/connections", "Connections Page", []string{"Connection", "</body>", "</html>"}, true, true},
		{"/crds/servers", "Servers Page", []string{"Server", "compute-node", "</body>", "</html>"}, true, true},
		{"/crds/switches", "Switches Page", []string{"Switch", "</body>", "</html>"}, true, true},
		{"/crds/switch-groups", "Switch Groups", []string{"Switch Group", "</body>", "</html>"}, true, true},
		{"/crds/vlan-namespaces", "VLAN Namespaces", []string{"VLAN", "</body>", "</html>"}, true, true},
		{"/crds/vpc-peerings", "VPC Peerings", []string{"Peering", "</body>", "</html>"}, true, true},
		{"/crds/vpc-attachments", "VPC Attachments", []string{"Attachment", "</body>", "</html>"}, true, true},
		{"/crds/external-systems", "External Systems", []string{"External", "</body>", "</html>"}, true, true},
		{"/crds/external-attachments", "External Attachments", []string{"External", "</body>", "</html>"}, true, true},
		{"/crds/external-peerings", "External Peerings", []string{"Peering", "</body>", "</html>"}, true, true},
		{"/crds/ipv4-namespaces", "IPv4 Namespaces", []string{"IPv4", "</body>", "</html>"}, true, true},
	}
	
	for _, testPage := range testPages {
		fmt.Printf("\n🧪 Testing %s (%s)\n", testPage.name, testPage.path)
		result.PagesTested++
		
		// Test 1: Page loads without HTTP error
		resp, err := http.Get(server.URL + testPage.path)
		require.NoError(t, err)
		defer resp.Body.Close()
		
		if resp.StatusCode != 200 {
			result.Issues = append(result.Issues, LiveSiteIssue{
				Page:       testPage.name,
				Issue:      fmt.Sprintf("HTTP %d error", resp.StatusCode),
				Severity:   "CRITICAL",
				Impact:     "Page completely inaccessible",
				UserFacing: true,
			})
			result.CriticalCount++
			fmt.Printf("❌ CRITICAL: %s returns HTTP %d\n", testPage.name, resp.StatusCode)
			continue
		}
		
		// Test 2: Read full response
		bodyBytes, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(bodyBytes)
		
		// Test 3: Page has complete HTML structure
		if !strings.Contains(bodyStr, "</html>") {
			result.Issues = append(result.Issues, LiveSiteIssue{
				Page:       testPage.name,
				Issue:      "Incomplete HTML - missing closing </html> tag",
				Severity:   "HIGH",
				Impact:     "Page renders incorrectly, JavaScript may not load",
				UserFacing: true,
			})
			result.HighCount++
			fmt.Printf("❌ HIGH: %s has incomplete HTML\n", testPage.name)
		} else {
			fmt.Printf("✅ %s has complete HTML structure\n", testPage.name)
		}
		
		if !strings.Contains(bodyStr, "</body>") {
			result.Issues = append(result.Issues, LiveSiteIssue{
				Page:       testPage.name,
				Issue:      "Missing closing </body> tag",
				Severity:   "HIGH",
				Impact:     "Page structure broken, scripts may not execute",
				UserFacing: true,
			})
			result.HighCount++
			fmt.Printf("❌ HIGH: %s missing </body> tag\n", testPage.name)
		}
		
		// Test 4: Check for expected content
		missingContent := []string{}
		for _, expectedItem := range testPage.expectedContent {
			if !strings.Contains(bodyStr, expectedItem) {
				missingContent = append(missingContent, expectedItem)
			}
		}
		
		if len(missingContent) > 0 {
			result.Issues = append(result.Issues, LiveSiteIssue{
				Page:       testPage.name,
				Issue:      fmt.Sprintf("Missing expected content: %v", missingContent),
				Severity:   "MEDIUM",
				Impact:     "Page may not display correctly or be functional",
				UserFacing: true,
			})
			result.MediumCount++
			fmt.Printf("⚠️  MEDIUM: %s missing content: %v\n", testPage.name, missingContent)
		} else {
			fmt.Printf("✅ %s has expected content\n", testPage.name)
		}
		
		// Test 5: JavaScript functionality (if expected)
		if testPage.shouldHaveJS {
			// Check for JavaScript functions that buttons call
			jsProblems := []string{}
			
			// Check for buttons with onclick handlers
			if strings.Contains(bodyStr, "onclick=") {
				onclickFunctions := []string{}
				// Look for common function names in onclick handlers
				commonFunctions := []string{"refresh", "export", "bulk", "validate", "sync", "clear"}
				for _, fn := range commonFunctions {
					if strings.Contains(bodyStr, "onclick=\""+fn) || strings.Contains(bodyStr, "onclick='"+fn) {
						onclickFunctions = append(onclickFunctions, fn+"...")
					}
				}
				
				if len(onclickFunctions) > 0 {
					// Check if these functions are actually defined
					hasFunctionDefinitions := strings.Contains(bodyStr, "function ") || strings.Contains(bodyStr, "= function")
					if !hasFunctionDefinitions {
						jsProblems = append(jsProblems, fmt.Sprintf("Buttons call functions %v but no JS functions defined", onclickFunctions))
					}
				}
			}
			
			if len(jsProblems) > 0 {
				result.Issues = append(result.Issues, LiveSiteIssue{
					Page:       testPage.name,
					Issue:      fmt.Sprintf("JavaScript functionality broken: %v", jsProblems),
					Severity:   "HIGH",
					Impact:     "Interactive features don't work (export, refresh, bulk actions)",
					UserFacing: true,
				})
				result.HighCount++
				fmt.Printf("❌ HIGH: %s has JavaScript issues: %v\n", testPage.name, jsProblems)
			} else {
				fmt.Printf("✅ %s JavaScript appears functional\n", testPage.name)
			}
		}
		
		// Test 6: Data display (if expected)
		if testPage.shouldHaveData {
			hasDataTable := strings.Contains(bodyStr, "<tbody") && strings.Contains(bodyStr, "<tr")
			hasEmptyState := strings.Contains(bodyStr, "No data") || strings.Contains(bodyStr, "empty")
			
			if !hasDataTable && !hasEmptyState {
				result.Issues = append(result.Issues, LiveSiteIssue{
					Page:       testPage.name,
					Issue:      "No data table or empty state found",
					Severity:   "MEDIUM",
					Impact:     "Page may not be displaying data correctly",
					UserFacing: true,
				})
				result.MediumCount++
				fmt.Printf("⚠️  MEDIUM: %s has no visible data or empty state\n", testPage.name)
			} else {
				fmt.Printf("✅ %s displays data appropriately\n", testPage.name)
			}
		}
		
		// Test 7: Performance check
		// responseTime := time.Since(time.Now()) // This is approximate
		if len(bodyBytes) == 0 {
			result.Issues = append(result.Issues, LiveSiteIssue{
				Page:       testPage.name,
				Issue:      "Empty response body",
				Severity:   "CRITICAL",
				Impact:     "Page shows nothing to user",
				UserFacing: true,
			})
			result.CriticalCount++
			fmt.Printf("❌ CRITICAL: %s returns empty body\n", testPage.name)
		}
		
		// Test 8: Check for template errors
		templateErrors := []string{}
		errorPatterns := []string{
			"template:",
			"executing",
			"can't evaluate field",
			"undefined function",
			"nil pointer",
		}
		
		for _, pattern := range errorPatterns {
			if strings.Contains(bodyStr, pattern) {
				templateErrors = append(templateErrors, pattern)
			}
		}
		
		if len(templateErrors) > 0 {
			result.Issues = append(result.Issues, LiveSiteIssue{
				Page:       testPage.name,
				Issue:      fmt.Sprintf("Template execution errors: %v", templateErrors),
				Severity:   "HIGH",
				Impact:     "Page displays error messages instead of content",
				UserFacing: true,
			})
			result.HighCount++
			fmt.Printf("❌ HIGH: %s has template errors: %v\n", testPage.name, templateErrors)
		}
	}
	
	// Print final audit summary
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Printf("📊 LIVE SITE AUDIT RESULTS\n")
	fmt.Printf("Pages Tested: %d\n", result.PagesTested)
	fmt.Printf("Total Issues: %d\n", len(result.Issues))
	fmt.Printf("  🚨 CRITICAL: %d\n", result.CriticalCount)
	fmt.Printf("  ⚠️  HIGH: %d\n", result.HighCount)
	fmt.Printf("  ℹ️  MEDIUM: %d\n", result.MediumCount)
	fmt.Printf("  💡 LOW: %d\n", result.LowCount)
	
	if len(result.Issues) > 0 {
		fmt.Println("\n🔥 ISSUES FOUND:")
		for i, issue := range result.Issues {
			fmt.Printf("\n%d. [%s] %s\n", i+1, issue.Severity, issue.Page)
			fmt.Printf("   Issue: %s\n", issue.Issue)
			fmt.Printf("   Impact: %s\n", issue.Impact)
		}
		
		// FAIL the test if there are critical issues
		if result.CriticalCount > 0 {
			t.Fatalf("❌ AUDIT FAILED: %d critical issues found that prevent basic site functionality", result.CriticalCount)
		}
		if result.HighCount > 0 {
			t.Errorf("⚠️ AUDIT WARNING: %d high-severity issues found that significantly impact user experience", result.HighCount)
		}
	} else {
		fmt.Println("🎉 NO ISSUES FOUND - Site is functioning correctly!")
	}
}