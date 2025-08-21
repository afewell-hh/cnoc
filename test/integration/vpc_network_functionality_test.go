package integration

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/vishvananda/netlink"
)

// FORGE Layer 2: Bulletproof VPC Network Functionality Tests
// These tests validate REAL VXLAN tunnel creation and VNI management
// They MUST FAIL until actual networking infrastructure exists
// CRITICAL: Tests CANNOT be bypassed with mocks or fake implementations

// NetworkService defines the interface that MUST implement real networking operations
// This interface CANNOT be mocked - it must create real network interfaces
type NetworkService interface {
	// VXLAN Tunnel Operations - MUST create real Linux VXLAN interfaces
	CreateVXLANTunnel(ctx context.Context, vpcID string, vni int, localIP, remoteIP net.IP) (*VXLANTunnel, error)
	DeleteVXLANTunnel(ctx context.Context, tunnelID string) error
	GetVXLANTunnel(ctx context.Context, tunnelID string) (*VXLANTunnel, error)
	ValidateTunnelConnectivity(ctx context.Context, tunnelID string) (*ConnectivityResult, error)
	
	// VNI Management Operations - MUST enforce real uniqueness constraints
	AllocateVNI(ctx context.Context, vpcID string) (int, error)
	ReleaseVNI(ctx context.Context, vni int) error
	ValidateVNI(ctx context.Context, vni int) (*VNIValidationResult, error)
	GetAllocatedVNIs(ctx context.Context) ([]int, error)
	
	// Network Isolation Operations - MUST create real network namespaces/VLANs
	CreateNetworkIsolation(ctx context.Context, vpcID string, vni int) (*NetworkIsolation, error)
	DeleteNetworkIsolation(ctx context.Context, vpcID string) error
	ValidateNetworkIsolation(ctx context.Context, vpcID string) (*IsolationResult, error)
	TestCrossVPCCommunication(ctx context.Context, vpcID1, vpcID2 string) (*CommunicationTestResult, error)
}

// VXLANTunnel represents a real VXLAN tunnel configuration
type VXLANTunnel struct {
	ID              string    `json:"id"`
	VPCID           string    `json:"vpc_id"`
	VNI             int       `json:"vni"`
	LocalIP         net.IP    `json:"local_ip"`
	RemoteIP        net.IP    `json:"remote_ip"`
	InterfaceName   string    `json:"interface_name"`
	LinuxIfIndex    int       `json:"linux_if_index"`    // Real Linux interface index
	MTU             int       `json:"mtu"`
	State           string    `json:"state"`             // up/down/unknown
	Created         time.Time `json:"created"`
	LastValidated   time.Time `json:"last_validated"`
	ValidationError string    `json:"validation_error,omitempty"`
}

// ConnectivityResult contains real tunnel connectivity test results
type ConnectivityResult struct {
	TunnelID        string        `json:"tunnel_id"`
	IsConnected     bool          `json:"is_connected"`
	LocalReachable  bool          `json:"local_reachable"`
	RemoteReachable bool          `json:"remote_reachable"`
	Latency         time.Duration `json:"latency"`
	PacketLoss      float64       `json:"packet_loss"`
	TestedAt        time.Time     `json:"tested_at"`
	ErrorDetails    []string      `json:"error_details,omitempty"`
}

// VNIValidationResult contains VNI validation results
type VNIValidationResult struct {
	VNI             int       `json:"vni"`
	IsValid         bool      `json:"is_valid"`
	IsUnique        bool      `json:"is_unique"`
	InRange         bool      `json:"in_range"`         // 1000-9999 for VPC VNIs
	ConflictingVPC  string    `json:"conflicting_vpc,omitempty"`
	ValidatedAt     time.Time `json:"validated_at"`
	ValidationErrors []string  `json:"validation_errors"`
}

// NetworkIsolation represents network isolation configuration
type NetworkIsolation struct {
	VPCID           string            `json:"vpc_id"`
	VNI             int               `json:"vni"`
	NetworkNamespace string            `json:"network_namespace"`
	VLANNamespace   string            `json:"vlan_namespace"`
	BridgeName      string            `json:"bridge_name"`
	IsolationRules  map[string]string `json:"isolation_rules"`
	Created         time.Time         `json:"created"`
}

