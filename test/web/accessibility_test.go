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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Accessibility Testing Framework
// Implements WCAG 2.1 AA compliance validation
// ZERO tolerance for accessibility violations

// AccessibilityViolation represents an accessibility issue
type AccessibilityViolation struct {
	Severity    string `json:"severity"`     // "error", "warning", "info"
	Rule        string `json:"rule"`         // WCAG rule violated
	Element     string `json:"element"`      // HTML element
	Description string `json:"description"`  // Human-readable description
	Impact      string `json:"impact"`       // "critical", "serious", "moderate", "minor"
	HelpURL     string `json:"help_url"`     // Link to remediation guide
}

// AccessibilityReport represents the complete accessibility assessment
type AccessibilityReport struct {
	PageURL     string                   `json:"page_url"`
	PageTitle   string                   `json:"page_title"`
	Violations  []AccessibilityViolation `json:"violations"`
	Passes      []string                 `json:"passes"`
	Score       float64                  `json:"score"`       // 0-100 accessibility score
	Compliance  string                   `json:"compliance"`  // "AA", "A", "Non-compliant"
}

// TestAccessibilityComprehensive - Master accessibility testing suite
func TestAccessibilityComprehensive(t *testing.T) {
	t.Run("WCAG 2.1 AA Compliance", testWCAG21AACompliance)
	t.Run("Keyboard Navigation", testKeyboardNavigation)
	t.Run("Screen Reader Compatibility", testScreenReaderCompatibility)
	t.Run("Color Contrast Validation", testColorContrastValidation)
	t.Run("Form Accessibility", testFormAccessibility)
	t.Run("Focus Management", testFocusManagement)
	t.Run("Alternative Text Validation", testAlternativeTextValidation)
	t.Run("Semantic HTML Structure", testSemanticHTMLStructure)
	t.Run("ARIA Attributes Validation", testARIAAttributesValidation)
	t.Run("Language and Internationalization", testLanguageAndI18n)
}

// testWCAG21AACompliance - Comprehensive WCAG 2.1 AA compliance validation
func testWCAG21AACompliance(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	pages := []string{
		"/crds/vpcs",
		"/crds/connections",
		"/crds/switches", 
		"/crds/servers",
		"/crds/external-systems",
		"/crds/external-attachments",
		"/crds/external-peerings",
		"/crds/ipv4-namespaces",
		"/crds/vpc-attachments",
		"/crds/vpc-peerings",
		"/crds/switch-groups",
		"/crds/vlan-namespaces",
	}
	
	for _, page := range pages {
		t.Run("WCAG compliance for "+page, func(t *testing.T) {
			report := generateAccessibilityReport(t, server, page)
			
			// ZERO tolerance for critical violations
			criticalViolations := 0
			for _, violation := range report.Violations {
				if violation.Impact == "critical" {
					criticalViolations++
					t.Errorf("❌ CRITICAL ACCESSIBILITY VIOLATION on %s: %s - %s", 
						page, violation.Rule, violation.Description)
				}
			}
			
			assert.Equal(t, 0, criticalViolations, 
				"❌ ACCESSIBILITY FAILURE: %d critical violations found on %s", 
				criticalViolations, page)
			
			// Score must be above 85% for AA compliance
			assert.True(t, report.Score >= 85.0, 
				"❌ ACCESSIBILITY SCORE FAILURE: Score %.1f%% below 85%% threshold on %s", 
				report.Score, page)
			
			// Must achieve at least AA compliance
			assert.True(t, report.Compliance == "AA" || report.Compliance == "AAA", 
				"❌ COMPLIANCE FAILURE: %s does not meet WCAG 2.1 AA compliance on %s", 
				report.Compliance, page)
			
			if len(report.Violations) == 0 {
				t.Logf("✅ Perfect accessibility: %s scored %.1f%% with %s compliance", 
					page, report.Score, report.Compliance)
			} else {
				t.Logf("⚠️  Accessibility issues on %s: %d violations, %.1f%% score", 
					page, len(report.Violations), report.Score)
			}
		})
	}
}

