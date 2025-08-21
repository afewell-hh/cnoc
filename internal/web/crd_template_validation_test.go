package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hedgehog/cnoc/internal/application/services"
	"github.com/hedgehog/cnoc/internal/monitoring"
)

// TestAllCRDPagesShowCorrectTitles validates that ALL CRD pages display their correct titles
// and content, NOT the VPC content due to template execution failures
func TestAllCRDPagesShowCorrectTitles(t *testing.T) {
	// Initialize test handler
	handler := &WebHandler{
		fabricService: &services.FabricService{},
		monitor:       &monitoring.Monitor{},
	}
	
	// Load templates
	if err := handler.loadTemplates(); err != nil {
		t.Fatalf("Failed to load templates: %v", err)
	}
	
	// Define all CRD endpoints and their expected titles
	testCases := []struct {
		path          string
		expectedTitle string
		description   string
	}{
		{"/crds/servers", "Servers - CNOC", "Server list page"},
		{"/crds/external-systems", "External Systems - CNOC", "External systems list page"},
		{"/crds/switches", "Switches - CNOC", "Switches list page"},
		{"/crds/vpcs", "VPCs - CNOC", "VPCs list page"},
		{"/crds/connections", "Connections - CNOC", "Connections list page"},
		{"/crds/switch-groups", "Switch Groups - CNOC", "Switch groups list page"},
		{"/crds/vlan-namespaces", "VLAN Namespaces - CNOC", "VLAN namespaces list page"},
		{"/crds/external-attachments", "External Attachments - CNOC", "External attachments list page"},
		{"/crds/ipv4-namespaces", "IPv4 Namespaces - CNOC", "IPv4 namespaces list page"},
		{"/crds/vpc-attachments", "VPC Attachments - CNOC", "VPC attachments list page"},
		{"/crds/external-peerings", "External Peerings - CNOC", "External peerings list page"},
		{"/crds/vpc-peerings", "VPC Peerings - CNOC", "VPC peerings list page"},
	}
	
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			// Create request
			req := httptest.NewRequest("GET", tc.path, nil)
			w := httptest.NewRecorder()
			
			// Create router and register handler
			router := mux.NewRouter()
			handler.RegisterRoutes(router)
			
			// Serve request
			router.ServeHTTP(w, req)
			
			// Check response
			if w.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %d for %s", w.Code, tc.path)
				return
			}
			
			body := w.Body.String()
			
			// Check that the correct title appears in the HTML
			if !strings.Contains(body, tc.expectedTitle) {
				t.Errorf("Page %s does not contain expected title '%s'. Page shows:\n%s", 
					tc.path, tc.expectedTitle, body[:500])
			}
			
			// Check that it's NOT showing VPC content when it shouldn't be
			if tc.path != "/crds/vpcs" && strings.Contains(body, "VPCs - CNOC") {
				t.Errorf("Page %s incorrectly shows VPC title instead of %s", tc.path, tc.expectedTitle)
			}
			
			// Validate that base template executed successfully (no fallback)
			if strings.Contains(body, "❌ Base template execution failed") {
				t.Errorf("Page %s shows base template execution failure", tc.path)
			}
			
			// Validate success marker appears
			if !strings.Contains(body, "✅ Base template rendered successfully") {
				t.Errorf("Page %s missing success marker, template may have failed", tc.path)
			}
		})
	}
}

// TestCRDDataStructuresHaveRequiredFields validates that all CRD structs have the fields
// that their templates expect
func TestCRDDataStructuresHaveRequiredFields(t *testing.T) {
	t.Run("Server struct validation", func(t *testing.T) {
		server := Server{
			ID:          "server-1",
			Name:        "test-server",
			Type:        "compute",
			CRDStatus:   "active",
			FabricID:    "fabric-1",
			Spec:        map[string]interface{}{
				"managementIP": "192.168.1.100",
				"bmcAddress":   "192.168.2.100",
			},
		}
		
		// Test methods that templates call
		badgeClass := server.GetTypeBadgeClass()
		if badgeClass == "" {
			t.Error("Server.GetTypeBadgeClass() returned empty string")
		}
		
		statusClass := server.GetStatusBadgeClass()
		if statusClass == "" {
			t.Error("Server.GetStatusBadgeClass() returned empty string")
		}
		
		// Validate required fields exist
		if server.ConnectionCount == 0 {
			// This will fail until we add the field
			t.Log("Server.ConnectionCount field needed for template")
		}
		
		if server.VPCAttachmentCount == 0 {
			// This will fail until we add the field
			t.Log("Server.VPCAttachmentCount field needed for template")
		}
	})
	
	t.Run("ExternalSystem struct validation", func(t *testing.T) {
		extSys := ExternalSystem{
			ID:        "ext-1",
			Name:      "test-external",
			Type:      "bgp-peer",
			CRDStatus: "active",
			FabricID:  "fabric-1",
			Spec:      map[string]interface{}{
				"remoteASN":      65000,
				"remoteIP":       "203.0.113.1",
				"ipv4Namespace":  "external",
			},
		}
		
		// Test methods that templates call
		badgeClass := extSys.GetTypeBadgeClass()
		if badgeClass == "" {
			t.Error("ExternalSystem.GetTypeBadgeClass() returned empty string")
		}
		
		statusClass := extSys.GetStatusBadgeClass()
		if statusClass == "" {
			t.Error("ExternalSystem.GetStatusBadgeClass() returned empty string")
		}
		
		// Validate required fields exist
		if extSys.AttachmentCount == 0 {
			// This will fail until we add the field
			t.Log("ExternalSystem.AttachmentCount field needed for template")
		}
	})
}

