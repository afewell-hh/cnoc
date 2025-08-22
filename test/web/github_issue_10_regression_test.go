package web

import (
	"io/ioutil"
	"strings"
	"testing"
)

// FORGE Regression Test for GitHub Issue #10: Remove Duplicate Fabric Count
//
// This test ensures the duplicate fabric count issue remains resolved
// and prevents regression in future development.

func TestGitHubIssue10_DuplicateFabricCountResolution(t *testing.T) {
	t.Log("🔍 FORGE REGRESSION TEST: GitHub Issue #10 - Duplicate Fabric Count Resolution")

	// Read dashboard template
	templatePath := "../../web/templates/dashboard.html"
	content, err := ioutil.ReadFile(templatePath)
	if err != nil {
		t.Fatalf("Failed to read dashboard template: %v", err)
	}

	templateContent := string(content)
	lines := strings.Split(templateContent, "\n")

	// Count fabric count occurrences by section
	var fabricCountOccurrences []struct {
		lineNum int
		content string
		section string
	}

	for i, line := range lines {
		lineNum := i + 1
		if strings.Contains(line, "{{.Stats.FabricCount}}") {
			section := "Unknown"
			if lineNum >= 15 && lineNum <= 55 {
				section = "Statistics"
			} else if lineNum >= 55 && lineNum <= 95 {
				section = "QuickAccess" 
			}

			fabricCountOccurrences = append(fabricCountOccurrences, struct {
				lineNum int
				content string
				section string
			}{
				lineNum: lineNum,
				content: strings.TrimSpace(line),
				section: section,
			})
		}
	}

	// FORGE QUANTITATIVE VALIDATION
	statisticsCount := 0
	quickAccessCount := 0
	for _, occurrence := range fabricCountOccurrences {
		if occurrence.section == "Statistics" {
			statisticsCount++
		} else if occurrence.section == "QuickAccess" {
			quickAccessCount++
		}
		t.Logf("Fabric count found - Line %d (%s): %s", 
			occurrence.lineNum, occurrence.section, occurrence.content)
	}

	// REGRESSION TEST 1: Total fabric count should be exactly 1
	if len(fabricCountOccurrences) != 1 {
		t.Errorf("❌ REGRESSION FAILURE: Expected exactly 1 fabric count occurrence, found %d", 
			len(fabricCountOccurrences))
		t.Errorf("   This indicates the duplicate fabric count issue has returned")
	} else {
		t.Logf("✅ REGRESSION SUCCESS: Exactly 1 fabric count occurrence found")
	}

	// REGRESSION TEST 2: Fabric count should only be in Statistics section
	if statisticsCount != 1 {
		t.Errorf("❌ REGRESSION FAILURE: Expected 1 fabric count in Statistics section, found %d", statisticsCount)
	} else {
		t.Logf("✅ REGRESSION SUCCESS: Fabric count exists in Statistics section")
	}

	// REGRESSION TEST 3: No fabric count in Quick Access section
	if quickAccessCount > 0 {
		t.Errorf("❌ REGRESSION FAILURE: Found %d fabric count in Quick Access section (should be 0)", quickAccessCount)
		t.Errorf("   The duplicate fabric count issue has returned!")
		for _, occurrence := range fabricCountOccurrences {
			if occurrence.section == "QuickAccess" {
				t.Errorf("   Problematic line %d: %s", occurrence.lineNum, occurrence.content)
			}
		}
	} else {
		t.Logf("✅ REGRESSION SUCCESS: No fabric count in Quick Access section")
	}

	// REGRESSION TEST 4: Quick Access should have static text
	quickAccessSection := extractQuickAccessSection(templateContent)
	hasStaticText := strings.Contains(quickAccessSection, "Manage fabric deployments and configurations")
	
	if !hasStaticText {
		t.Errorf("❌ REGRESSION FAILURE: Quick Access missing static text 'Manage fabric deployments and configurations'")
		t.Errorf("   Current Quick Access content: %s", quickAccessSection)
	} else {
		t.Logf("✅ REGRESSION SUCCESS: Quick Access has correct static text")
	}

	// REGRESSION TEST 5: Statistics section should preserve fabric count
	statisticsSection := extractStatisticsSection(templateContent)
	hasStatisticsFabricCount := strings.Contains(statisticsSection, "{{.Stats.FabricCount}}") &&
							   strings.Contains(statisticsSection, "Total Fabrics")
	
	if !hasStatisticsFabricCount {
		t.Errorf("❌ REGRESSION FAILURE: Statistics section missing fabric count")
	} else {
		t.Logf("✅ REGRESSION SUCCESS: Statistics section preserves fabric count")
	}

	// OVERALL REGRESSION ASSESSMENT
	passedTests := 0
	totalTests := 5

	if len(fabricCountOccurrences) == 1 { passedTests++ }
	if statisticsCount == 1 { passedTests++ }  
	if quickAccessCount == 0 { passedTests++ }
	if hasStaticText { passedTests++ }
	if hasStatisticsFabricCount { passedTests++ }

	t.Logf("📊 FORGE REGRESSION SUMMARY: %d/%d tests passed", passedTests, totalTests)

	if passedTests == totalTests {
		t.Logf("🎉 FORGE REGRESSION SUCCESS: GitHub Issue #10 remains resolved")
	} else {
		t.Errorf("❌ FORGE REGRESSION FAILURE: %d/%d tests failed - Issue #10 has regressed", 
			totalTests-passedTests, totalTests)
	}
}

// Helper functions for section extraction
func extractStatisticsSection(html string) string {
	start := strings.Index(html, "<!-- Statistics Row -->")
	if start == -1 {
		return ""
	}
	
	end := strings.Index(html[start:], "<!-- Quick Access Row -->")
	if end == -1 {
		return html[start:]
	}
	
	return html[start : start+end]
}

func extractQuickAccessSection(html string) string {
	start := strings.Index(html, "<!-- Quick Access Row -->")
	if start == -1 {
		return ""
	}
	
	end := strings.Index(html[start:], "<!-- Recent Activity -->")
	if end == -1 {
		end = strings.Index(html[start:], "</div>")
		if end == -1 {
			return html[start:]
		}
	}
	
	return html[start : start+end]
}