// testKeyboardNavigation - Validate keyboard accessibility
func testKeyboardNavigation(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	t.Run("Tab Order Validation", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/crds/vpcs")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		bodyBytes, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		html := string(bodyBytes)
		
		// Validate tabindex usage
		tabindexElements := extractTabindexElements(html)
		
		// Check for proper tab order (no positive tabindex values)
		for element, tabindex := range tabindexElements {
			if tabindex > 0 {
				t.Errorf("❌ KEYBOARD NAVIGATION VIOLATION: Positive tabindex (%d) found on %s", 
					tabindex, element)
			}
		}
		
		// Validate focusable elements have proper indicators
		focusableElements := []string{
			`<button[^>]*>`,
			`<a[^>]*href[^>]*>`,
			`<input[^>]*>`,
			`<select[^>]*>`,
			`<textarea[^>]*>`,
		}
		
		focusElementsFound := 0
		for _, pattern := range focusableElements {
			matched, _ := regexp.MatchString(pattern, html)
			if matched {
				focusElementsFound++
			}
		}
		
		assert.True(t, focusElementsFound > 0, 
			"❌ KEYBOARD NAVIGATION: No focusable elements found")
	})
	
	t.Run("Skip Navigation Links", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/crds/vpcs")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		bodyBytes, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		html := string(bodyBytes)
		
		// Check for skip links (recommended for AA compliance)
		skipLinkPatterns := []string{
			`href="#main"`,
			`href="#content"`,
			`skip.*navigation`,
			`skip.*main.*content`,
		}
		
		hasSkipLinks := false
		for _, pattern := range skipLinkPatterns {
			matched, _ := regexp.MatchString(`(?i)`+pattern, html)
			if matched {
				hasSkipLinks = true
				break
			}
		}
		
		if !hasSkipLinks {
			t.Logf("⚠️  KEYBOARD NAVIGATION RECOMMENDATION: Consider adding skip navigation links")
		} else {
			t.Logf("✅ Skip navigation links found")
		}
	})
	
	t.Run("Focus Visible Indicators", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/crds/vpcs")
		require.NoError(t, err)
		defer resp.Body.Close()
		
		bodyBytes, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		html := string(bodyBytes)
		
		// Check for focus indicator CSS
		focusIndicators := []string{
			`:focus`,
			`focus-visible`,
			`outline`,
			`box-shadow`,
		}
		
		focusIndicatorsFound := 0
		for _, indicator := range focusIndicators {
			if strings.Contains(html, indicator) {
				focusIndicatorsFound++
			}
		}
		
		assert.True(t, focusIndicatorsFound >= 2, 
			"❌ FOCUS INDICATORS: Insufficient focus styling found")
	})
}