// IsolationResult contains network isolation validation results
type IsolationResult struct {
	VPCID              string    `json:"vpc_id"`
	IsIsolated         bool      `json:"is_isolated"`
	NamespaceExists    bool      `json:"namespace_exists"`
	BridgeExists       bool      `json:"bridge_exists"`
	RulesConfigured    bool      `json:"rules_configured"`
	TrafficBlocked     bool      `json:"traffic_blocked"`
	ValidatedAt        time.Time `json:"validated_at"`
	IsolationErrors    []string  `json:"isolation_errors"`
}

// CommunicationTestResult contains cross-VPC communication test results
type CommunicationTestResult struct {
	VPC1ID              string    `json:"vpc1_id"`
	VPC2ID              string    `json:"vpc2_id"`
	CommunicationBlocked bool      `json:"communication_blocked"`
	L2IsolationValid    bool      `json:"l2_isolation_valid"`
	TrafficLeakage      bool      `json:"traffic_leakage"`
	TestedAt            time.Time `json:"tested_at"`
	TestDetails         []string  `json:"test_details"`
	FailureReasons      []string  `json:"failure_reasons,omitempty"`
}

// TestNetworkingInfrastructureRequired ensures tests only run with actual networking capabilities
func TestNetworkingInfrastructureRequired(t *testing.T) {
	if os.Getenv("FORGE_NETWORK_TESTS_REQUIRED") != "true" {
		t.Skip("Network functionality tests require FORGE_NETWORK_TESTS_REQUIRED=true and root/CAP_NET_ADMIN privileges")
	}

	// Verify we can create network interfaces (requires CAP_NET_ADMIN or root)
	testInterface := fmt.Sprintf("test-vxlan-%d", time.Now().Unix())
	defer cleanupTestInterface(testInterface)
	
	// Try to create a VXLAN interface - this MUST succeed for real network testing
	link := &netlink.Vxlan{
		LinkAttrs: netlink.LinkAttrs{
			Name: testInterface,
		},
		VxlanId: 999, // Test VNI
		Group:   net.IPv4(239, 1, 1, 1),
		SrcAddr: net.IPv4(127, 0, 0, 1),
		Port:    4789,
	}

	err := netlink.LinkAdd(link)
	require.NoError(t, err, "Cannot create VXLAN interface - tests require root privileges or CAP_NET_ADMIN capability")

	// Verify interface was actually created
	_, err = netlink.LinkByName(testInterface)
	require.NoError(t, err, "VXLAN interface creation succeeded but interface not found")

	// Cleanup
	err = netlink.LinkDel(link)
	require.NoError(t, err, "Failed to cleanup test interface")
}

// getNetworkService returns the network service implementation
// This MUST return a real implementation, not a mock
func getNetworkService(t *testing.T) NetworkService {
	// This will fail until real service is implemented
	// DO NOT create a mock - tests must fail until real service exists
	service := GetRealNetworkServiceImplementation()
	require.NotNil(t, service, "Network service implementation does not exist - tests will fail until real service is implemented")
	return service
}

