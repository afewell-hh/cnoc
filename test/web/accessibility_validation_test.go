package web_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/monitoring"
	"github.com/hedgehog/cnoc/internal/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FORGE TDD RED PHASE: Accessibility Validation Testing
// Validates HTML structure, ARIA labels, keyboard navigation, and WCAG compliance
// This test suite ensures all pages meet accessibility standards

// AccessibilityRequirement defines accessibility validation criteria
type AccessibilityRequirement struct {
	Name        string
	Validator   func(string) []string // Returns list of violations
	Critical    bool                  // Whether this is a critical accessibility issue
}

// Accessibility requirements for WCAG 2.1 AA compliance
var accessibilityRequirements = []AccessibilityRequirement{
	{
		Name:      "Semantic HTML Structure",
		Validator: validateSemanticHTML,
		Critical:  true,
	},
	{
		Name:      "Proper Heading Hierarchy",
		Validator: validateHeadingHierarchy,
		Critical:  true,
	},
	{
		Name:      "Image Alt Attributes",
		Validator: validateImageAltText,
		Critical:  true,
	},
	{
		Name:      "Form Accessibility",
		Validator: validateFormAccessibility,
		Critical:  true,
	},
	{
		Name:      "Link Accessibility",
		Validator: validateLinkAccessibility,
		Critical:  false,
	},
	{
		Name:      "Color Contrast Indicators",
		Validator: validateColorContrastIndicators,
		Critical:  false,
	},
	{
		Name:      "Keyboard Navigation Support",
		Validator: validateKeyboardNavigation,
		Critical:  true,
	},
	{
		Name:      "ARIA Labels and Roles",
		Validator: validateARIALabels,
		Critical:  false,
	},
	{
		Name:      "Page Structure",
		Validator: validatePageStructure,
		Critical:  true,
	},
	{
		Name:      "Table Accessibility",
		Validator: validateTableAccessibility,
		Critical:  true,
	},
}

// TestComprehensiveAccessibilityValidation - FORGE RED PHASE
// Validates accessibility across all CNOC web pages
func TestComprehensiveAccessibilityValidation(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test all major pages for accessibility
	testPages := []struct {
		name string
		path string
	}{
		{"Homepage", "/"},
		{"VPCs List", "/crds/vpcs"},
		{"Servers List", "/crds/servers"},
		{"Connections List", "/crds/connections"},
		{"Switches List", "/crds/switches"},
		{"Switch Groups List", "/crds/switch-groups"},
		{"VLAN Namespaces List", "/crds/vlan-namespaces"},
		{"VPC Peerings List", "/crds/vpc-peerings"},
		{"VPC Attachments List", "/crds/vpc-attachments"},
		{"External Systems List", "/crds/external-systems"},
		{"External Attachments List", "/crds/external-attachments"},
		{"External Peerings List", "/crds/external-peerings"},
		{"IPv4 Namespaces List", "/crds/ipv4-namespaces"},
	}

	var totalViolations int
	var criticalViolations int

	for _, page := range testPages {
		t.Run(fmt.Sprintf("Accessibility_%s", strings.ReplaceAll(page.name, " ", "_")), func(t *testing.T) {
			// Get page content
			resp, err := http.Get(server.URL + page.path)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusOK, resp.StatusCode, 
				"Page %s should load successfully", page.name)

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			bodyStr := string(body)

			// Run all accessibility validations
			pageViolations := 0
			pageCriticalViolations := 0

			for _, requirement := range accessibilityRequirements {
				violations := requirement.Validator(bodyStr)
				
				if len(violations) > 0 {
					pageViolations += len(violations)
					if requirement.Critical {
						pageCriticalViolations += len(violations)
					}

					for _, violation := range violations {
						if requirement.Critical {
							t.Errorf("❌ CRITICAL ACCESSIBILITY VIOLATION: %s - %s on page %s", 
								requirement.Name, violation, page.name)
						} else {
							t.Logf("⚠️  ACCESSIBILITY WARNING: %s - %s on page %s", 
								requirement.Name, violation, page.name)
						}
					}
				}
			}

			totalViolations += pageViolations
			criticalViolations += pageCriticalViolations

			if pageViolations == 0 {
				t.Logf("✅ Page %s passed all accessibility validations", page.name)
			} else {
				t.Logf("📊 Page %s: %d violations (%d critical)", 
					page.name, pageViolations, pageCriticalViolations)
			}
		})
	}

	// Accessibility summary
	t.Run("Accessibility_Summary", func(t *testing.T) {
		t.Logf("=== ACCESSIBILITY VALIDATION SUMMARY ===")
		t.Logf("Total Violations: %d", totalViolations)
		t.Logf("Critical Violations: %d", criticalViolations)

		if criticalViolations > 0 {
			t.Errorf("❌ FORGE RED PHASE: %d critical accessibility violations detected across all pages", 
				criticalViolations)
			t.Error("System fails WCAG 2.1 AA compliance requirements")
		} else if totalViolations > 0 {
			t.Logf("⚠️  ACCESSIBILITY: %d non-critical violations detected", totalViolations)
			t.Log("System meets basic accessibility requirements but has room for improvement")
		} else {
			t.Log("✅ All accessibility validation tests passed - WCAG 2.1 AA compliant")
		}
	})
}

