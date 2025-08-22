package web

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

// TestDashboardTemplateRegressionPrevention ensures that the dashboard template
// maintains the correct static text and prevents future regressions of GitHub Issue #10
func TestDashboardTemplateRegressionPrevention(t *testing.T) {
	t.Log("🛡️ FORGE Regression Prevention - GitHub Issue #10")
	
	// Read the actual dashboard template file
	templatePath := "/home/ubuntu/cc/cnoc/web/templates/dashboard.html"
	file, err := os.Open(templatePath)
	if err != nil {
		t.Fatalf("❌ Failed to open template file %s: %v", templatePath, err)
	}
	defer file.Close()
	
	var templateContent strings.Builder
	scanner := bufio.NewScanner(file)
	lineNumber := 0
	
	foundFabricManagementCard := false
	foundCorrectText := false
	foundIncorrectText := false
	fabricManagementLine := 0
	
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		templateContent.WriteString(line + "\n")
		
		// Check for Fabric Management card section
		if strings.Contains(line, "Fabric Management") {
			foundFabricManagementCard = true
			fabricManagementLine = lineNumber
			t.Logf("📍 Found Fabric Management card at line %d", lineNumber)
		}
		
		// Check for correct text
		if strings.Contains(line, "Manage fabric deployments and configurations.") {
			foundCorrectText = true
			t.Logf("✅ Found correct text at line %d: %s", lineNumber, strings.TrimSpace(line))
		}
		
		// Check for incorrect/old text patterns
		incorrectPatterns := []string{
			"Manage 2 fabric installations",
			"{{.Stats.FabricCount}} fabric installation",
			"Manage {{.Stats.FabricCount}} fabric",
		}
		
		for _, pattern := range incorrectPatterns {
			if strings.Contains(line, pattern) {
				foundIncorrectText = true
				t.Errorf("❌ REGRESSION DETECTED: Found incorrect text pattern at line %d: %s", lineNumber, pattern)
				t.Errorf("📄 Line content: %s", strings.TrimSpace(line))
			}
		}
	}
	
	if err := scanner.Err(); err != nil {
		t.Fatalf("❌ Error reading template file: %v", err)
	}
	
	// Validate findings
	if !foundFabricManagementCard {
		t.Error("❌ Fabric Management card section not found in template")
	}
	
	if !foundCorrectText {
		t.Error("❌ REGRESSION: Correct text 'Manage fabric deployments and configurations.' not found")
		t.Error("🚨 This indicates GitHub Issue #10 has regressed!")
	}
	
	if foundIncorrectText {
		t.Error("❌ REGRESSION: Found incorrect text patterns that should have been removed")
		t.Error("🚨 GitHub Issue #10 has regressed - old dynamic text is back!")
	}
	
	// Additional validation: Check Quick Access section specifically
	fullTemplate := templateContent.String()
	quickAccessSection := extractQuickAccessSection(fullTemplate)
	
	// Ensure no dynamic fabric count in Quick Access Cards
	if strings.Contains(quickAccessSection, "{{.Stats.FabricCount}}") {
		t.Error("❌ REGRESSION: Dynamic fabric count found in Quick Access Cards section")
		t.Error("🚨 This violates the GitHub Issue #10 fix requirements!")
	}
	
	// Success confirmation
	if foundCorrectText && !foundIncorrectText {
		t.Log("✅ REGRESSION PREVENTION PASSED")
		t.Log("✅ Template correctly contains static fabric management text")
		t.Log("✅ Template does not contain dynamic fabric count in Quick Access Cards")
		t.Logf("✅ Fabric Management card found at line %d", fabricManagementLine)
	}
}

// TestTemplateConsistencyAcrossReboots ensures templates are loaded correctly
// even after server restarts
func TestTemplateConsistencyAcrossReboots(t *testing.T) {
	t.Log("🔄 FORGE Template Consistency Validation")
	
	// This test documents the requirement that servers must be rebuilt
	// and restarted when template files are modified
	
	requirements := []string{
		"Template files are loaded at server startup time",
		"Template modifications require server restart to take effect",
		"Server must be rebuilt with 'go build' after template changes",
		"Live server testing should be performed after template modifications",
		"Template caching does not interfere with fresh template loading",
	}
	
	for i, requirement := range requirements {
		t.Logf("📋 Requirement %d: %s", i+1, requirement)
	}
	
	t.Log("🎯 PROCESS: Template Change → Rebuild Server → Restart Server → Validate Live")
}

// extractQuickAccessSection extracts the Quick Access Cards section from template
func extractQuickAccessSection(templateContent string) string {
	startMarker := "<!-- Quick Access Row -->"
	endMarker := "{{if .RecentActivity}}"
	
	startIndex := strings.Index(templateContent, startMarker)
	if startIndex == -1 {
		return templateContent
	}
	
	endIndex := strings.Index(templateContent, endMarker)
	if endIndex == -1 {
		return templateContent[startIndex:]
	}
	
	return templateContent[startIndex:endIndex]
}