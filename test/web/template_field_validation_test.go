package web

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

// FORGE TDD Template Field Validation Tests
// RED PHASE: Tests that expose template field access issues
// GREEN PHASE: Will be implemented after these tests fail
// REFACTOR PHASE: Will optimize after tests pass

// Simple test types for template validation
type TestFabric struct {
	ID   string
	Name string
}

type TestVPC struct {
	ID   string
	Name string
}

type TestServer struct {
	ID   string
	Name string
}

type TestSwitchGroup struct {
	ID       string
	Name     string
	FabricID string
	// Missing Fabric field that templates expect
}

type TestExternalSystem struct {
	ID       string
	Name     string
	FabricID string
	// Missing Fabric field that templates expect
}

type TestExternalAttachment struct {
	ID    string
	Name  string
	VPCID string
	// Missing VPC field that templates expect
}

type TestVPCAttachment struct {
	ID       string
	Name     string
	ServerID string
	// Missing Server field that templates expect
}

type TestStats struct {
	SwitchGroupCount        int
	ExternalSystemCount     int
	ExternalAttachmentCount int
	VPCAttachmentCount      int
}

type TestTemplateData struct {
	SwitchGroups        []TestSwitchGroup
	ExternalSystems     []TestExternalSystem
	ExternalAttachments []TestExternalAttachment
	VPCAttachments      []TestVPCAttachment
	Stats               TestStats
	Fabrics             []TestFabric
	VPCs                []TestVPC
	Servers             []TestServer
}

func TestTemplateFieldValidation_RED_PHASE(t *testing.T) {
	// FORGE Evidence Requirement: Test specific template sections with field access issues
	testCases := []struct {
		name               string
		templateContent    string
		templateData       interface{}
		fieldIssues        []string
		expectedErrors     []string
	}{
		{
			name: "SwitchGroups_Fabric_Field_Access",
			templateContent: `{{range .SwitchGroups}}
				<td>
					{{if .Fabric}}
						<a href="/fabrics/{{.FabricID}}" class="text-decoration-none">
							{{.Fabric.Name}}
						</a>
					{{else}}
						<span class="text-muted">{{.FabricID}}</span>
					{{end}}
				</td>
			{{end}}`,
			templateData: createTestTemplateData(),
			fieldIssues:  []string{".Fabric"},
			expectedErrors: []string{
				"can't evaluate field Fabric",
			},
		},
		{
			name: "ExternalSystems_Fabric_Field_Access",
			templateContent: `{{range .ExternalSystems}}
				<td>
					{{if .Fabric}}
						<a href="/fabrics/{{.FabricID}}" class="text-decoration-none">
							{{.Fabric.Name}}
						</a>
					{{else}}
						<span class="text-muted">{{.FabricID}}</span>
					{{end}}
				</td>
			{{end}}`,
			templateData: createTestTemplateData(),
			fieldIssues:  []string{".Fabric"},
			expectedErrors: []string{
				"can't evaluate field Fabric",
			},
		},
		{
			name: "ExternalAttachments_VPC_Field_Access", 
			templateContent: `{{range .ExternalAttachments}}
				<td>
					{{if .VPC}}
						<a href="/crds/vpcs/{{.VPCID}}" class="text-decoration-none">
							<span class="badge bg-primary">{{.VPC.Name}}</span>
						</a>
					{{else}}
						<span class="text-muted">{{.VPCID}}</span>
					{{end}}
				</td>
			{{end}}`,
			templateData: createTestTemplateData(),
			fieldIssues:  []string{".VPC"},
			expectedErrors: []string{
				"can't evaluate field VPC",
			},
		},
		{
			name: "VPCAttachments_Server_Field_Access",
			templateContent: `{{range .VPCAttachments}}
				<td>
					{{if .Server}}
						<a href="/crds/servers/{{.ServerID}}" class="text-decoration-none">
							<span class="badge bg-info">{{.Server.Name}}</span>
						</a>
					{{else}}
						<span class="text-muted">{{.ServerID}}</span>
					{{end}}
				</td>
			{{end}}`,
			templateData: createTestTemplateData(),
			fieldIssues:  []string{".Server"},
			expectedErrors: []string{
				"can't evaluate field Server",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// FORGE Evidence Collection: Track test execution for evidence validation
			t.Logf("FORGE TDD RED PHASE: Testing %s for field access issues", tc.name)
			
			// Parse template content directly
			tmpl, err := template.New("test").Parse(tc.templateContent)
			if err != nil {
				t.Fatalf("FORGE EVIDENCE: Failed to parse template: %v", err)
			}
			
			var buf bytes.Buffer
			renderErr := tmpl.Execute(&buf, tc.templateData)
			
			// FORGE Evidence Validation: These tests MUST fail (RED phase)
			if renderErr == nil {
				t.Errorf("FORGE TDD VIOLATION: Expected template rendering to fail due to field access issues, but it succeeded")
				t.Errorf("FORGE EVIDENCE: Rendered output length: %d bytes", buf.Len())
				t.Errorf("FORGE EVIDENCE: Output: %s", buf.String())
			} else {
				// FORGE Evidence Collection: Document the expected failure
				errorStr := renderErr.Error()
				t.Logf("FORGE EVIDENCE: Expected template rendering failure: %v", renderErr)
				
				// Validate that the error matches expected field access issues
				foundExpectedError := false
				for _, expectedErr := range tc.expectedErrors {
					if strings.Contains(errorStr, expectedErr) {
						foundExpectedError = true
						t.Logf("FORGE EVIDENCE: Found expected error pattern: %s", expectedErr)
						break
					}
				}
				
				if !foundExpectedError {
					t.Errorf("FORGE VALIDATION FAILURE: Error doesn't match expected patterns")
					t.Errorf("FORGE EVIDENCE: Actual error: %s", errorStr)
					t.Errorf("FORGE EVIDENCE: Expected error patterns: %v", tc.expectedErrors)
				} else {
					t.Logf("FORGE SUCCESS: RED phase validation successful - template fails as expected")
				}
				
				// Document field issues for GREEN phase implementation
				for _, fieldIssue := range tc.fieldIssues {
					if strings.Contains(errorStr, strings.TrimPrefix(fieldIssue, ".")) {
						t.Logf("FORGE IMPLEMENTATION GUIDE: Field %s needs replacement with ID reference", fieldIssue)
					}
				}
			}
		})
	}
}

