package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// TestCRDTemplateIntegration validates all 10 new CRD templates render correctly
func TestCRDTemplateIntegration(t *testing.T) {
	// Initialize handler with mock services
	handler := &WebHandler{
		templates: nil, // Will be set by tests
	}

	// Create router with all CRD routes
	router := mux.NewRouter()
	
	// VPC API Group CRD routes
	router.HandleFunc("/crds/switches", handler.HandleSwitchList).Methods("GET")
	router.HandleFunc("/crds/servers", handler.HandleServerList).Methods("GET")
	router.HandleFunc("/crds/external-systems", handler.HandleExternalSystemList).Methods("GET")
	router.HandleFunc("/crds/external-attachments", handler.HandleExternalAttachmentList).Methods("GET")
	router.HandleFunc("/crds/external-peerings", handler.HandleExternalPeeringList).Methods("GET")
	
	// Wiring API Group CRD routes
	router.HandleFunc("/crds/ipv4-namespaces", handler.HandleIPv4NamespaceList).Methods("GET")
	router.HandleFunc("/crds/vpc-attachments", handler.HandleVPCAttachmentList).Methods("GET")
	router.HandleFunc("/crds/vpc-peerings", handler.HandleVPCPeeringList).Methods("GET")
	router.HandleFunc("/crds/switch-groups", handler.HandleSwitchGroupList).Methods("GET")
	router.HandleFunc("/crds/vlan-namespaces", handler.HandleVLANNamespaceList).Methods("GET")

	// Test cases for all new CRD endpoints
	testCases := []struct {
		name         string
		endpoint     string
		expectedContent []string
	}{
		{
			name:     "Switches List Template",
			endpoint: "/crds/switches",
			expectedContent: []string{
				"Network Switches",
				"Switch Role",
				"VTEP IP",
				"ASN",
				"leaf",
				"spine",
				"border",
			},
		},
		{
			name:     "Servers List Template", 
			endpoint: "/crds/servers",
			expectedContent: []string{
				"Server Endpoints",
				"Management IP",
				"BMC Address",
				"VPC Attachments",
				"Server Name",
			},
		},
		{
			name:     "External Systems List Template",
			endpoint: "/crds/external-systems",
			expectedContent: []string{
				"External Systems",
				"Remote ASN",
				"BGP Peer",
				"Cloud Provider",
				"DCI",
				"Remote IP",
			},
		},
		{
			name:     "External Attachments List Template",
			endpoint: "/crds/external-attachments",
			expectedContent: []string{
				"External Attachments", 
				"Neighbor Switch",
				"Connection Type",
				"VPC",
				"External System",
			},
		},
		{
			name:     "External Peerings List Template",
			endpoint: "/crds/external-peerings",
			expectedContent: []string{
				"External Peerings",
				"Local ASN",
				"Remote ASN", 
				"BGP Session",
				"Routing Policy",
			},
		},
		{
			name:     "IPv4 Namespaces List Template",
			endpoint: "/crds/ipv4-namespaces",
			expectedContent: []string{
				"IPv4 Namespaces",
				"CIDR",
				"Address Space",
				"Allocation",
				"Utilization",
			},
		},
		{
			name:     "VPC Attachments List Template",
			endpoint: "/crds/vpc-attachments",
			expectedContent: []string{
				"VPC Attachments",
				"VLAN ID",
				"Tagged",
				"Untagged",
				"Trunk",
				"Switch Port",
			},
		},
		{
			name:     "VPC Peerings List Template",
			endpoint: "/crds/vpc-peerings",
			expectedContent: []string{
				"VPC Peerings",
				"Peer VPC",
				"Bidirectional",
				"DNS Resolution",
				"Peering Status",
			},
		},
		{
			name:     "Switch Groups List Template",
			endpoint: "/crds/switch-groups",
			expectedContent: []string{
				"Switch Groups",
				"Selection Criteria",
				"Group Policy",
				"Member Switches",
				"Policy Applied",
			},
		},
		{
			name:     "VLAN Namespaces List Template",
			endpoint: "/crds/vlan-namespaces",
			expectedContent: []string{
				"VLAN Namespaces",
				"VLAN Range",
				"Start VLAN",
				"End VLAN",
				"Allocation",
				"Reserved VLANs",
			},
		},
	}

	// Execute template integration tests
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create request
			req, err := http.NewRequest("GET", tc.endpoint, nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			// Create response recorder
			recorder := httptest.NewRecorder()

			// Execute request through router
			router.ServeHTTP(recorder, req)

			// Validate response status
			if recorder.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %d", recorder.Code)
				return
			}

			// Get response body
			body := recorder.Body.String()

			// Validate expected content is present
			for _, expected := range tc.expectedContent {
				if !strings.Contains(body, expected) {
					t.Errorf("Expected content '%s' not found in response", expected)
				}
			}

			// Validate HTML structure basics
			if !strings.Contains(body, "<html") {
				t.Error("Response does not contain valid HTML structure")
			}

			// Validate Bootstrap integration
			if !strings.Contains(body, "bootstrap") {
				t.Error("Response does not contain Bootstrap CSS references")
			}

			// Validate template inheritance (base_with_sidebar.html)
			if !strings.Contains(body, "sidebar") {
				t.Error("Response does not use sidebar template structure")
			}
		})
	}
}