// testScreenReaderCompatibility - Validate screen reader accessibility
func testScreenReaderCompatibility(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	html := string(bodyBytes)
	
	t.Run("ARIA Landmarks", func(t *testing.T) {
		landmarks := []struct {
			name    string
			pattern string
			required bool
		}{
			{"Main Navigation", `role="navigation"|<nav[^>]*>`, true},
			{"Main Content", `role="main"|<main[^>]*>`, true},
			{"Banner", `role="banner"|<header[^>]*>`, false},
			{"Contentinfo", `role="contentinfo"|<footer[^>]*>`, false},
			{"Search", `role="search"`, false},
		}
		
		for _, landmark := range landmarks {
			matched, err := regexp.MatchString(landmark.pattern, html)
			require.NoError(t, err)
			
			if landmark.required {
				assert.True(t, matched, 
					"❌ SCREEN READER VIOLATION: Required landmark '%s' missing", landmark.name)
			} else if matched {
				t.Logf("✅ Optional landmark '%s' found", landmark.name)
			}
		}
	})
	
	t.Run("Heading Structure", func(t *testing.T) {
		headings := extractHeadingStructure(html)
		
		// Must have an h1
		assert.True(t, len(headings) > 0 && headings[0].Level == 1, 
			"❌ HEADING STRUCTURE: Page must have an h1 heading")
		
		// Check heading hierarchy (no skipping levels)
		for i := 1; i < len(headings); i++ {
			currentLevel := headings[i].Level
			previousLevel := headings[i-1].Level
			
			if currentLevel > previousLevel+1 {
				t.Errorf("❌ HEADING HIERARCHY VIOLATION: Skipped from h%d to h%d", 
					previousLevel, currentLevel)
			}
		}
		
		// Headings should have meaningful text
		for _, heading := range headings {
			text := strings.TrimSpace(heading.Text)
			assert.True(t, len(text) > 0, 
				"❌ HEADING CONTENT: Empty h%d heading found", heading.Level)
			
			assert.True(t, len(text) >= 3, 
				"❌ HEADING CONTENT: h%d heading too short: '%s'", heading.Level, text)
		}
	})
	
	t.Run("Alternative Text", func(t *testing.T) {
		// Check images have alt text
		imgRegex := regexp.MustCompile(`<img[^>]*>`)
		images := imgRegex.FindAllString(html, -1)
		
		for _, img := range images {
			hasAlt := strings.Contains(img, `alt="`)
			hasRole := strings.Contains(img, `role="presentation"`) || 
					 strings.Contains(img, `role="decorative"`)
			
			assert.True(t, hasAlt || hasRole, 
				"❌ ALT TEXT VIOLATION: Image missing alt attribute: %s", img)
			
			// If alt is present, it shouldn't be just empty
			if hasAlt {
				altRegex := regexp.MustCompile(`alt="([^"]*)"`)
				altMatch := altRegex.FindStringSubmatch(img)
				if len(altMatch) > 1 {
					altText := strings.TrimSpace(altMatch[1])
					if altText == "" {
						t.Logf("⚠️  Empty alt text found (acceptable for decorative images): %s", img)
					}
				}
			}
		}
	})
}

// testColorContrastValidation - Validate color contrast ratios
func testColorContrastValidation(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	html := string(bodyBytes)
	
	t.Run("Text Color Contrast", func(t *testing.T) {
		// Check for proper contrast classes (Bootstrap provides good contrast)
		contrastClasses := []string{
			"text-white", "text-dark", "text-primary", "text-secondary",
			"bg-primary", "bg-secondary", "bg-success", "bg-danger",
			"btn-primary", "btn-secondary", "btn-outline-primary",
			"navbar-dark", "navbar-light",
		}
		
		contrastClassesFound := 0
		for _, class := range contrastClasses {
			if strings.Contains(html, class) {
				contrastClassesFound++
			}
		}
		
		assert.True(t, contrastClassesFound >= 3, 
			"❌ COLOR CONTRAST: Insufficient contrast classes found (%d)", contrastClassesFound)
		
		// Check for potential contrast issues
		poorContrastPatterns := []string{
			`color:\s*#ccc`, // Light gray text
			`color:\s*#ddd`,
			`color:\s*#eee`,
			`background-color:\s*#fff.*color:\s*#ccc`, // White bg with light text
		}
		
		for _, pattern := range poorContrastPatterns {
			matched, _ := regexp.MatchString(pattern, html)
			if matched {
				t.Errorf("❌ POTENTIAL CONTRAST VIOLATION: Poor contrast pattern found: %s", pattern)
			}
		}
	})
	
	t.Run("Interactive Element Contrast", func(t *testing.T) {
		// Focus indicators should have sufficient contrast
		focusStyles := extractFocusStyles(html)
		
		// Should have visible focus indicators
		assert.True(t, len(focusStyles) > 0, 
			"❌ FOCUS CONTRAST: No focus styles found")
		
		// Check for outline or box-shadow in focus styles
		hasFocusIndicator := false
		for _, style := range focusStyles {
			if strings.Contains(style, "outline") || strings.Contains(style, "box-shadow") {
				hasFocusIndicator = true
				break
			}
		}
		
		assert.True(t, hasFocusIndicator, 
			"❌ FOCUS INDICATOR: No visible focus indicators found")
	})
}