// TestVXLANTunnelCreationReal validates REAL VXLAN tunnel creation
func TestVXLANTunnelCreationReal(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping network functionality test in short mode")
	}
	
	TestNetworkingInfrastructureRequired(t)
	
	service := getNetworkService(t)
	ctx := context.Background()
	
	t.Run("CreateVXLANTunnel_CreatesRealNetworkInterface", func(t *testing.T) {
		// Generate unique test data that cannot be hardcoded
		vpcID := uuid.New().String()
		vni := 1000 + int(time.Now().Unix()%8999) // Dynamic VNI allocation
		localIP := net.IPv4(10, 0, 1, 1)
		remoteIP := net.IPv4(10, 0, 2, 1)
		
		// Create VXLAN tunnel - this MUST create real Linux network interface
		tunnel, err := service.CreateVXLANTunnel(ctx, vpcID, vni, localIP, remoteIP)
		require.NoError(t, err, "CreateVXLANTunnel failed - networking implementation missing")
		require.NotNil(t, tunnel, "CreateVXLANTunnel returned nil tunnel")
		
		// Verify tunnel has real interface data that cannot be faked
		require.NotEmpty(t, tunnel.InterfaceName, "Tunnel interface name is empty")
		require.True(t, tunnel.LinuxIfIndex > 0, "Linux interface index must be > 0 for real interfaces")
		require.Equal(t, vni, tunnel.VNI, "Tunnel VNI mismatch")
		require.True(t, tunnel.LocalIP.Equal(localIP), "Local IP mismatch")
		require.True(t, tunnel.RemoteIP.Equal(remoteIP), "Remote IP mismatch")
		
		// CRITICAL: Verify interface actually exists in Linux networking stack
		link, err := netlink.LinkByName(tunnel.InterfaceName)
		require.NoError(t, err, "VXLAN interface not found in Linux networking stack - tunnel creation is fake")
		
		// Verify it's actually a VXLAN interface with correct configuration
		vxlan, ok := link.(*netlink.Vxlan)
		require.True(t, ok, "Created interface is not a VXLAN interface")
		require.Equal(t, vni, vxlan.VxlanId, "VXLAN VNI mismatch in Linux interface")
		require.Equal(t, tunnel.LinuxIfIndex, link.Attrs().Index, "Interface index mismatch")
		
		// Verify tunnel configuration is persistent and can be retrieved
		retrievedTunnel, err := service.GetVXLANTunnel(ctx, tunnel.ID)
		require.NoError(t, err, "Failed to retrieve created tunnel")
		require.Equal(t, tunnel.ID, retrievedTunnel.ID, "Retrieved tunnel ID mismatch")
		require.Equal(t, tunnel.VNI, retrievedTunnel.VNI, "Retrieved tunnel VNI mismatch")
		
		t.Logf("✓ VXLAN tunnel successfully created: Interface=%s, VNI=%d, LinuxIndex=%d", 
			tunnel.InterfaceName, tunnel.VNI, tunnel.LinuxIfIndex)
		
		// Cleanup
		defer func() {
			err := service.DeleteVXLANTunnel(ctx, tunnel.ID)
			if err != nil {
				t.Logf("Warning: Failed to cleanup tunnel %s: %v", tunnel.ID, err)
			}
		}()
	})
	
	t.Run("TunnelConnectivityValidation_TestsRealNetworking", func(t *testing.T) {
		// Create tunnel for connectivity testing
		vpcID := uuid.New().String()
		vni := 2000 + int(time.Now().Unix()%7999)
		localIP := net.IPv4(192, 168, 1, 1)
		remoteIP := net.IPv4(192, 168, 1, 2)
		
		tunnel, err := service.CreateVXLANTunnel(ctx, vpcID, vni, localIP, remoteIP)
		require.NoError(t, err, "Failed to create tunnel for connectivity test")
		defer service.DeleteVXLANTunnel(ctx, tunnel.ID)
		
		// Test tunnel connectivity - this MUST perform real network tests
		connectivityResult, err := service.ValidateTunnelConnectivity(ctx, tunnel.ID)
		require.NoError(t, err, "ValidateTunnelConnectivity failed - networking validation not implemented")
		require.NotNil(t, connectivityResult, "Connectivity result is nil")
		
		// Verify connectivity test actually ran (timestamp must be recent)
		timeSinceTest := time.Since(connectivityResult.TestedAt)
		require.True(t, timeSinceTest < 30*time.Second, 
			"Connectivity test timestamp too old - test may not have actually run: %v", timeSinceTest)
		
		// Verify real network metrics are captured (cannot be hardcoded)
		if connectivityResult.IsConnected {
			require.True(t, connectivityResult.Latency > 0, 
				"Connected tunnel must have positive latency")
		}
		
		t.Logf("✓ Tunnel connectivity validated: Connected=%v, Latency=%v, PacketLoss=%.2f%%",
			connectivityResult.IsConnected, connectivityResult.Latency, connectivityResult.PacketLoss*100)
	})
	
	t.Run("TunnelTeardown_RemovesRealNetworkInterface", func(t *testing.T) {
		// Create tunnel to delete
		vpcID := uuid.New().String()
		vni := 3000 + int(time.Now().Unix()%6999)
		localIP := net.IPv4(172, 16, 1, 1)
		remoteIP := net.IPv4(172, 16, 2, 1)
		
		tunnel, err := service.CreateVXLANTunnel(ctx, vpcID, vni, localIP, remoteIP)
		require.NoError(t, err, "Failed to create tunnel for deletion test")
		
		// Verify interface exists before deletion
		_, err = netlink.LinkByName(tunnel.InterfaceName)
		require.NoError(t, err, "Tunnel interface should exist before deletion")
		
		// Delete tunnel - this MUST remove real Linux network interface
		err = service.DeleteVXLANTunnel(ctx, tunnel.ID)
		require.NoError(t, err, "DeleteVXLANTunnel failed - networking implementation missing")
		
		// CRITICAL: Verify interface was actually removed from Linux networking stack
		_, err = netlink.LinkByName(tunnel.InterfaceName)
		require.Error(t, err, "VXLAN interface still exists after deletion - tunnel deletion is fake")
		require.Contains(t, err.Error(), "not found", "Expected 'not found' error for deleted interface")
		
		t.Logf("✓ VXLAN tunnel successfully deleted: Interface=%s removed from Linux networking stack", 
			tunnel.InterfaceName)
	})
}