// validateSemanticHTML checks for proper semantic HTML5 element usage
func validateSemanticHTML(htmlStr string) []string {
	var violations []string

	// Required semantic elements
	requiredElements := map[string]string{
		"<main":    "Main content area",
		"<nav":     "Navigation structure", 
		"<header":  "Page header",
		"<section": "Content sections",
	}

	for element, description := range requiredElements {
		if !strings.Contains(htmlStr, element) {
			violations = append(violations, fmt.Sprintf("Missing %s (%s)", element, description))
		}
	}

	// Check for overuse of div elements (should use semantic elements instead)
	divCount := strings.Count(htmlStr, "<div")
	semanticCount := strings.Count(htmlStr, "<main") + strings.Count(htmlStr, "<nav") + 
					strings.Count(htmlStr, "<header") + strings.Count(htmlStr, "<section") +
					strings.Count(htmlStr, "<article") + strings.Count(htmlStr, "<aside")

	if divCount > semanticCount*3 {
		violations = append(violations, 
			fmt.Sprintf("Excessive div usage (%d divs vs %d semantic elements)", divCount, semanticCount))
	}

	return violations
}

// validateHeadingHierarchy checks for proper heading structure (h1, h2, h3, etc.)
func validateHeadingHierarchy(htmlStr string) []string {
	var violations []string

	// Extract all headings with their levels
	headingPattern := regexp.MustCompile(`<h([1-6])[^>]*>([^<]*)</h[1-6]>`)
	headings := headingPattern.FindAllStringSubmatch(htmlStr, -1)

	if len(headings) == 0 {
		violations = append(violations, "No heading elements found")
		return violations
	}

	// Check for h1 element (should have exactly one)
	h1Count := 0
	for _, heading := range headings {
		if heading[1] == "1" {
			h1Count++
		}
	}

	if h1Count == 0 {
		violations = append(violations, "Missing h1 element")
	} else if h1Count > 1 {
		violations = append(violations, fmt.Sprintf("Multiple h1 elements found (%d)", h1Count))
	}

	// Check for logical heading hierarchy (no skipping levels)
	prevLevel := 0
	for _, heading := range headings {
		level, _ := regexp.MatchString(`[1-6]`, heading[1])
		if level {
			currentLevel := int(heading[1][0] - '0')
			if prevLevel > 0 && currentLevel > prevLevel+1 {
				violations = append(violations, 
					fmt.Sprintf("Heading level skip: h%d followed by h%d", prevLevel, currentLevel))
			}
			prevLevel = currentLevel
		}
	}

	// Check for empty headings
	for _, heading := range headings {
		if strings.TrimSpace(heading[2]) == "" {
			violations = append(violations, 
				fmt.Sprintf("Empty h%s heading element", heading[1]))
		}
	}

	return violations
}

// validateImageAltText checks for proper alt attributes on images
func validateImageAltText(htmlStr string) []string {
	var violations []string

	// Find all img elements
	imgPattern := regexp.MustCompile(`<img[^>]*>`)
	images := imgPattern.FindAllString(htmlStr, -1)

	if len(images) == 0 {
		return violations // No images, no violations
	}

	// Check each image for alt attribute
	for i, img := range images {
		if !strings.Contains(img, "alt=") {
			violations = append(violations, fmt.Sprintf("Image %d missing alt attribute", i+1))
		} else {
			// Check for empty alt attributes (should have meaningful text or be explicitly empty)
			altPattern := regexp.MustCompile(`alt="([^"]*)"`)
			altMatch := altPattern.FindStringSubmatch(img)
			if len(altMatch) >= 2 {
				altText := strings.TrimSpace(altMatch[1])
				if altText == "" {
					// Empty alt is okay for decorative images, but check if it's likely decorative
					if !strings.Contains(img, "decorative") && !strings.Contains(img, "icon") {
						violations = append(violations, 
							fmt.Sprintf("Image %d has empty alt text (may need description)", i+1))
					}
				}
			}
		}
	}

	return violations
}