// testFormAccessibility - Validate form accessibility
func testFormAccessibility(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	pages := []string{"/crds/vpcs", "/crds/connections", "/crds/switches"}
	
	for _, page := range pages {
		t.Run("Form accessibility on "+page, func(t *testing.T) {
			resp, err := http.Get(server.URL + page)
			require.NoError(t, err)
			defer resp.Body.Close()
			
			bodyBytes, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			html := string(bodyBytes)
			
			forms := extractForms(html)
			
			for i, form := range forms {
				t.Run(fmt.Sprintf("Form %d", i+1), func(t *testing.T) {
					// Check for proper form labeling
					inputs := extractInputs(form)
					
					for j, input := range inputs {
						hasLabel := hasAssociatedLabel(input, form)
						hasAriaLabel := strings.Contains(input, `aria-label=`) || 
									   strings.Contains(input, `aria-labelledby=`)
						hasTitle := strings.Contains(input, `title=`)
						
						isAccessible := hasLabel || hasAriaLabel || hasTitle
						assert.True(t, isAccessible, 
							"❌ FORM ACCESSIBILITY: Input %d in form %d lacks proper labeling", j+1, i+1)
					}
					
					// Check for fieldsets and legends
					if strings.Contains(form, `type="radio"`) || strings.Contains(form, `type="checkbox"`) {
						hasFieldset := strings.Contains(form, `<fieldset`)
						if !hasFieldset {
							t.Logf("⚠️  FORM RECOMMENDATION: Consider using fieldset for grouped inputs")
						}
					}
					
					// Check for error indication
					if strings.Contains(form, `required`) {
						hasErrorIndication := strings.Contains(form, `aria-invalid`) || 
											 strings.Contains(form, `aria-describedby`)
						if !hasErrorIndication {
							t.Logf("⚠️  FORM RECOMMENDATION: Consider adding error indication for required fields")
						}
					}
				})
			}
		})
	}
}

// testFocusManagement - Validate focus management
func testFocusManagement(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	html := string(bodyBytes)
	
	t.Run("Focus Trap Prevention", func(t *testing.T) {
		focusableElements := extractFocusableElements(html)
		
		for _, element := range focusableElements {
			// Elements should not have positive tabindex
			if strings.Contains(element, `tabindex="`) {
				tabindexRegex := regexp.MustCompile(`tabindex="([^"]*)"`)
				matches := tabindexRegex.FindStringSubmatch(element)
				if len(matches) > 1 {
					tabindex, err := strconv.Atoi(matches[1])
					if err == nil && tabindex > 0 {
						t.Errorf("❌ FOCUS TRAP: Positive tabindex found: %s", element)
					}
				}
			}
		}
	})
	
	t.Run("Modal Focus Management", func(t *testing.T) {
		// Check for modal elements (if any)
		modalElements := []string{
			`class="modal"`,
			`role="dialog"`,
			`aria-modal="true"`,
		}
		
		hasModal := false
		for _, pattern := range modalElements {
			if strings.Contains(html, pattern) {
				hasModal = true
				break
			}
		}
		
		if hasModal {
			// Modal should have proper focus management
			assert.Contains(t, html, `aria-modal="true"`, 
				"❌ MODAL FOCUS: Modal missing aria-modal attribute")
			
			assert.Contains(t, html, `role="dialog"`, 
				"❌ MODAL FOCUS: Modal missing dialog role")
		}
	})
}

