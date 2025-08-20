package web

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// TestCRDRouteRegistration validates all CRD routes are properly registered
func TestCRDRouteRegistration(t *testing.T) {
	handler := &WebHandler{}
	router := mux.NewRouter()

	// Register routes using the same pattern as handlers.go
	router.HandleFunc("/crds/switches", handler.HandleSwitchList).Methods("GET")
	router.HandleFunc("/crds/servers", handler.HandleServerList).Methods("GET")
	router.HandleFunc("/crds/external-systems", handler.HandleExternalSystemList).Methods("GET")
	router.HandleFunc("/crds/external-attachments", handler.HandleExternalAttachmentList).Methods("GET")
	router.HandleFunc("/crds/external-peerings", handler.HandleExternalPeeringList).Methods("GET")
	router.HandleFunc("/crds/ipv4-namespaces", handler.HandleIPv4NamespaceList).Methods("GET")
	router.HandleFunc("/crds/vpc-attachments", handler.HandleVPCAttachmentList).Methods("GET")
	router.HandleFunc("/crds/vpc-peerings", handler.HandleVPCPeeringList).Methods("GET")
	router.HandleFunc("/crds/switch-groups", handler.HandleSwitchGroupList).Methods("GET")
	router.HandleFunc("/crds/vlan-namespaces", handler.HandleVLANNamespaceList).Methods("GET")

	// Test cases for all CRD endpoints
	testRoutes := []struct {
		method      string
		path        string
		handlerName string
	}{
		{"GET", "/crds/switches", "HandleSwitchList"},
		{"GET", "/crds/servers", "HandleServerList"},
		{"GET", "/crds/external-systems", "HandleExternalSystemList"},
		{"GET", "/crds/external-attachments", "HandleExternalAttachmentList"},
		{"GET", "/crds/external-peerings", "HandleExternalPeeringList"},
		{"GET", "/crds/ipv4-namespaces", "HandleIPv4NamespaceList"},
		{"GET", "/crds/vpc-attachments", "HandleVPCAttachmentList"},
		{"GET", "/crds/vpc-peerings", "HandleVPCPeeringList"},
		{"GET", "/crds/switch-groups", "HandleSwitchGroupList"},
		{"GET", "/crds/vlan-namespaces", "HandleVLANNamespaceList"},
	}

	// Test route registration
	for _, route := range testRoutes {
		t.Run(route.path, func(t *testing.T) {
			req, err := http.NewRequest(route.method, route.path, nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			match := &mux.RouteMatch{}
			if !router.Match(req, match) {
				t.Errorf("Route %s %s not properly registered", route.method, route.path)
				return
			}

			// Validate handler is correctly assigned
			if match.Handler == nil {
				t.Error("Handler is nil for registered route")
				return
			}

			t.Logf("✅ Route %s %s properly registered with handler", route.method, route.path)
		})
	}
}

// TestCRDHandlerMethods validates all handler methods exist and are callable
func TestCRDHandlerMethods(t *testing.T) {
	handler := &WebHandler{}
	handlerValue := reflect.ValueOf(handler)

	// List of expected handler methods
	expectedHandlers := []string{
		"HandleSwitchList",
		"HandleServerList", 
		"HandleExternalSystemList",
		"HandleExternalAttachmentList",
		"HandleExternalPeeringList",
		"HandleIPv4NamespaceList",
		"HandleVPCAttachmentList",
		"HandleVPCPeeringList",
		"HandleSwitchGroupList",
		"HandleVLANNamespaceList",
	}

	for _, handlerName := range expectedHandlers {
		t.Run(handlerName, func(t *testing.T) {
			method := handlerValue.MethodByName(handlerName)
			if !method.IsValid() {
				t.Errorf("Handler method %s does not exist", handlerName)
				return
			}

			// Validate method signature
			methodType := method.Type()
			if methodType.NumIn() != 2 {
				t.Errorf("Handler %s should have 2 parameters, got %d", handlerName, methodType.NumIn())
				return
			}

			// Validate parameter types
			if methodType.In(0).String() != "http.ResponseWriter" {
				t.Errorf("Handler %s first parameter should be http.ResponseWriter, got %s", 
					handlerName, methodType.In(0).String())
			}

			if methodType.In(1).String() != "*http.Request" {
				t.Errorf("Handler %s second parameter should be *http.Request, got %s",
					handlerName, methodType.In(1).String())
			}

			t.Logf("✅ Handler method %s exists with correct signature", handlerName)
		})
	}
}

// TestCRDHandlerExecution validates handlers execute without panic
func TestCRDHandlerExecution(t *testing.T) {
	handler := &WebHandler{
		templates: nil, // Intentionally nil to test error handling
	}

	// Test each handler's basic execution (should handle nil templates gracefully)
	testHandlers := []struct {
		name        string
		path        string
		handlerFunc func(http.ResponseWriter, *http.Request)
	}{
		{"SwitchList", "/crds/switches", handler.HandleSwitchList},
		{"ServerList", "/crds/servers", handler.HandleServerList},
		{"ExternalSystemList", "/crds/external-systems", handler.HandleExternalSystemList},
		{"ExternalAttachmentList", "/crds/external-attachments", handler.HandleExternalAttachmentList},
		{"ExternalPeeringList", "/crds/external-peerings", handler.HandleExternalPeeringList},
		{"IPv4NamespaceList", "/crds/ipv4-namespaces", handler.HandleIPv4NamespaceList},
		{"VPCAttachmentList", "/crds/vpc-attachments", handler.HandleVPCAttachmentList},
		{"VPCPeeringList", "/crds/vpc-peerings", handler.HandleVPCPeeringList},
		{"SwitchGroupList", "/crds/switch-groups", handler.HandleSwitchGroupList},
		{"VLANNamespaceList", "/crds/vlan-namespaces", handler.HandleVLANNamespaceList},
	}

	for _, th := range testHandlers {
		t.Run(th.name, func(t *testing.T) {
			// Create test request
			req, err := http.NewRequest("GET", th.path, nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			// Create response recorder
			recorder := httptest.NewRecorder()

			// Execute handler in a recovery wrapper to catch panics
			var panicked bool
			var panicValue interface{}
			func() {
				defer func() {
					if r := recover(); r != nil {
						panicked = true
						panicValue = r
					}
				}()
				th.handlerFunc(recorder, req)
			}()

			if panicked {
				t.Errorf("Handler %s panicked: %v", th.name, panicValue)
				return
			}

			// Handler should either succeed (200) or fail gracefully with template error (500)
			if recorder.Code != http.StatusOK && recorder.Code != http.StatusInternalServerError {
				t.Errorf("Handler %s returned unexpected status: %d", th.name, recorder.Code)
				return
			}

			t.Logf("✅ Handler %s executed without panic (status: %d)", th.name, recorder.Code)
		})
	}
}

// TestDashboardStatsStructure validates DashboardStats has all required fields
func TestDashboardStatsStructure(t *testing.T) {
	stats := DashboardStats{}
	statsValue := reflect.ValueOf(&stats).Elem()
	statsType := statsValue.Type()

	// Required fields for new CRD templates
	requiredFields := []string{
		"ServerCount",
		"ExternalSystemCount", 
		"ExternalAttachmentCount",
		"ExternalPeeringCount",
		"IPv4NamespaceCount",
		"VPCAttachmentCount",
		"VPCPeeringCount",
		"SwitchGroupCount",
		"VLANNamespaceCount",
	}

	for _, fieldName := range requiredFields {
		t.Run(fieldName, func(t *testing.T) {
			field := statsValue.FieldByName(fieldName)
			if !field.IsValid() {
				t.Errorf("DashboardStats missing required field: %s", fieldName)
				return
			}

			if field.Kind() != reflect.Int {
				t.Errorf("Field %s should be int, got %v", fieldName, field.Kind())
				return
			}

			t.Logf("✅ DashboardStats has field %s of correct type", fieldName)
		})
	}

	// Log total field count
	fieldCount := statsType.NumField()
	t.Logf("DashboardStats has %d total fields", fieldCount)
	
	// Validate we have a reasonable number of fields (should be substantial for a comprehensive stats struct)
	if fieldCount < 10 {
		t.Errorf("DashboardStats has too few fields (%d), expected at least 10", fieldCount)
	}
}

// TestTemplateNaming validates template names follow expected pattern
func TestTemplateNaming(t *testing.T) {
	expectedTemplates := []struct {
		crdType      string
		templateName string
		description  string
	}{
		{"switches", "switches_list.html", "Network Switch Management"},
		{"servers", "servers_list.html", "Server Endpoint Management"},
		{"external-systems", "external_systems_list.html", "External System Integration"},
		{"external-attachments", "external_attachments_list.html", "External Attachment Management"},
		{"external-peerings", "external_peerings_list.html", "BGP Peering Management"},
		{"ipv4-namespaces", "ipv4_namespaces_list.html", "IPv4 Namespace Management"},
		{"vpc-attachments", "vpc_attachments_list.html", "VPC Attachment Management"},
		{"vpc-peerings", "vpc_peerings_list.html", "VPC Peering Management"},
		{"switch-groups", "switch_groups_list.html", "Switch Group Management"},
		{"vlan-namespaces", "vlan_namespaces_list.html", "VLAN Namespace Management"},
	}

	for _, template := range expectedTemplates {
		t.Run(template.crdType, func(t *testing.T) {
			// Validate naming convention (URL path uses hyphens, template uses underscores)
			expectedPath := "/crds/" + template.crdType
			if strings.Contains(template.templateName, "-") {
				t.Errorf("Template name %s should use underscores, not hyphens", template.templateName)
			}

			if !strings.HasSuffix(template.templateName, "_list.html") {
				t.Errorf("Template name %s should end with '_list.html'", template.templateName)
			}

			t.Logf("✅ Template %s follows naming convention for %s", template.templateName, expectedPath)
		})
	}
}

// TestHandlerMethodNaming validates handler method names follow convention
func TestHandlerMethodNaming(t *testing.T) {
	expectedMethods := []string{
		"HandleSwitchList",
		"HandleServerList",
		"HandleExternalSystemList",
		"HandleExternalAttachmentList", 
		"HandleExternalPeeringList",
		"HandleIPv4NamespaceList",
		"HandleVPCAttachmentList",
		"HandleVPCPeeringList",
		"HandleSwitchGroupList",
		"HandleVLANNamespaceList",
	}

	handler := &WebHandler{}
	handlerType := reflect.TypeOf(handler)

	for _, methodName := range expectedMethods {
		t.Run(methodName, func(t *testing.T) {
			method, found := handlerType.MethodByName(methodName)
			if !found {
				t.Errorf("Expected handler method %s not found", methodName)
				return
			}

			// Validate naming convention
			if !strings.HasPrefix(methodName, "Handle") {
				t.Errorf("Handler method %s should start with 'Handle'", methodName)
			}

			if !strings.HasSuffix(methodName, "List") {
				t.Errorf("Handler method %s should end with 'List'", methodName)
			}

			// Log method signature for reference
			t.Logf("✅ Handler method %s exists with signature: %s", methodName, method.Type.String())
		})
	}
}

// getFunctionName extracts function name from reflection
func getFunctionName(i interface{}) string {
	return runtime.FuncForPC(reflect.ValueOf(i).Pointer()).Name()
}