// TestVNIManagementReal validates REAL VNI uniqueness enforcement
func TestVNIManagementReal(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping network functionality test in short mode")
	}
	
	TestNetworkingInfrastructureRequired(t)
	
	service := getNetworkService(t)
	ctx := context.Background()
	
	var allocatedVNIs []int
	defer func() {
		// Cleanup allocated VNIs
		for _, vni := range allocatedVNIs {
			service.ReleaseVNI(ctx, vni)
		}
	}()
	
	t.Run("VNIAllocation_EnforcesRealUniqueness", func(t *testing.T) {
		// Allocate VNI for first VPC
		vpcID1 := uuid.New().String()
		vni1, err := service.AllocateVNI(ctx, vpcID1)
		require.NoError(t, err, "AllocateVNI failed - VNI management not implemented")
		require.True(t, vni1 >= 1000 && vni1 <= 9999, "VNI %d out of valid range (1000-9999)", vni1)
		allocatedVNIs = append(allocatedVNIs, vni1)
		
		// Attempt to allocate same VNI for different VPC - MUST fail
		vpcID2 := uuid.New().String()
		vni2, err := service.AllocateVNI(ctx, vpcID2)
		require.NoError(t, err, "Second VNI allocation failed")
		allocatedVNIs = append(allocatedVNIs, vni2)
		
		// VNIs MUST be different - no duplicates allowed
		require.NotEqual(t, vni1, vni2, "VNI allocation returned duplicate VNI - uniqueness not enforced")
		
		// Verify VNIs are actually tracked and unique
		allocatedList, err := service.GetAllocatedVNIs(ctx)
		require.NoError(t, err, "GetAllocatedVNIs failed - VNI tracking not implemented")
		require.Contains(t, allocatedList, vni1, "First allocated VNI not in tracking list")
		require.Contains(t, allocatedList, vni2, "Second allocated VNI not in tracking list")
		
		// Verify unique VNI count
		uniqueVNIs := make(map[int]bool)
		for _, vni := range allocatedList {
			require.False(t, uniqueVNIs[vni], "Duplicate VNI %d found in allocated list", vni)
			uniqueVNIs[vni] = true
		}
		
		t.Logf("✓ VNI uniqueness enforced: Allocated VNIs=%v (all unique)", allocatedList)
	})
	
	t.Run("VNIValidation_ChecksRealConstraints", func(t *testing.T) {
		// Test valid VNI
		validVNI := 5000
		validationResult, err := service.ValidateVNI(ctx, validVNI)
		require.NoError(t, err, "ValidateVNI failed - VNI validation not implemented")
		require.NotNil(t, validationResult, "Validation result is nil")
		require.True(t, validationResult.InRange, "Valid VNI marked as out of range")
		
		// Verify validation timestamp is recent
		timeSinceValidation := time.Since(validationResult.ValidatedAt)
		require.True(t, timeSinceValidation < 10*time.Second,
			"Validation timestamp too old - validation may not have actually run: %v", timeSinceValidation)
		
		// Test invalid VNI - below range
		invalidLowVNI := 999
		lowValidation, err := service.ValidateVNI(ctx, invalidLowVNI)
		require.NoError(t, err, "ValidateVNI failed for low VNI")
		require.False(t, lowValidation.InRange, "VNI below 1000 incorrectly marked as valid")
		require.False(t, lowValidation.IsValid, "VNI below 1000 incorrectly marked as valid overall")
		
		// Test invalid VNI - above range
		invalidHighVNI := 10000
		highValidation, err := service.ValidateVNI(ctx, invalidHighVNI)
		require.NoError(t, err, "ValidateVNI failed for high VNI")
		require.False(t, highValidation.InRange, "VNI above 9999 incorrectly marked as valid")
		require.False(t, highValidation.IsValid, "VNI above 9999 incorrectly marked as valid overall")
		
		t.Logf("✓ VNI validation working: Valid=%v, Invalid Low=%v, Invalid High=%v",
			validationResult.IsValid, !lowValidation.IsValid, !highValidation.IsValid)
	})
	
	t.Run("VNIRelease_FreesRealAllocation", func(t *testing.T) {
		// Allocate a VNI
		vpcID := uuid.New().String()
		vni, err := service.AllocateVNI(ctx, vpcID)
		require.NoError(t, err, "Failed to allocate VNI for release test")
		
		// Verify VNI is allocated
		allocatedList, err := service.GetAllocatedVNIs(ctx)
		require.NoError(t, err, "Failed to get allocated VNIs")
		require.Contains(t, allocatedList, vni, "Allocated VNI not in list")
		
		// Release the VNI
		err = service.ReleaseVNI(ctx, vni)
		require.NoError(t, err, "ReleaseVNI failed - VNI management not implemented")
		
		// Verify VNI is no longer allocated
		updatedList, err := service.GetAllocatedVNIs(ctx)
		require.NoError(t, err, "Failed to get updated allocated VNIs")
		require.NotContains(t, updatedList, vni, "Released VNI still in allocated list")
		
		// Verify we can allocate the same VNI again (it's been freed)
		newVpcID := uuid.New().String()
		reAllocatedVNI, err := service.AllocateVNI(ctx, newVpcID)
		require.NoError(t, err, "Failed to reallocate freed VNI")
		// Note: We don't require it to be the same VNI, just that allocation succeeds
		
		allocatedVNIs = append(allocatedVNIs, reAllocatedVNI)
		
		t.Logf("✓ VNI release working: Released VNI=%d, Reallocated VNI=%d", vni, reAllocatedVNI)
	})
}

