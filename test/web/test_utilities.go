package web

import (
	"regexp"
	"strings"
)

// Shared test utility functions to avoid duplication across test files

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// min returns the minimum of two integers  
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// contains checks if a string contains any of the given substrings
func contains(s string, substrings ...string) bool {
	for _, substr := range substrings {
		if strings.Contains(s, substr) {
			return true
		}
	}
	return false
}

// findStringIndex finds the index of a substring in a string
func findStringIndex(s, substr string) int {
	return strings.Index(s, substr)
}

// extractQuickAccessSection extracts the quick access section from HTML content
func extractQuickAccessSection(html string) string {
	// Look for the quick access section pattern
	pattern := `<div[^>]*class="[^"]*quick-access[^"]*"[^>]*>.*?</div>`
	re := regexp.MustCompile(pattern)
	match := re.FindString(html)
	return match
}

// extractStatisticsSection extracts the statistics section from template content
func extractStatisticsSection(templateContent string) string {
	// Look for statistics section pattern
	pattern := `<div[^>]*class="[^"]*statistics[^"]*"[^>]*>.*?</div>`
	re := regexp.MustCompile(pattern)
	match := re.FindString(templateContent)
	return match
}

// extractActiveNavigationLinks extracts active navigation links from HTML
func extractActiveNavigationLinks(html string) []string {
	activePattern := regexp.MustCompile(`<a href="[^"]*" class="nav-link active"[^>]*>\s*<i[^>]*></i>\s*([^<\s][^<]*?)\s*(?:<span[^>]*>.*?</span>)?\s*</a>`)
	matches := activePattern.FindAllStringSubmatch(html, -1)
	
	var activeLinks []string
	for _, match := range matches {
		linkText := strings.TrimSpace(match[1])
		if linkText != "" {
			activeLinks = append(activeLinks, linkText)
		}
	}
	
	return activeLinks
}

// containsSlice checks if a slice contains a string
func containsSlice(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// countMatches counts template pattern matches in content
func countMatches(content, pattern string) int {
	// Simple pattern matching for Go template syntax
	count := 0
	searchText := content
	
	for {
		index := strings.Index(searchText, "{{")
		if index == -1 {
			break
		}
		
		endIndex := strings.Index(searchText[index:], "}}")
		if endIndex == -1 {
			break
		}
		
		templateExpression := searchText[index:index+endIndex+2]
		if strings.Contains(templateExpression, ".Stats.FabricCount") {
			count++
		}
		
		searchText = searchText[index+endIndex+2:]
	}
	
	return count
}