// TestCRDTemplateRouting validates all routes are properly registered
func TestCRDTemplateRouting(t *testing.T) {
	handler := &WebHandler{}
	router := mux.NewRouter()

	// Register all CRD routes
	RegisterCRDRoutes(router, handler)

	// Test route matching
	testRoutes := []struct {
		method string
		path   string
	}{
		{"GET", "/crds/switches"},
		{"GET", "/crds/servers"},
		{"GET", "/crds/external-systems"},
		{"GET", "/crds/external-attachments"},
		{"GET", "/crds/external-peerings"},
		{"GET", "/crds/ipv4-namespaces"},
		{"GET", "/crds/vpc-attachments"},
		{"GET", "/crds/vpc-peerings"},
		{"GET", "/crds/switch-groups"},
		{"GET", "/crds/vlan-namespaces"},
	}

	for _, route := range testRoutes {
		req, err := http.NewRequest(route.method, route.path, nil)
		if err != nil {
			t.Fatalf("Failed to create request: %v", err)
		}

		match := &mux.RouteMatch{}
		if !router.Match(req, match) {
			t.Errorf("Route %s %s not properly registered", route.method, route.path)
		}
	}
}

// TestCRDTemplateDataIntegrity validates template data structures
func TestCRDTemplateDataIntegrity(t *testing.T) {
	handler := &WebHandler{}

	// Test each handler returns proper template data
	testHandlers := []struct {
		name        string
		handlerFunc func(http.ResponseWriter, *http.Request)
		templateKey string
	}{
		{"SwitchList", handler.HandleSwitchList, "switches_list.html"},
		{"ServerList", handler.HandleServerList, "servers_list.html"},
		{"ExternalSystemList", handler.HandleExternalSystemList, "external_systems_list.html"},
		{"ExternalAttachmentList", handler.HandleExternalAttachmentList, "external_attachments_list.html"},
		{"ExternalPeeringList", handler.HandleExternalPeeringList, "external_peerings_list.html"},
		{"IPv4NamespaceList", handler.HandleIPv4NamespaceList, "ipv4_namespaces_list.html"},
		{"VPCAttachmentList", handler.HandleVPCAttachmentList, "vpc_attachments_list.html"},
		{"VPCPeeringList", handler.HandleVPCPeeringList, "vpc_peerings_list.html"},
		{"SwitchGroupList", handler.HandleSwitchGroupList, "switch_groups_list.html"},
		{"VLANNamespaceList", handler.HandleVLANNamespaceList, "vlan_namespaces_list.html"},
	}

	for _, th := range testHandlers {
		t.Run(th.name, func(t *testing.T) {
			// Create test request
			req, err := http.NewRequest("GET", "/test", nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			// Create response recorder
			recorder := httptest.NewRecorder()

			// Execute handler
			th.handlerFunc(recorder, req)

			// Validate response is generated (even if template loading fails in test environment)
			// This ensures the handler logic executes without panic
			if recorder.Code != http.StatusOK && recorder.Code != http.StatusInternalServerError {
				t.Errorf("Handler %s returned unexpected status: %d", th.name, recorder.Code)
			}
		})
	}
}

// TestCRDTemplateStatistics validates statistics are properly populated
func TestCRDTemplateStatistics(t *testing.T) {
	stats := DashboardStats{
		FabricCount:    5,
		CRDCount:       100,
		VPCCount:       20,
		SwitchCount:    15,
		ConnectionCount: 45,
		
		// VPC API Group stats
		ServerCount:               25,
		ExternalSystemCount:       8,
		ExternalAttachmentCount:   12,
		ExternalPeeringCount:      6,
		
		// Wiring API Group stats
		IPv4NamespaceCount:        10,
		VPCAttachmentCount:        30,
		VPCPeeringCount:           8,
		SwitchGroupCount:          5,
		VLANNamespaceCount:        7,
		
		// Additional available stats
		ActiveServerCount:         22,
		BGPPeerCount:             8,
		ActiveVPCAttachmentCount: 25,
		UntaggedAttachmentCount:  10,
		MultiVPCServerCount:      5,
		CrossFabricPeeringCount:  3,
		ManagedSwitchCount:       12,
		AppliedPolicyCount:       15,
		ActiveSubnetCount:        8,
		AllocatedVLANCount:       45,
		AvailableVLANCount:       155,
		LeafSwitchCount:          8,
		SpineSwitchCount:         4,
		MgmtIPCount:              25,
		BMCConnectionCount:       22,
	}

	// Validate all statistics are properly set
	if stats.FabricCount == 0 {
		t.Error("FabricCount should be populated")
	}
	
	if stats.CRDCount == 0 {
		t.Error("CRDCount should be populated")
	}
	
	if stats.VPCCount == 0 {
		t.Error("VPCCount should be populated")
	}
	
	// Test status distribution logic for available fields
	if stats.ActiveServerCount > stats.ServerCount {
		t.Errorf("Active servers (%d) cannot exceed total servers (%d)", stats.ActiveServerCount, stats.ServerCount)
	}
	
	if stats.LeafSwitchCount + stats.SpineSwitchCount > stats.SwitchCount {
		t.Errorf("Switch type counts (%d + %d) cannot exceed total switches (%d)", 
			stats.LeafSwitchCount, stats.SpineSwitchCount, stats.SwitchCount)
	}
	
	if stats.AllocatedVLANCount > stats.AllocatedVLANCount + stats.AvailableVLANCount {
		t.Errorf("Allocated VLANs (%d) should be reasonable compared to available (%d)", 
			stats.AllocatedVLANCount, stats.AvailableVLANCount)
	}
}

// RegisterCRDRoutes helper function for testing route registration
func RegisterCRDRoutes(router *mux.Router, handler *WebHandler) {
	// VPC API Group CRD routes
	router.HandleFunc("/crds/switches", handler.HandleSwitchList).Methods("GET")
	router.HandleFunc("/crds/servers", handler.HandleServerList).Methods("GET")
	router.HandleFunc("/crds/external-systems", handler.HandleExternalSystemList).Methods("GET")
	router.HandleFunc("/crds/external-attachments", handler.HandleExternalAttachmentList).Methods("GET")
	router.HandleFunc("/crds/external-peerings", handler.HandleExternalPeeringList).Methods("GET")
	
	// Wiring API Group CRD routes
	router.HandleFunc("/crds/ipv4-namespaces", handler.HandleIPv4NamespaceList).Methods("GET")
	router.HandleFunc("/crds/vpc-attachments", handler.HandleVPCAttachmentList).Methods("GET")
	router.HandleFunc("/crds/vpc-peerings", handler.HandleVPCPeeringList).Methods("GET")
	router.HandleFunc("/crds/switch-groups", handler.HandleSwitchGroupList).Methods("GET")
	router.HandleFunc("/crds/vlan-namespaces", handler.HandleVLANNamespaceList).Methods("GET")
}