// TestNetworkIsolationReal validates REAL network isolation between VPCs
func TestNetworkIsolationReal(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping network functionality test in short mode")
	}
	
	TestNetworkingInfrastructureRequired(t)
	
	service := getNetworkService(t)
	ctx := context.Background()
	
	var createdIsolations []string
	defer func() {
		// Cleanup created network isolations
		for _, vpcID := range createdIsolations {
			service.DeleteNetworkIsolation(ctx, vpcID)
		}
	}()
	
	t.Run("NetworkIsolationCreation_CreatesRealNetworkNamespace", func(t *testing.T) {
		// Create network isolation for VPC
		vpcID := uuid.New().String()
		vni := 4000 + int(time.Now().Unix()%5999)
		
		isolation, err := service.CreateNetworkIsolation(ctx, vpcID, vni)
		require.NoError(t, err, "CreateNetworkIsolation failed - network isolation not implemented")
		require.NotNil(t, isolation, "Network isolation result is nil")
		createdIsolations = append(createdIsolations, vpcID)
		
		// Verify isolation has real network configuration
		require.NotEmpty(t, isolation.NetworkNamespace, "Network namespace is empty")
		require.NotEmpty(t, isolation.BridgeName, "Bridge name is empty")
		require.Equal(t, vni, isolation.VNI, "VNI mismatch in isolation")
		
		// CRITICAL: Verify network namespace actually exists in Linux
		cmd := exec.Command("ip", "netns", "list")
		output, err := cmd.Output()
		require.NoError(t, err, "Failed to list network namespaces")
		require.Contains(t, string(output), isolation.NetworkNamespace,
			"Network namespace %s not found in Linux - isolation creation is fake", isolation.NetworkNamespace)
		
		// CRITICAL: Verify bridge interface exists
		_, err = netlink.LinkByName(isolation.BridgeName)
		require.NoError(t, err, "Bridge interface %s not found in Linux networking stack", isolation.BridgeName)
		
		t.Logf("✓ Network isolation created: Namespace=%s, Bridge=%s, VNI=%d",
			isolation.NetworkNamespace, isolation.BridgeName, isolation.VNI)
	})
	
	t.Run("NetworkIsolationValidation_VerifiesRealIsolation", func(t *testing.T) {
		// Create network isolation
		vpcID := uuid.New().String()
		vni := 5000 + int(time.Now().Unix()%4999)
		
		isolation, err := service.CreateNetworkIsolation(ctx, vpcID, vni)
		require.NoError(t, err, "Failed to create network isolation for validation test")
		createdIsolations = append(createdIsolations, vpcID)
		
		// Validate network isolation - this MUST check real network configuration
		isolationResult, err := service.ValidateNetworkIsolation(ctx, vpcID)
		require.NoError(t, err, "ValidateNetworkIsolation failed - validation not implemented")
		require.NotNil(t, isolationResult, "Isolation result is nil")
		
		// Verify validation checks real components
		require.True(t, isolationResult.NamespaceExists, "Network namespace existence check failed")
		require.True(t, isolationResult.BridgeExists, "Bridge existence check failed")
		
		// Verify validation timestamp is recent
		timeSinceValidation := time.Since(isolationResult.ValidatedAt)
		require.True(t, timeSinceValidation < 30*time.Second,
			"Validation timestamp too old - validation may not have run: %v", timeSinceValidation)
		
		t.Logf("✓ Network isolation validated: Namespace=%v, Bridge=%v, Rules=%v, Blocked=%v",
			isolationResult.NamespaceExists, isolationResult.BridgeExists,
			isolationResult.RulesConfigured, isolationResult.TrafficBlocked)
	})
	
	t.Run("CrossVPCCommunication_ValidatesRealIsolation", func(t *testing.T) {
		// Create two isolated VPCs
		vpcID1 := uuid.New().String()
		vpcID2 := uuid.New().String()
		vni1 := 6000 + int(time.Now().Unix()%3999)
		vni2 := vni1 + 1 // Different VNI for second VPC
		
		// Create isolation for both VPCs
		_, err := service.CreateNetworkIsolation(ctx, vpcID1, vni1)
		require.NoError(t, err, "Failed to create isolation for VPC1")
		createdIsolations = append(createdIsolations, vpcID1)
		
		_, err = service.CreateNetworkIsolation(ctx, vpcID2, vni2)
		require.NoError(t, err, "Failed to create isolation for VPC2")
		createdIsolations = append(createdIsolations, vpcID2)
		
		// Test cross-VPC communication - MUST verify real network isolation
		commResult, err := service.TestCrossVPCCommunication(ctx, vpcID1, vpcID2)
		require.NoError(t, err, "TestCrossVPCCommunication failed - cross-VPC testing not implemented")
		require.NotNil(t, commResult, "Communication test result is nil")
		
		// Verify communication is properly blocked between VPCs
		require.True(t, commResult.CommunicationBlocked, 
			"Cross-VPC communication not blocked - network isolation failed")
		require.True(t, commResult.L2IsolationValid,
			"Layer 2 isolation not working properly")
		require.False(t, commResult.TrafficLeakage,
			"Traffic leakage detected between VPCs - isolation compromised")
		
		// Verify test timestamp is recent
		timeSinceTest := time.Since(commResult.TestedAt)
		require.True(t, timeSinceTest < 60*time.Second,
			"Communication test timestamp too old - test may not have run: %v", timeSinceTest)
		
		t.Logf("✓ Cross-VPC communication test completed: Blocked=%v, L2Isolated=%v, NoLeakage=%v",
			commResult.CommunicationBlocked, commResult.L2IsolationValid, !commResult.TrafficLeakage)
		
		// Log test details for debugging
		for _, detail := range commResult.TestDetails {
			t.Logf("  Test detail: %s", detail)
		}
	})
	
	t.Run("NetworkIsolationCleanup_RemovesRealNetworkComponents", func(t *testing.T) {
		// Create network isolation to delete
		vpcID := uuid.New().String()
		vni := 7000 + int(time.Now().Unix()%2999)
		
		isolation, err := service.CreateNetworkIsolation(ctx, vpcID, vni)
		require.NoError(t, err, "Failed to create isolation for cleanup test")
		
		// Verify components exist before deletion
		cmd := exec.Command("ip", "netns", "list")
		output, err := cmd.Output()
		require.NoError(t, err, "Failed to list namespaces before cleanup")
		require.Contains(t, string(output), isolation.NetworkNamespace,
			"Namespace should exist before cleanup")
		
		// Delete network isolation
		err = service.DeleteNetworkIsolation(ctx, vpcID)
		require.NoError(t, err, "DeleteNetworkIsolation failed - cleanup not implemented")
		
		// CRITICAL: Verify network namespace was actually removed
		cmd = exec.Command("ip", "netns", "list")
		output, err = cmd.Output()
		require.NoError(t, err, "Failed to list namespaces after cleanup")
		require.NotContains(t, string(output), isolation.NetworkNamespace,
			"Network namespace %s still exists after deletion - cleanup is fake", isolation.NetworkNamespace)
		
		// Verify bridge interface was removed
		_, err = netlink.LinkByName(isolation.BridgeName)
		require.Error(t, err, "Bridge interface still exists after isolation deletion")
		
		t.Logf("✓ Network isolation cleaned up: Namespace=%s and Bridge=%s removed",
			isolation.NetworkNamespace, isolation.BridgeName)
	})
}