// validateFormAccessibility checks for accessible form elements
func validateFormAccessibility(htmlStr string) []string {
	var violations []string

	// Find all form elements
	formElements := []string{"input", "select", "textarea", "button"}
	
	for _, element := range formElements {
		pattern := regexp.MustCompile(fmt.Sprintf(`<%s[^>]*>`, element))
		elements := pattern.FindAllString(htmlStr, -1)

		for i, elem := range elements {
			// Check for label association or aria-label
			hasLabel := strings.Contains(elem, "aria-label=") || 
					   strings.Contains(elem, "aria-labelledby=") ||
					   strings.Contains(elem, "id=") // Assumes label[for] exists

			if !hasLabel && element != "button" {
				violations = append(violations, 
					fmt.Sprintf("%s element %d missing label or aria-label", element, i+1))
			}

			// Check for placeholder as only label (bad practice)
			if strings.Contains(elem, "placeholder=") && !hasLabel {
				violations = append(violations, 
					fmt.Sprintf("%s element %d uses placeholder as only label", element, i+1))
			}
		}
	}

	return violations
}

// validateLinkAccessibility checks for accessible link elements
func validateLinkAccessibility(htmlStr string) []string {
	var violations []string

	// Find all link elements
	linkPattern := regexp.MustCompile(`<a[^>]*>([^<]*)</a>`)
	links := linkPattern.FindAllStringSubmatch(htmlStr, -1)

	for i, link := range links {
		linkText := strings.TrimSpace(link[1])
		
		// Check for empty link text
		if linkText == "" {
			violations = append(violations, fmt.Sprintf("Link %d has no text content", i+1))
		}

		// Check for non-descriptive link text
		nonDescriptive := []string{"click here", "read more", "here", "more", "link"}
		for _, badText := range nonDescriptive {
			if strings.ToLower(linkText) == badText {
				violations = append(violations, 
					fmt.Sprintf("Link %d has non-descriptive text: '%s'", i+1, linkText))
			}
		}

		// Check for links that open in new window without indication
		if strings.Contains(link[0], "target=\"_blank\"") && 
		   !strings.Contains(link[0], "aria-label") {
			violations = append(violations, 
				fmt.Sprintf("Link %d opens in new window without indication", i+1))
		}
	}

	return violations
}

// validateColorContrastIndicators checks for potential color contrast issues
func validateColorContrastIndicators(htmlStr string) []string {
	var violations []string

	// Check for inline styles that might affect contrast
	inlineStylePattern := regexp.MustCompile(`style="[^"]*color[^"]*"`)
	inlineStyles := inlineStylePattern.FindAllString(htmlStr, -1)

	if len(inlineStyles) > 5 {
		violations = append(violations, 
			fmt.Sprintf("Many inline color styles (%d) - verify contrast ratios", len(inlineStyles)))
	}

	// Check for missing focus indicators
	if !strings.Contains(htmlStr, ":focus") && !strings.Contains(htmlStr, "focus") {
		violations = append(violations, "No focus indicators detected in CSS")
	}

	return violations
}

// validateKeyboardNavigation checks for keyboard navigation support
func validateKeyboardNavigation(htmlStr string) []string {
	var violations []string

	// Check for tabindex usage
	tabindexPattern := regexp.MustCompile(`tabindex="([^"]*)"`)
	tabindexElements := tabindexPattern.FindAllStringSubmatch(htmlStr, -1)

	for i, elem := range tabindexElements {
		tabindex := elem[1]
		if tabindex != "0" && tabindex != "-1" {
			violations = append(violations, 
				fmt.Sprintf("Element %d uses positive tabindex (%s) - avoid unless necessary", i+1, tabindex))
		}
	}

	// Check for skip links
	if !strings.Contains(htmlStr, "skip") && !strings.Contains(htmlStr, "Skip") {
		violations = append(violations, "No skip navigation link detected")
	}

	// Check for focus management indicators
	focusableElements := []string{"button", "input", "select", "textarea", "a"}
	focusableCount := 0

	for _, element := range focusableElements {
		focusableCount += strings.Count(htmlStr, "<"+element)
	}

	if focusableCount > 10 && !strings.Contains(htmlStr, "aria-") {
		violations = append(violations, 
			"Many focusable elements with no ARIA support - may need focus management")
	}

	return violations
}

