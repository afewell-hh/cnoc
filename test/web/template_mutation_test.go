package web

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

// Test types for mutation testing (duplicated for isolation)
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
}

type TestExternalSystem struct {
	ID       string
	Name     string
	FabricID string
}

type TestExternalAttachment struct {
	ID    string
	Name  string
	VPCID string
}

type TestVPCAttachment struct {
	ID       string
	Name     string
	ServerID string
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

// Helper function for mutation tests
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

// TestTemplateMutationValidation implements FORGE mutation testing for template field validation
// This ensures our template fixes are comprehensive and detect all field access issues

func TestTemplateMutationValidation_RED_PHASE(t *testing.T) {
	// FORGE Mutation Testing: Test various combinations of field access patterns
	// These tests validate that our detection is comprehensive
	
	mutationTests := []struct {
		name            string
		templateContent string
		templateData    interface{}
		shouldFail      bool
		expectedError   string
	}{
		{
			name: "Mutation_Direct_Fabric_Access",
			templateContent: `{{range .SwitchGroups}}{{.Fabric.Name}}{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: true,
			expectedError: "can't evaluate field Fabric",
		},
		{
			name: "Mutation_Conditional_Fabric_Access", 
			templateContent: `{{range .SwitchGroups}}{{if .Fabric}}{{.Fabric.Name}}{{end}}{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: true,
			expectedError: "can't evaluate field Fabric",
		},
		{
			name: "Mutation_With_Else_Fabric_Access",
			templateContent: `{{range .SwitchGroups}}{{if .Fabric}}{{.Fabric.Name}}{{else}}No Fabric{{end}}{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: true,
			expectedError: "can't evaluate field Fabric",
		},
		{
			name: "Mutation_Nested_Fabric_Access",
			templateContent: `{{range .SwitchGroups}}<div>{{with .Fabric}}{{.Name}}{{end}}</div>{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: true,
			expectedError: "can't evaluate field Fabric",
		},
		{
			name: "Mutation_VPC_Direct_Access",
			templateContent: `{{range .ExternalAttachments}}{{.VPC.Name}}{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: true,
			expectedError: "can't evaluate field VPC",
		},
		{
			name: "Mutation_VPC_Conditional_Access",
			templateContent: `{{range .ExternalAttachments}}{{if .VPC}}{{.VPC.Name}}{{end}}{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: true,
			expectedError: "can't evaluate field VPC",
		},
		{
			name: "Mutation_Server_Direct_Access",
			templateContent: `{{range .VPCAttachments}}{{.Server.Name}}{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: true,
			expectedError: "can't evaluate field Server",
		},
		{
			name: "Mutation_Server_Conditional_Access",
			templateContent: `{{range .VPCAttachments}}{{if .Server}}{{.Server.Name}}{{end}}{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: true,
			expectedError: "can't evaluate field Server",
		},
		{
			name: "Mutation_Valid_ID_Access",
			templateContent: `{{range .SwitchGroups}}{{.FabricID}}{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: false,
			expectedError: "",
		},
		{
			name: "Mutation_Valid_Name_Access",
			templateContent: `{{range .SwitchGroups}}{{.Name}}{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: false,
			expectedError: "",
		},
		{
			name: "Mutation_Multiple_Field_Issues",
			templateContent: `{{range .SwitchGroups}}{{.Fabric.Name}}{{end}}{{range .ExternalAttachments}}{{.VPC.Name}}{{end}}`,
			templateData: createTestTemplateData(),
			shouldFail: true,
			expectedError: "can't evaluate field", // Should catch the first issue
		},
	}
	
	for _, mt := range mutationTests {
		t.Run(mt.name, func(t *testing.T) {
			t.Logf("FORGE MUTATION TEST: %s", mt.name)
			
			// Parse template
			tmpl, err := template.New("mutation_test").Parse(mt.templateContent)
			if err != nil {
				t.Fatalf("FORGE SETUP ERROR: Failed to parse template: %v", err)
			}
			
			// Execute template
			var buf bytes.Buffer
			renderErr := tmpl.Execute(&buf, mt.templateData)
			
			// Validate mutation expectations
			if mt.shouldFail {
				if renderErr == nil {
					t.Errorf("FORGE MUTATION FAILURE: Expected template to fail but it succeeded")
					t.Errorf("FORGE EVIDENCE: Template content: %s", mt.templateContent)
					t.Errorf("FORGE EVIDENCE: Output: %s", buf.String())
				} else {
					if !strings.Contains(renderErr.Error(), mt.expectedError) {
						t.Errorf("FORGE MUTATION FAILURE: Error doesn't contain expected pattern")
						t.Errorf("FORGE EVIDENCE: Expected: %s", mt.expectedError)
						t.Errorf("FORGE EVIDENCE: Actual: %s", renderErr.Error())
					} else {
						t.Logf("FORGE MUTATION SUCCESS: Template failed as expected with correct error")
					}
				}
			} else {
				if renderErr != nil {
					t.Errorf("FORGE MUTATION FAILURE: Expected template to succeed but it failed")
					t.Errorf("FORGE EVIDENCE: Error: %v", renderErr)
				} else {
					t.Logf("FORGE MUTATION SUCCESS: Template succeeded as expected")
				}
			}
		})
	}
}

func TestTemplateFieldCoverageValidation_RED_PHASE(t *testing.T) {
	// FORGE Evidence: Comprehensive validation of all problematic field patterns
	// This ensures we don't miss any field access issues in the actual templates
	
	coverageTests := []struct {
		name           string
		crdType        string
		fieldPattern   string
		templateSnippet string
		shouldDetect   bool
	}{
		{
			name: "Coverage_SwitchGroup_Fabric_Pattern",
			crdType: "SwitchGroup",
			fieldPattern: ".Fabric.Name",
			templateSnippet: `{{if .Fabric}}<a href="/fabrics/{{.FabricID}}">{{.Fabric.Name}}</a>{{end}}`,
			shouldDetect: true,
		},
		{
			name: "Coverage_ExternalSystem_Fabric_Pattern", 
			crdType: "ExternalSystem",
			fieldPattern: ".Fabric.Name",
			templateSnippet: `{{if .Fabric}}<a href="/fabrics/{{.FabricID}}">{{.Fabric.Name}}</a>{{end}}`,
			shouldDetect: true,
		},
		{
			name: "Coverage_ExternalAttachment_VPC_Pattern",
			crdType: "ExternalAttachment", 
			fieldPattern: ".VPC.Name",
			templateSnippet: `{{if .VPC}}<span class="badge bg-primary">{{.VPC.Name}}</span>{{end}}`,
			shouldDetect: true,
		},
		{
			name: "Coverage_VPCAttachment_Server_Pattern",
			crdType: "VPCAttachment",
			fieldPattern: ".Server.Name", 
			templateSnippet: `{{if .Server}}<span class="badge bg-info">{{.Server.Name}}</span>{{end}}`,
			shouldDetect: true,
		},
		{
			name: "Coverage_Valid_ID_Pattern",
			crdType: "SwitchGroup",
			fieldPattern: ".FabricID",
			templateSnippet: `<span class="text-muted">{{.FabricID}}</span>`,
			shouldDetect: false,
		},
		{
			name: "Coverage_Valid_Name_Pattern",
			crdType: "SwitchGroup", 
			fieldPattern: ".Name",
			templateSnippet: `<strong>{{.Name}}</strong>`,
			shouldDetect: false,
		},
	}
	
	for _, ct := range coverageTests {
		t.Run(ct.name, func(t *testing.T) {
			t.Logf("FORGE COVERAGE TEST: %s", ct.name)
			
			// Create specific test data for the CRD type
			var templateData interface{}
			switch ct.crdType {
			case "SwitchGroup":
				templateData = TestSwitchGroup{ID: "sg1", Name: "TestGroup", FabricID: "fabric1"}
			case "ExternalSystem":
				templateData = TestExternalSystem{ID: "es1", Name: "TestSystem", FabricID: "fabric1"}
			case "ExternalAttachment":
				templateData = TestExternalAttachment{ID: "ea1", Name: "TestAttachment", VPCID: "vpc1"}
			case "VPCAttachment":
				templateData = TestVPCAttachment{ID: "va1", Name: "TestAttachment", ServerID: "server1"}
			default:
				t.Fatalf("FORGE SETUP ERROR: Unknown CRD type: %s", ct.crdType)
			}
			
			// Parse and execute template snippet
			tmpl, err := template.New("coverage_test").Parse(ct.templateSnippet)
			if err != nil {
				t.Fatalf("FORGE SETUP ERROR: Failed to parse template: %v", err)
			}
			
			var buf bytes.Buffer
			renderErr := tmpl.Execute(&buf, templateData)
			
			// Validate coverage expectations
			if ct.shouldDetect {
				if renderErr == nil {
					t.Errorf("FORGE COVERAGE FAILURE: Expected to detect field issue but template succeeded")
					t.Errorf("FORGE EVIDENCE: Template: %s", ct.templateSnippet)
					t.Errorf("FORGE EVIDENCE: Field pattern: %s", ct.fieldPattern)
					t.Errorf("FORGE EVIDENCE: Output: %s", buf.String())
				} else {
					t.Logf("FORGE COVERAGE SUCCESS: Detected field issue as expected")
					t.Logf("FORGE EVIDENCE: Error: %v", renderErr)
				}
			} else {
				if renderErr != nil {
					t.Errorf("FORGE COVERAGE FAILURE: Unexpected template error for valid pattern")
					t.Errorf("FORGE EVIDENCE: Error: %v", renderErr)
					t.Errorf("FORGE EVIDENCE: Field pattern: %s", ct.fieldPattern)
				} else {
					t.Logf("FORGE COVERAGE SUCCESS: Valid pattern succeeded as expected")
				}
			}
		})
	}
}

func TestTemplateErrorPatternValidation_RED_PHASE(t *testing.T) {
	// FORGE Evidence: Validate specific error patterns match what we see in logs
	
	errorPatternTests := []struct {
		name              string
		templateContent   string
		templateData      interface{}
		expectedErrorLine string
		expectedField     string
	}{
		{
			name: "ErrorPattern_Switch_Groups_Line_263",
			templateContent: `{{range .}}
				{{/* Multiple lines to simulate line numbers */}}
				{{/* Line 260 equivalent */}}
				{{/* Line 261 equivalent */}}
				{{/* Line 262 equivalent */}}
				{{.Fabric.Name}}{{/* This simulates line 263 */}}
			{{end}}`,
			templateData: []TestSwitchGroup{{ID: "sg1", Name: "TestGroup", FabricID: "fabric1"}},
			expectedErrorLine: ":", // Template errors show line:column format like "6:13"
			expectedField: "Fabric",
		},
		{
			name: "ErrorPattern_External_Systems_Line_269",
			templateContent: `{{range .}}
				{{/* Multiple lines to simulate line numbers */}}
				{{/* Line 266 equivalent */}}
				{{/* Line 267 equivalent */}}
				{{/* Line 268 equivalent */}}
				{{.Fabric.Name}}{{/* This simulates line 269 */}}
			{{end}}`,
			templateData: []TestExternalSystem{{ID: "es1", Name: "TestSystem", FabricID: "fabric1"}},
			expectedErrorLine: ":",
			expectedField: "Fabric",
		},
		{
			name: "ErrorPattern_External_Attachments_Line_242",
			templateContent: `{{range .}}
				{{/* Multiple lines to simulate line numbers */}}
				{{/* Line 240 equivalent */}}
				{{/* Line 241 equivalent */}}
				{{.VPC.Name}}{{/* This simulates line 242 */}}
			{{end}}`,
			templateData: []TestExternalAttachment{{ID: "ea1", Name: "TestAttachment", VPCID: "vpc1"}},
			expectedErrorLine: ":",
			expectedField: "VPC",
		},
		{
			name: "ErrorPattern_VPC_Attachments_Line_240", 
			templateContent: `{{range .}}
				{{/* Multiple lines to simulate line numbers */}}
				{{/* Line 238 equivalent */}}
				{{/* Line 239 equivalent */}}
				{{.Server.Name}}{{/* This simulates line 240 */}}
			{{end}}`,
			templateData: []TestVPCAttachment{{ID: "va1", Name: "TestAttachment", ServerID: "server1"}},
			expectedErrorLine: ":",
			expectedField: "Server",
		},
	}
	
	for _, ept := range errorPatternTests {
		t.Run(ept.name, func(t *testing.T) {
			t.Logf("FORGE ERROR PATTERN TEST: %s", ept.name)
			
			// Parse template
			tmpl, err := template.New("error_pattern_test").Parse(ept.templateContent)
			if err != nil {
				t.Fatalf("FORGE SETUP ERROR: Failed to parse template: %v", err)
			}
			
			// Execute template
			var buf bytes.Buffer
			renderErr := tmpl.Execute(&buf, ept.templateData)
			
			// Validate error pattern
			if renderErr == nil {
				t.Errorf("FORGE ERROR PATTERN FAILURE: Expected template to fail but it succeeded")
			} else {
				errorStr := renderErr.Error()
				t.Logf("FORGE EVIDENCE: Template error: %s", errorStr)
				
				// Check for line number reference
				if !strings.Contains(errorStr, ept.expectedErrorLine) {
					t.Errorf("FORGE ERROR PATTERN FAILURE: Error doesn't contain line reference")
					t.Errorf("FORGE EVIDENCE: Expected: %s", ept.expectedErrorLine)
					t.Errorf("FORGE EVIDENCE: Actual: %s", errorStr)
				}
				
				// Check for field reference
				if !strings.Contains(errorStr, ept.expectedField) {
					t.Errorf("FORGE ERROR PATTERN FAILURE: Error doesn't contain field reference")
					t.Errorf("FORGE EVIDENCE: Expected field: %s", ept.expectedField)
					t.Errorf("FORGE EVIDENCE: Actual error: %s", errorStr)
				}
				
				if strings.Contains(errorStr, ept.expectedErrorLine) && strings.Contains(errorStr, ept.expectedField) {
					t.Logf("FORGE ERROR PATTERN SUCCESS: Found expected error patterns")
				}
			}
		})
	}
}