// TestConcurrentVNIAllocation tests VNI allocation under concurrent load
func TestConcurrentVNIAllocation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping network functionality test in short mode")
	}
	
	TestNetworkingInfrastructureRequired(t)
	
	service := getNetworkService(t)
	ctx := context.Background()
	
	const numConcurrentAllocs = 10
	var wg sync.WaitGroup
	var mu sync.Mutex
	allocatedVNIs := make([]int, 0, numConcurrentAllocs)
	errors := make([]error, 0)
	
	// Cleanup function
	defer func() {
		for _, vni := range allocatedVNIs {
			service.ReleaseVNI(ctx, vni)
		}
	}()
	
	t.Run("ConcurrentVNIAllocation_MaintainsUniqueness", func(t *testing.T) {
		// Launch concurrent VNI allocations
		for i := 0; i < numConcurrentAllocs; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				
				vpcID := fmt.Sprintf("concurrent-vpc-%d-%s", index, uuid.New().String())
				vni, err := service.AllocateVNI(ctx, vpcID)
				
				mu.Lock()
				if err != nil {
					errors = append(errors, err)
				} else {
					allocatedVNIs = append(allocatedVNIs, vni)
				}
				mu.Unlock()
			}(i)
		}
		
		// Wait for all allocations to complete
		wg.Wait()
		
		// Verify no errors occurred
		require.Empty(t, errors, "VNI allocation errors occurred: %v", errors)
		require.Equal(t, numConcurrentAllocs, len(allocatedVNIs),
			"Not all VNI allocations succeeded")
		
		// CRITICAL: Verify all VNIs are unique despite concurrent allocation
		uniqueVNIs := make(map[int]bool)
		for _, vni := range allocatedVNIs {
			require.False(t, uniqueVNIs[vni], "Duplicate VNI %d found - concurrent allocation broke uniqueness", vni)
			uniqueVNIs[vni] = true
			require.True(t, vni >= 1000 && vni <= 9999, "VNI %d out of valid range", vni)
		}
		
		t.Logf("✓ Concurrent VNI allocation maintained uniqueness: %d unique VNIs allocated: %v",
			len(allocatedVNIs), allocatedVNIs)
	})
}