// validateARIALabels checks for proper ARIA label usage
func validateARIALabels(htmlStr string) []string {
	var violations []string

	// Check for ARIA landmarks
	landmarks := []string{"aria-label", "role=", "aria-labelledby", "aria-describedby"}
	hasARIA := false

	for _, landmark := range landmarks {
		if strings.Contains(htmlStr, landmark) {
			hasARIA = true
			break
		}
	}

	if !hasARIA {
		violations = append(violations, "No ARIA labels or landmarks detected")
	}

	// Check for invalid ARIA attributes
	ariaPattern := regexp.MustCompile(`aria-([^=]+)="[^"]*"`)
	ariaAttributes := ariaPattern.FindAllStringSubmatch(htmlStr, -1)

	validARIAAttributes := map[string]bool{
		"label": true, "labelledby": true, "describedby": true, "hidden": true,
		"expanded": true, "controls": true, "owns": true, "live": true,
		"atomic": true, "relevant": true, "busy": true, "disabled": true,
	}

	for _, attr := range ariaAttributes {
		if len(attr) >= 2 && !validARIAAttributes[attr[1]] {
			violations = append(violations, 
				fmt.Sprintf("Unknown ARIA attribute: aria-%s", attr[1]))
		}
	}

	return violations
}

// validatePageStructure checks for proper page structure
func validatePageStructure(htmlStr string) []string {
	var violations []string

	// Check for DOCTYPE
	if !strings.Contains(htmlStr, "<!DOCTYPE html>") {
		violations = append(violations, "Missing HTML5 DOCTYPE declaration")
	}

	// Check for lang attribute
	if !strings.Contains(htmlStr, "lang=") {
		violations = append(violations, "Missing lang attribute on html element")
	}

	// Check for title element
	if !strings.Contains(htmlStr, "<title>") {
		violations = append(violations, "Missing title element")
	}

	// Check for meta charset
	if !strings.Contains(htmlStr, "charset=") {
		violations = append(violations, "Missing charset declaration")
	}

	// Check for viewport meta tag (responsive design)
	if !strings.Contains(htmlStr, "name=\"viewport\"") {
		violations = append(violations, "Missing viewport meta tag")
	}

	return violations
}

// validateTableAccessibility checks for accessible table markup
func validateTableAccessibility(htmlStr string) []string {
	var violations []string

	// Find all tables
	tableCount := strings.Count(htmlStr, "<table")
	
	if tableCount == 0 {
		return violations // No tables, no violations
	}

	// Check for table headers
	thCount := strings.Count(htmlStr, "<th")
	if tableCount > 0 && thCount == 0 {
		violations = append(violations, "Tables found without header cells (<th>)")
	}

	// Check for table captions
	captionCount := strings.Count(htmlStr, "<caption>")
	if tableCount > captionCount {
		violations = append(violations, 
			fmt.Sprintf("%d tables missing captions (found %d captions for %d tables)", 
				tableCount-captionCount, captionCount, tableCount))
	}

	// Check for scope attributes in complex tables
	scopeCount := strings.Count(htmlStr, "scope=")
	if tableCount > 1 && scopeCount == 0 {
		violations = append(violations, "Complex tables missing scope attributes")
	}

	return violations
}

// TestAccessibilityWithScreenReader - FORGE RED PHASE
// Simulates screen reader interaction patterns
func TestAccessibilityWithScreenReader(t *testing.T) {
	// Setup test server
	metricsCollector := monitoring.NewMetricsCollector()
	handler, err := web.NewWebHandler(metricsCollector)
	require.NoError(t, err)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)
	server := httptest.NewServer(router)
	defer server.Close()

	// Test homepage for screen reader compatibility
	resp, err := http.Get(server.URL + "/")
	require.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	bodyStr := string(body)

	t.Run("Screen_Reader_Navigation", func(t *testing.T) {
		// Check for logical reading order
		mainContentIndex := strings.Index(bodyStr, "<main")
		navIndex := strings.Index(bodyStr, "<nav")

		if mainContentIndex > 0 && navIndex > 0 && navIndex > mainContentIndex {
			t.Error("❌ SCREEN READER: Navigation appears after main content - poor reading order")
		}

		// Check for sufficient heading structure for navigation
		headingPattern := regexp.MustCompile(`<h[1-6][^>]*>`)
		headings := headingPattern.FindAllString(bodyStr, -1)

		if len(headings) < 3 {
			t.Errorf("❌ SCREEN READER: Insufficient headings (%d) for navigation", len(headings))
		}
	})

	t.Run("Screen_Reader_Content_Structure", func(t *testing.T) {
		// Check for meaningful content structure
		if !strings.Contains(bodyStr, "role=") && !strings.Contains(bodyStr, "aria-") {
			t.Error("❌ SCREEN READER: No ARIA roles or labels for enhanced navigation")
		}

		// Check for skip links
		if !strings.Contains(bodyStr, "skip") && !strings.Contains(bodyStr, "Skip") {
			t.Error("❌ SCREEN READER: No skip navigation links found")
		}
	})
}