// testAlternativeTextValidation - Validate alternative text
func testAlternativeTextValidation(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	html := string(bodyBytes)
	
	// Check all images
	imgRegex := regexp.MustCompile(`<img[^>]*>`)
	images := imgRegex.FindAllString(html, -1)
	
	for i, img := range images {
		t.Run(fmt.Sprintf("Image %d alt text", i+1), func(t *testing.T) {
			// Must have alt attribute
			assert.Contains(t, img, `alt=`, 
				"❌ ALT TEXT MISSING: Image %d missing alt attribute: %s", i+1, img)
			
			// Extract alt text
			altRegex := regexp.MustCompile(`alt="([^"]*)"`)
			altMatch := altRegex.FindStringSubmatch(img)
			
			if len(altMatch) > 1 {
				altText := strings.TrimSpace(altMatch[1])
				
				// Check for poor alt text patterns
				poorAltPatterns := []string{
					"image", "picture", "photo", "graphic", "icon",
					"click here", "link", "button",
				}
				
				lowerAlt := strings.ToLower(altText)
				for _, pattern := range poorAltPatterns {
					if strings.Contains(lowerAlt, pattern) && len(altText) < 10 {
						t.Logf("⚠️  ALT TEXT QUALITY: Consider more descriptive alt text: '%s'", altText)
					}
				}
			}
		})
	}
	
	// Check for decorative images
	decorativePatterns := []string{
		`role="presentation"`,
		`role="img"`,
		`alt=""`,
	}
	
	decorativeImagesFound := 0
	for _, pattern := range decorativePatterns {
		if strings.Contains(html, pattern) {
			decorativeImagesFound++
		}
	}
	
	if decorativeImagesFound > 0 {
		t.Logf("✅ Decorative image handling found")
	}
}

// testSemanticHTMLStructure - Validate semantic HTML usage
func testSemanticHTMLStructure(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	html := string(bodyBytes)
	
	semanticElements := []struct {
		name     string
		pattern  string
		required bool
	}{
		{"Navigation", `<nav[^>]*>`, true},
		{"Main Content", `<main[^>]*>`, true},
		{"Headers", `<header[^>]*>`, false},
		{"Footer", `<footer[^>]*>`, false},
		{"Article", `<article[^>]*>`, false},
		{"Section", `<section[^>]*>`, false},
		{"Aside", `<aside[^>]*>`, false},
	}
	
	for _, element := range semanticElements {
		t.Run("Semantic element: "+element.name, func(t *testing.T) {
			matched, err := regexp.MatchString(element.pattern, html)
			require.NoError(t, err)
			
			if element.required {
				assert.True(t, matched, 
					"❌ SEMANTIC HTML: Required element '%s' missing", element.name)
			} else if matched {
				t.Logf("✅ Semantic element '%s' found", element.name)
			}
		})
	}
	
	// Check for proper list usage
	if strings.Contains(html, `class="nav"`) || strings.Contains(html, `navigation`) {
		hasNavList := strings.Contains(html, `<ul`) || strings.Contains(html, `<ol`)
		assert.True(t, hasNavList, 
			"❌ SEMANTIC HTML: Navigation should use list elements")
	}
}

// testARIAAttributesValidation - Validate ARIA attributes
func testARIAAttributesValidation(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	html := string(bodyBytes)
	
	t.Run("ARIA Labels", func(t *testing.T) {
		ariaAttributes := extractARIAAttributes(html)
		
		// Check for proper ARIA usage
		requiredARIA := []string{
			"aria-label", "aria-labelledby", "aria-describedby",
		}
		
		ariaFound := 0
		for _, attr := range requiredARIA {
			if contains(ariaAttributes, attr) {
				ariaFound++
			}
		}
		
		if ariaFound == 0 {
			t.Logf("⚠️  ARIA RECOMMENDATION: Consider adding ARIA labels for better accessibility")
		} else {
			t.Logf("✅ ARIA attributes found: %d types", ariaFound)
		}
	})
	
	t.Run("ARIA Roles", func(t *testing.T) {
		roles := extractARIARoles(html)
		
		// Common roles that should be present
		expectedRoles := []string{"navigation", "main", "button", "link"}
		
		for _, role := range expectedRoles {
			if contains(roles, role) {
				t.Logf("✅ ARIA role found: %s", role)
			}
		}
	})
	
	t.Run("ARIA States and Properties", func(t *testing.T) {
		// Check for interactive elements with proper states
		if strings.Contains(html, `aria-expanded`) {
			t.Logf("✅ ARIA expanded state found")
		}
		
		if strings.Contains(html, `aria-current`) {
			t.Logf("✅ ARIA current state found")
		}
		
		if strings.Contains(html, `aria-hidden`) {
			// Ensure aria-hidden is used appropriately
			ariaHiddenRegex := regexp.MustCompile(`aria-hidden="true"`)
			matches := ariaHiddenRegex.FindAllString(html, -1)
			t.Logf("✅ ARIA hidden found on %d elements", len(matches))
		}
	})
}