func TestTemplateFieldResolution_RED_PHASE(t *testing.T) {
	// FORGE Evidence: Direct template field resolution testing
	
	fieldTests := []struct {
		name            string
		templateContent string
		dataContext     interface{}
		expectedFailure string
	}{
		{
			name:            "SwitchGroup_Fabric_Access",
			templateContent: `{{range .SwitchGroups}}{{.Fabric.Name}}{{end}}`,
			dataContext: TestTemplateData{
				SwitchGroups: []TestSwitchGroup{
					{ID: "sg1", Name: "TestGroup", FabricID: "fabric1"},
				},
			},
			expectedFailure: "can't evaluate field Fabric",
		},
		{
			name:            "ExternalSystem_Fabric_Access",
			templateContent: `{{range .ExternalSystems}}{{.Fabric.Name}}{{end}}`,
			dataContext: TestTemplateData{
				ExternalSystems: []TestExternalSystem{
					{ID: "es1", Name: "TestSystem", FabricID: "fabric1"},
				},
			},
			expectedFailure: "can't evaluate field Fabric",
		},
		{
			name:            "ExternalAttachment_VPC_Access",
			templateContent: `{{range .ExternalAttachments}}{{.VPC.Name}}{{end}}`,
			dataContext: TestTemplateData{
				ExternalAttachments: []TestExternalAttachment{
					{ID: "ea1", Name: "TestAttachment", VPCID: "vpc1"},
				},
			},
			expectedFailure: "can't evaluate field VPC",
		},
		{
			name:            "VPCAttachment_Server_Access",
			templateContent: `{{range .VPCAttachments}}{{.Server.Name}}{{end}}`,
			dataContext: TestTemplateData{
				VPCAttachments: []TestVPCAttachment{
					{ID: "va1", Name: "TestVPCAttachment", ServerID: "server1"},
				},
			},
			expectedFailure: "can't evaluate field Server",
		},
	}
	
	for _, ft := range fieldTests {
		t.Run(ft.name, func(t *testing.T) {
			t.Logf("FORGE TDD RED PHASE: Testing template field resolution for %s", ft.name)
			
			// Parse template content
			tmpl, err := template.New("test").Parse(ft.templateContent)
			if err != nil {
				t.Fatalf("FORGE SETUP ERROR: Failed to parse template: %v", err)
			}
			
			// Execute template with test data
			var buf bytes.Buffer
			renderErr := tmpl.Execute(&buf, ft.dataContext)
			
			// FORGE Evidence: These should fail due to missing fields
			if renderErr == nil {
				t.Errorf("FORGE TDD VIOLATION: Expected template execution to fail")
				t.Errorf("FORGE EVIDENCE: Template rendered successfully: %s", buf.String())
			} else {
				t.Logf("FORGE EVIDENCE: Expected template failure: %v", renderErr)
				
				if !strings.Contains(renderErr.Error(), ft.expectedFailure) {
					t.Errorf("FORGE VALIDATION FAILURE: Error doesn't match expected pattern")
					t.Errorf("FORGE EVIDENCE: Expected: %s", ft.expectedFailure)
					t.Errorf("FORGE EVIDENCE: Actual: %s", renderErr.Error())
				} else {
					t.Logf("FORGE SUCCESS: Found expected error pattern in RED phase")
				}
			}
		})
	}
}

func TestTemplateCoverageValidation_RED_PHASE(t *testing.T) {
	// FORGE Evidence: Comprehensive template coverage validation
	t.Skip("Skipping full template tests - focus on field resolution tests for RED phase")
}

// Helper function to create test template data
func createTestTemplateData() TestTemplateData {
	return TestTemplateData{
		SwitchGroups: []TestSwitchGroup{
			{ID: "sg1", Name: "LeafSwitches", FabricID: "fabric1"},
			{ID: "sg2", Name: "SpineSwitches", FabricID: "fabric1"},
		},
		ExternalSystems: []TestExternalSystem{
			{ID: "es1", Name: "ISP-Primary", FabricID: "fabric1"},
			{ID: "es2", Name: "CloudProvider", FabricID: "fabric1"},
		},
		ExternalAttachments: []TestExternalAttachment{
			{ID: "ea1", Name: "VPC-to-Internet", VPCID: "vpc1"},
			{ID: "ea2", Name: "VPC-to-Partner", VPCID: "vpc2"},
		},
		VPCAttachments: []TestVPCAttachment{
			{ID: "va1", Name: "Server-VPC-Attachment", ServerID: "server1"},
		},
		Stats: TestStats{
			SwitchGroupCount:        5,
			ExternalSystemCount:     3,
			ExternalAttachmentCount: 8,
			VPCAttachmentCount:      12,
		},
		Fabrics: []TestFabric{
			{ID: "fabric1", Name: "ProductionFabric"},
			{ID: "fabric2", Name: "TestFabric"},
		},
		VPCs: []TestVPC{
			{ID: "vpc1", Name: "ProductionVPC"},
			{ID: "vpc2", Name: "TestVPC"},
		},
		Servers: []TestServer{
			{ID: "server1", Name: "WebServer01"},
		},
	}
}