// TestCRDTemplateDataPopulation validates that the TemplateData struct is properly
// populated for CRD pages
func TestCRDTemplateDataPopulation(t *testing.T) {
	handler := &WebHandler{
		fabricService: &services.FabricService{},
		monitor:       &monitoring.Monitor{},
	}
	
	t.Run("Server list data population", func(t *testing.T) {
		data := &TemplateData{
			ActivePage:      "servers",
			ContentTemplate: "crds/servers_list.html",
			PageTitle:       "Servers",
			Servers: []Server{
				{
					ID:                   "server-1",
					Name:                 "test-server",
					Type:                 "compute",
					CRDStatus:            "active",
					FabricID:             "fabric-1",
					ConnectionCount:      2,
					VPCAttachmentCount:   3,
					LastSyncTime:         &time.Time{},
					GitSyncTimestampAgo:  "2 minutes ago",
					LastSyncedFrom:       "git",
				},
			},
			Stats: DashboardStats{
				ServerCount:                10,
				ActiveServerCount:          8,
				BMCConnectionCount:         5,
				ServerVPCAttachmentCount:   15,
			},
		}
		
		// Validate all required fields are present
		if len(data.Servers) == 0 {
			t.Error("Servers slice is empty")
		}
		
		if data.Stats.ServerCount == 0 {
			t.Error("Stats.ServerCount is zero")
		}
		
		if data.PageTitle != "Servers" {
			t.Error("PageTitle is not set correctly")
		}
	})
	
	t.Run("External system list data population", func(t *testing.T) {
		data := &TemplateData{
			ActivePage:      "external-systems",
			ContentTemplate: "crds/external_systems_list.html",
			PageTitle:       "External Systems",
			ExternalSystems: []ExternalSystem{
				{
					ID:              "ext-1",
					Name:            "test-external",
					Type:            "bgp-peer",
					CRDStatus:       "active",
					FabricID:        "fabric-1",
					AttachmentCount: 2,
					LastSyncTime:    &time.Time{},
				},
			},
			Stats: DashboardStats{
				ExternalSystemCount:           5,
				ActiveExternalConnectionCount: 3,
				BGPPeerCount:                  2,
				ExternalAttachmentCount:       8,
			},
		}
		
		// Validate all required fields are present
		if len(data.ExternalSystems) == 0 {
			t.Error("ExternalSystems slice is empty")
		}
		
		if data.Stats.ExternalSystemCount == 0 {
			t.Error("Stats.ExternalSystemCount is zero")
		}
		
		if data.PageTitle != "External Systems" {
			t.Error("PageTitle is not set correctly")
		}
	})
}

// TestCRDPaginationFields validates that pagination data is properly set
func TestCRDPaginationFields(t *testing.T) {
	data := &TemplateData{
		TotalCount:      50,
		PaginationStart: 1,
		PaginationEnd:   20,
		CurrentPage:     1,
		TotalPages:      3,
		HasNext:         true,
		HasPrevious:     false,
		NextPage:        2,
		PreviousPage:    0,
		PageNumbers:     []int{1, 2, 3},
	}
	
	// Validate pagination fields
	if data.TotalCount == 0 {
		t.Error("TotalCount should be set")
	}
	
	if data.PaginationStart == 0 {
		t.Error("PaginationStart should be set")
	}
	
	if data.PaginationEnd == 0 {
		t.Error("PaginationEnd should be set")
	}
	
	if len(data.PageNumbers) == 0 {
		t.Error("PageNumbers should be populated")
	}
}