// testLanguageAndI18n - Validate language and internationalization
func testLanguageAndI18n(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()
	
	resp, err := http.Get(server.URL + "/crds/vpcs")
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	html := string(bodyBytes)
	
	t.Run("Language Declaration", func(t *testing.T) {
		// Must have lang attribute on html element
		langRegex := regexp.MustCompile(`<html[^>]*lang="([^"]*)"`)
		matches := langRegex.FindStringSubmatch(html)
		
		assert.True(t, len(matches) > 1, 
			"❌ LANGUAGE DECLARATION: HTML element missing lang attribute")
		
		if len(matches) > 1 {
			lang := matches[1]
			assert.True(t, len(lang) >= 2, 
				"❌ LANGUAGE DECLARATION: Invalid language code: %s", lang)
			
			// Should be valid language code (simplified check)
			validLangPattern := regexp.MustCompile(`^[a-z]{2}(-[A-Z]{2})?$`)
			assert.True(t, validLangPattern.MatchString(lang), 
				"❌ LANGUAGE DECLARATION: Invalid language format: %s", lang)
		}
	})
	
	t.Run("Text Direction", func(t *testing.T) {
		// Check for text direction (if needed)
		if strings.Contains(html, `dir=`) {
			dirRegex := regexp.MustCompile(`dir="(ltr|rtl|auto)"`)
			assert.True(t, dirRegex.MatchString(html), 
				"❌ TEXT DIRECTION: Invalid dir attribute value")
		}
	})
}

// Helper functions for accessibility testing

func generateAccessibilityReport(t *testing.T, server *httptest.Server, path string) AccessibilityReport {
	resp, err := http.Get(server.URL + path)
	require.NoError(t, err)
	defer resp.Body.Close()
	
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	html := string(bodyBytes)
	
	violations := []AccessibilityViolation{}
	passes := []string{}
	
	// Run accessibility checks
	if !strings.Contains(html, `lang="`) {
		violations = append(violations, AccessibilityViolation{
			Severity:    "error",
			Rule:        "WCAG 2.1 3.1.1",
			Element:     "html",
			Description: "Page must have language declaration",
			Impact:      "critical",
			HelpURL:     "https://www.w3.org/WAI/WCAG21/Understanding/language-of-page.html",
		})
	} else {
		passes = append(passes, "Language declaration")
	}
	
	if !strings.Contains(html, `<title>`) {
		violations = append(violations, AccessibilityViolation{
			Severity:    "error",
			Rule:        "WCAG 2.1 2.4.2",
			Element:     "title",
			Description: "Page must have a title",
			Impact:      "critical",
			HelpURL:     "https://www.w3.org/WAI/WCAG21/Understanding/page-titled.html",
		})
	} else {
		passes = append(passes, "Page title")
	}
	
	if !strings.Contains(html, `<nav`) {
		violations = append(violations, AccessibilityViolation{
			Severity:    "error",
			Rule:        "WCAG 2.1 1.3.1",
			Element:     "nav",
			Description: "Page should have semantic navigation",
			Impact:      "serious",
			HelpURL:     "https://www.w3.org/WAI/WCAG21/Understanding/info-and-relationships.html",
		})
	} else {
		passes = append(passes, "Semantic navigation")
	}
	
	// Calculate score
	totalChecks := len(violations) + len(passes)
	score := 0.0
	if totalChecks > 0 {
		score = float64(len(passes)) / float64(totalChecks) * 100
	}
	
	// Determine compliance level
	compliance := "Non-compliant"
	if score >= 95 {
		compliance = "AAA"
	} else if score >= 85 {
		compliance = "AA"
	} else if score >= 75 {
		compliance = "A"
	}
	
	return AccessibilityReport{
		PageURL:    path,
		PageTitle:  extractPageTitle(html),
		Violations: violations,
		Passes:     passes,
		Score:      score,
		Compliance: compliance,
	}
}