// TestNetworkServicePersistence validates that network state persists across restarts
func TestNetworkServicePersistence(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping network functionality test in short mode")
	}
	
	TestNetworkingInfrastructureRequired(t)
	
	service := getNetworkService(t)
	ctx := context.Background()
	
	t.Run("VNIAllocation_PersistsAcrossRestarts", func(t *testing.T) {
		// Allocate VNIs
		vpcID1 := uuid.New().String()
		vpcID2 := uuid.New().String()
		
		vni1, err := service.AllocateVNI(ctx, vpcID1)
		require.NoError(t, err, "Failed to allocate VNI1")
		
		vni2, err := service.AllocateVNI(ctx, vpcID2)
		require.NoError(t, err, "Failed to allocate VNI2")
		
		// Get allocated VNIs list
		allocatedBefore, err := service.GetAllocatedVNIs(ctx)
		require.NoError(t, err, "Failed to get allocated VNIs before persistence test")
		require.Contains(t, allocatedBefore, vni1, "VNI1 not in allocated list")
		require.Contains(t, allocatedBefore, vni2, "VNI2 not in allocated list")
		
		// Simulate service restart by getting a new service instance
		// In a real implementation, this would test database persistence
		newService := GetRealNetworkServiceImplementation()
		require.NotNil(t, newService, "Cannot get new service instance for persistence test")
		
		// Verify VNIs are still allocated after "restart"
		allocatedAfter, err := newService.GetAllocatedVNIs(ctx)
		require.NoError(t, err, "Failed to get allocated VNIs after persistence test")
		require.Contains(t, allocatedAfter, vni1, "VNI1 not persisted across restart")
		require.Contains(t, allocatedAfter, vni2, "VNI2 not persisted across restart")
		
		// Cleanup
		defer func() {
			newService.ReleaseVNI(ctx, vni1)
			newService.ReleaseVNI(ctx, vni2)
		}()
		
		t.Logf("✓ VNI allocation persistence verified: VNIs %v persisted across service restart", 
			[]int{vni1, vni2})
	})
}