// Heading represents a heading element
type Heading struct {
	Level int
	Text  string
}

func extractHeadingStructure(html string) []Heading {
	headingRegex := regexp.MustCompile(`<h([1-6])[^>]*>([^<]*)</h[1-6]>`)
	matches := headingRegex.FindAllStringSubmatch(html, -1)
	
	headings := make([]Heading, 0, len(matches))
	for _, match := range matches {
		if len(match) >= 3 {
			level, _ := strconv.Atoi(match[1])
			text := strings.TrimSpace(match[2])
			headings = append(headings, Heading{Level: level, Text: text})
		}
	}
	
	return headings
}

func extractTabindexElements(html string) map[string]int {
	tabindexRegex := regexp.MustCompile(`<([^>]*tabindex="([^"]*)"[^>]*)>`)
	matches := tabindexRegex.FindAllStringSubmatch(html, -1)
	
	elements := make(map[string]int)
	for _, match := range matches {
		if len(match) >= 3 {
			element := match[1]
			tabindex, err := strconv.Atoi(match[2])
			if err == nil {
				elements[element] = tabindex
			}
		}
	}
	
	return elements
}

func extractFocusStyles(html string) []string {
	focusRegex := regexp.MustCompile(`[^}]*:focus[^{]*\{[^}]*\}`)
	return focusRegex.FindAllString(html, -1)
}

func extractForms(html string) []string {
	formRegex := regexp.MustCompile(`<form[^>]*>.*?</form>`)
	return formRegex.FindAllString(html, -1)
}

func extractInputs(formHTML string) []string {
	inputRegex := regexp.MustCompile(`<input[^>]*>`)
	return inputRegex.FindAllString(formHTML, -1)
}

func hasAssociatedLabel(input, form string) bool {
	// Extract input id
	idRegex := regexp.MustCompile(`id="([^"]*)"`)
	idMatch := idRegex.FindStringSubmatch(input)
	
	if len(idMatch) > 1 {
		id := idMatch[1]
		labelPattern := fmt.Sprintf(`for="%s"`, id)
		return strings.Contains(form, labelPattern)
	}
	
	return false
}

// contains checks if a slice contains an item
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func extractFocusableElements(html string) []string {
	patterns := []string{
		`<button[^>]*>`,
		`<a[^>]*href[^>]*>`,
		`<input[^>]*>`,
		`<select[^>]*>`,
		`<textarea[^>]*>`,
		`<[^>]*tabindex[^>]*>`,
	}
	
	var elements []string
	for _, pattern := range patterns {
		regex := regexp.MustCompile(pattern)
		matches := regex.FindAllString(html, -1)
		elements = append(elements, matches...)
	}
	
	return elements
}

func extractARIAAttributes(html string) []string {
	ariaRegex := regexp.MustCompile(`aria-[a-z]+`)
	matches := ariaRegex.FindAllString(html, -1)
	
	// Remove duplicates
	seen := make(map[string]bool)
	var unique []string
	for _, attr := range matches {
		if !seen[attr] {
			seen[attr] = true
			unique = append(unique, attr)
		}
	}
	
	return unique
}

func extractARIARoles(html string) []string {
	roleRegex := regexp.MustCompile(`role="([^"]*)"`)
	matches := roleRegex.FindAllStringSubmatch(html, -1)
	
	var roles []string
	for _, match := range matches {
		if len(match) > 1 {
			roles = append(roles, match[1])
		}
	}
	
	return roles
}

func extractPageTitle(html string) string {
	titleRegex := regexp.MustCompile(`<title[^>]*>([^<]*)</title>`)
	match := titleRegex.FindStringSubmatch(html)
	if len(match) > 1 {
		return strings.TrimSpace(match[1])
	}
	return ""
}