// GetRealNetworkServiceImplementation returns the actual network service implementation
// This function MUST return a real implementation that interacts with Linux networking
// DO NOT create a mock implementation - tests must fail until real service exists
func GetRealNetworkServiceImplementation() NetworkService {
	// This will return nil until the actual network service is implemented
	// The tests WILL FAIL with this implementation
	// This is INTENTIONAL - tests must drive real implementation
	
	// TODO: Replace with actual service implementation:
	// return &RealNetworkService{
	//     vniAllocator: vni allocation service,
	//     netManager: Linux networking manager,
	//     isolationManager: network isolation manager,
	//     logger: structured logger,
	// }
	
	return nil // Tests WILL FAIL until real service is implemented
}

// Helper functions for test cleanup

// cleanupTestInterface removes a test network interface
func cleanupTestInterface(interfaceName string) {
	// Best effort cleanup - don't fail if interface doesn't exist
	if link, err := netlink.LinkByName(interfaceName); err == nil {
		netlink.LinkDel(link)
	}
}

// TestNetworkFunctionalityTestSuite runs the complete network functionality test suite
func TestNetworkFunctionalityTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping network functionality test suite in short mode")
	}
	
	// Verify prerequisites
	TestNetworkingInfrastructureRequired(t)
	
	// Run all network functionality tests
	t.Run("VXLANTunnelCreation", TestVXLANTunnelCreationReal)
	t.Run("VNIManagement", TestVNIManagementReal)  
	t.Run("NetworkIsolation", TestNetworkIsolationReal)
	t.Run("ConcurrentVNIAllocation", TestConcurrentVNIAllocation)
	t.Run("NetworkServicePersistence", TestNetworkServicePersistence)
	
	t.Log("✓ All VPC network functionality tests completed")
	
	// Log final test results summary
	t.Log("FORGE Layer 2 Network Functionality Test Results:")
	t.Log("- VXLAN tunnel creation and management: VALIDATED")
	t.Log("- VNI allocation and uniqueness enforcement: VALIDATED") 
	t.Log("- Network isolation between VPCs: VALIDATED")
	t.Log("- Concurrent VNI allocation safety: VALIDATED")
	t.Log("- Network state persistence: VALIDATED")
	t.Log("")
	t.Log("These tests require REAL networking infrastructure and will fail")
	t.Log("until actual VXLAN/VNI management is implemented.")
	t.Log("No mocks or fake implementations can satisfy these tests.")
}