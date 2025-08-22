# Servers Audit Checklist

**Page URL**: `/crds/servers`  
**Page Purpose**: Server resource management interface for physical and virtual server inventory and configuration  
**Last Updated**: 2025-01-22

## Page Overview

The Servers page manages server resources within CNOC including physical servers, virtual machines, and containerized workloads. This interface handles server lifecycle management, BMC connections, VPC attachments, and hardware monitoring.

### Key User Workflows
1. View and manage server inventory
2. Configure server network attachments
3. Monitor server health and BMC connectivity
4. Provision new servers and workloads
5. Manage server-to-VPC associations

## Navigation Elements

### ✅ Sidebar Navigation
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Servers nav item | Sidebar Wiring API section | Active state, highlighted | test/web/sidebar_navigation_test.go:28 | ✅ **Covered** |
| Servers badge | Nav item | Shows real server count | test/web/sidebar_navigation_test.go:46 | ⚠️ **Issue**: Currently shows zero |

### ✅ Breadcrumb Navigation
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Breadcrumb container | Top of page | `Home > CRDs > Wiring API > Servers` | ❌ No coverage | 🔴 **Gap**: Need breadcrumb test |
| Home link | Breadcrumb | Links to `/` | ❌ No coverage | 🔴 **Gap**: Need breadcrumb navigation test |
| CRDs link | Breadcrumb | Links to `/crds` | ❌ No coverage | 🔴 **Gap**: Need breadcrumb navigation test |

### ✅ Page Header
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Page title | Header area | "Server Resources" with server icon | ❌ No coverage | 🔴 **Gap**: Need header validation test |
| Page description | Header area | Descriptive text about server management | ❌ No coverage | 🔴 **Gap**: Need header content test |
| Add Server button | Header right | Visible, opens server creation modal | ❌ No coverage | 🔴 **Gap**: Need button interaction test |

## Data Display Elements

### ✅ Statistics Cards (Server Metrics)
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Total Servers card | Stats row, position 1 | Shows total server count | test/web/metrics_validation_test.go:64 | ✅ **Covered** |
| Active Servers card | Stats row, position 2 | Shows operational servers | test/web/metrics_validation_test.go:64 | ✅ **Covered** |
| BMC Connections card | Stats row, position 3 | Shows BMC connectivity status | test/web/metrics_validation_test.go:64 | ✅ **Covered** |
| VPC Attachments card | Stats row, position 4 | Shows server-to-VPC attachments | test/web/metrics_validation_test.go:64 | ✅ **Covered** |

### ✅ Server Data Table
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Table container | Main content area | Responsive table with server data | ❌ No coverage | 🔴 **Gap**: Need table structure test |
| Table headers | Table head | Name, Type, Status, BMC, VPC Attachments, CPU/Memory, Network Interfaces, Last Sync, Actions | ❌ No coverage | 🔴 **Gap**: Need table header test |
| Select all checkbox | Table header | Selects/deselects all visible servers | ❌ No coverage | 🔴 **Gap**: Need bulk selection test |
| Server row data | Table body | Displays server information correctly | ❌ No coverage | 🔴 **Gap**: Need data display test |
| Server type indicators | Type column | Physical, Virtual, Container badges | ❌ No coverage | 🔴 **Gap**: Need type indicator test |
| Status indicators | Status column | Color-coded badges (online/offline/maintenance) | ❌ No coverage | 🔴 **Gap**: Need status indicator test |
| BMC status | BMC column | Shows BMC connectivity and IP | ❌ No coverage | 🔴 **Gap**: Need BMC status test |
| Hardware specs | CPU/Memory column | Shows current hardware specifications | ❌ No coverage | 🔴 **Gap**: Need hardware display test |
| Network interfaces | Network column | Shows interface count and types | ❌ No coverage | 🔴 **Gap**: Need interface display test |
| VPC attachment count | VPC column | Links to server's VPC attachments | ❌ No coverage | 🔴 **Gap**: Need VPC attachment test |

### ✅ Server Details View
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Hardware overview | Details section | CPU, memory, storage, network details | ❌ No coverage | 🔴 **Gap**: Need hardware details test |
| Network interface list | Details section | All network interfaces with status | ❌ No coverage | 🔴 **Gap**: Need interface list test |
| VPC attachments list | Details section | Current VPC associations | ❌ No coverage | 🔴 **Gap**: Need attachments list test |
| BMC configuration | Details section | BMC IP, credentials, status | ❌ No coverage | 🔴 **Gap**: Need BMC config test |

## Interactive Elements

### ✅ Filtering and Search
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Server type filter | Filters section | Dropdown (Physical, Virtual, Container, All) | ❌ No coverage | 🔴 **Gap**: Need type filter test |
| Status filter | Filters section | Dropdown (Online, Offline, Maintenance, All) | ❌ No coverage | 🔴 **Gap**: Need status filter test |
| Fabric filter | Filters section | Dropdown with fabric options | ❌ No coverage | 🔴 **Gap**: Need fabric filter test |
| VPC filter | Filters section | Dropdown with VPC options | ❌ No coverage | 🔴 **Gap**: Need VPC filter test |
| BMC status filter | Filters section | Filter by BMC connectivity | ❌ No coverage | 🔴 **Gap**: Need BMC filter test |
| Search input | Filters section | Search by name, IP, MAC, BMC | ❌ No coverage | 🔴 **Gap**: Need search functionality test |
| Advanced filters toggle | Filters section | Expands hardware specification filters | ❌ No coverage | 🔴 **Gap**: Need advanced filters test |

### ✅ Bulk Operations
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Bulk power on button | Table header | Powers on selected servers | ❌ No coverage | 🔴 **Gap**: Need bulk power test |
| Bulk power off button | Table header | Powers off selected servers | ❌ No coverage | 🔴 **Gap**: Need bulk power test |
| Bulk maintenance mode | Table header | Sets maintenance mode for selected servers | ❌ No coverage | 🔴 **Gap**: Need bulk maintenance test |
| Bulk VPC attach | Table header | Attaches selected servers to VPC | ❌ No coverage | 🔴 **Gap**: Need bulk attach test |
| Refresh button | Table header | Refreshes server data | ❌ No coverage | 🔴 **Gap**: Need refresh test |
| Export dropdown | Table header | Export to CSV, JSON, YAML | ❌ No coverage | 🔴 **Gap**: Need export functionality test |

### ✅ Add Server Modal
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Modal container | Overlay | Bootstrap modal with server configuration form | ❌ No coverage | 🔴 **Gap**: Need modal test |
| Server type selection | Modal form | Radio buttons for Physical/Virtual/Container | ❌ No coverage | 🔴 **Gap**: Need type selection test |
| Basic information fields | Modal form | Name, description, fabric assignment | ❌ No coverage | 🔴 **Gap**: Need basic info test |
| Hardware specifications | Modal form | CPU, memory, storage configuration | ❌ No coverage | 🔴 **Gap**: Need hardware config test |
| Network interface config | Modal form | Interface types, MAC addresses, speed | ❌ No coverage | 🔴 **Gap**: Need interface config test |
| BMC configuration | Modal form | BMC IP, credentials, IPMI settings | ❌ No coverage | 🔴 **Gap**: Need BMC config test |
| VPC attachment options | Modal form | Select VPCs for initial attachment | ❌ No coverage | 🔴 **Gap**: Need VPC selection test |
| Form validation | Modal form | Validates required fields and conflicts | ❌ No coverage | 🔴 **Gap**: Need form validation test |

### ✅ Individual Server Actions
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| View details button | Action column | Opens server details page | ❌ No coverage | 🔴 **Gap**: Need view details test |
| Edit button | Action column | Opens server edit modal | ❌ No coverage | 🔴 **Gap**: Need edit functionality test |
| Power control dropdown | Actions | Power on/off/restart options | ❌ No coverage | 🔴 **Gap**: Need power control test |
| BMC console | Actions dropdown | Opens BMC console interface | ❌ No coverage | 🔴 **Gap**: Need BMC console test |
| Attach to VPC | Actions dropdown | Opens VPC attachment modal | ❌ No coverage | 🔴 **Gap**: Need VPC attach test |
| Network configuration | Actions dropdown | Opens network interface configuration | ❌ No coverage | 🔴 **Gap**: Need network config test |
| Maintenance mode | Actions dropdown | Toggles maintenance mode | ❌ No coverage | 🔴 **Gap**: Need maintenance toggle test |
| Delete action | Actions dropdown | Confirms and removes server | ❌ No coverage | 🔴 **Gap**: Need delete action test |

## Visual Design Elements

### ✅ Bootstrap Styling
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Card components | Statistics and content | Bootstrap 5 card styling | ❌ No coverage | 🔴 **Gap**: Need styling consistency test |
| Button styling | All buttons | Bootstrap button classes with appropriate colors | ❌ No coverage | 🔴 **Gap**: Need button styling test |
| Badge styling | Status and type indicators | Bootstrap badges with semantic colors | ❌ No coverage | 🔴 **Gap**: Need badge styling test |
| Table styling | Server data table | Bootstrap table classes with hover effects | ❌ No coverage | 🔴 **Gap**: Need table styling test |
| Form styling | Modal forms | Bootstrap form controls and validation | ❌ No coverage | 🔴 **Gap**: Need form styling test |

### ✅ Server-Specific Visual Elements
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Server type icons | Throughout interface | Distinct icons for physical/virtual/container | ❌ No coverage | 🔴 **Gap**: Need icon consistency test |
| Status color coding | Status indicators | Green (online), red (offline), yellow (maintenance) | ❌ No coverage | 🔴 **Gap**: Need color coding test |
| Hardware resource indicators | Hardware columns | Visual representation of resource usage | ❌ No coverage | 🔴 **Gap**: Need resource indicators test |
| BMC connectivity indicators | BMC column | Clear indication of BMC status | ❌ No coverage | 🔴 **Gap**: Need BMC indicators test |

### ✅ Help and Context Information
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Server types help | Add modal | Explains different server types and use cases | ❌ No coverage | 🔴 **Gap**: Need help content test |
| BMC configuration guide | BMC fields | Guidance on BMC setup and IPMI | ❌ No coverage | 🔴 **Gap**: Need BMC guidance test |
| Network interface help | Interface config | Explains interface types and configuration | ❌ No coverage | 🔴 **Gap**: Need interface help test |
| VPC attachment guidance | Attachment modal | Explains VPC connectivity options | ❌ No coverage | 🔴 **Gap**: Need attachment guidance test |

## Performance Requirements

### ✅ Page Load Performance
| Requirement | Expected State | Current Test Coverage | Gap Analysis |
|-------------|----------------|---------------------|--------------|
| Initial page load | < 2 seconds | ❌ No coverage | 🔴 **Gap**: Need performance test |
| Server table rendering | < 1 second for 1000 servers | ❌ No coverage | 🔴 **Gap**: Need table performance test |
| Filter response time | < 300ms | ❌ No coverage | 🔴 **Gap**: Need filter performance test |
| Hardware details loading | < 1 second for detailed view | ❌ No coverage | 🔴 **Gap**: Need details performance test |

### ✅ Data Accuracy
| Requirement | Expected State | Current Test Coverage | Gap Analysis |
|-------------|----------------|---------------------|--------------|
| Server metrics accuracy | Real data, not static values | test/web/metrics_validation_test.go:64 | ✅ **Covered** |
| Hardware specifications | Accurate CPU, memory, storage data | ❌ No coverage | 🔴 **Gap**: Need hardware accuracy test |
| BMC status synchronization | Real-time BMC connectivity status | ❌ No coverage | 🔴 **Gap**: Need BMC sync test |
| VPC attachment accuracy | Shows current VPC associations | ❌ No coverage | 🔴 **Gap**: Need attachment accuracy test |

## Error States

### ✅ Empty Data Handling
| Scenario | Expected State | Current Test Coverage | Gap Analysis |
|----------|----------------|---------------------|--------------|
| No servers exist | Shows empty state with add guidance | ❌ No coverage | 🔴 **Gap**: Need empty state test |
| No available hardware | Appropriate messaging for resource constraints | ❌ No coverage | 🔴 **Gap**: Need no-hardware state test |
| Filter returns no results | Shows "no results" message | ❌ No coverage | 🔴 **Gap**: Need filter empty state test |

### ✅ Server Error Handling
| Scenario | Expected State | Current Test Coverage | Gap Analysis |
|----------|----------------|---------------------|--------------|
| Server offline | Shows offline status with troubleshooting info | ❌ No coverage | 🔴 **Gap**: Need offline state test |
| BMC unreachable | Shows BMC error with connectivity guidance | ❌ No coverage | 🔴 **Gap**: Need BMC error test |
| Hardware failure | Shows hardware failure indicators and alerts | ❌ No coverage | 🔴 **Gap**: Need hardware failure test |
| Network interface issues | Shows interface errors and status | ❌ No coverage | 🔴 **Gap**: Need interface error test |
| VPC attachment failures | Shows attachment errors and resolution steps | ❌ No coverage | 🔴 **Gap**: Need attachment error test |

### ✅ API Error Handling
| Scenario | Expected State | Current Test Coverage | Gap Analysis |
|----------|----------------|---------------------|--------------|
| Server API errors | Shows user-friendly error messages | ❌ No coverage | 🔴 **Gap**: Need API error handling test |
| BMC API failures | Handles BMC communication errors gracefully | ❌ No coverage | 🔴 **Gap**: Need BMC API error test |
| Power control failures | Shows power operation error states | ❌ No coverage | 🔴 **Gap**: Need power error test |

## Test Coverage Mapping

### ✅ Existing Test Coverage Summary
| Test File | Coverage Areas | Line Numbers | Notes |
|-----------|---------------|--------------|-------|
| `test/web/metrics_validation_test.go` | Server statistics | Lines 64-67 | ✅ Basic metrics testing |
| `test/web/sidebar_navigation_test.go` | Navigation badges | Line 28 | ⚠️ Badges show zero issue |

### ✅ Coverage Gaps Requiring New Tests
| Gap Area | Priority | Recommended Test File | Estimated Effort |
|----------|----------|---------------------|------------------|
| Server table and data display | 🔴 High | `test/web/server_table_test.go` | 3-4 hours |
| Server creation and editing | 🔴 High | `test/web/server_modal_test.go` | 4-5 hours |
| BMC functionality | 🔴 High | `test/web/server_bmc_test.go` | 3-4 hours |
| VPC attachment management | 🔴 High | `test/web/server_vpc_attachment_test.go` | 3-4 hours |
| Power control operations | 🔴 High | `test/web/server_power_test.go` | 2-3 hours |
| Hardware specification display | 🟡 Medium | `test/web/server_hardware_test.go` | 2-3 hours |
| Server filtering and search | 🟡 Medium | `test/web/server_filtering_test.go` | 2-3 hours |
| Bulk operations | 🟡 Medium | `test/web/server_bulk_ops_test.go` | 2-3 hours |
| Error state handling | 🟡 Medium | `test/web/server_error_states_test.go` | 3-4 hours |

## Coverage Gap Analysis

### ✅ Critical Gaps (Blocking Issues)
1. **Server table testing**: No validation of server data display
2. **Modal functionality**: Server creation/edit modals not tested
3. **BMC operations**: Critical BMC functionality not validated
4. **VPC attachment management**: Server-VPC relationships not tested

### ✅ High Priority Gaps
1. **Power control**: No testing of server power operations
2. **Hardware specifications**: Hardware data display not validated
3. **Error handling**: No comprehensive error state testing
4. **Visual consistency**: No automated styling validation

### ✅ Medium Priority Gaps
1. **Filtering functionality**: No testing of server filters
2. **Bulk operations**: Missing bulk action testing
3. **Performance**: No automated performance benchmarks
4. **Accessibility**: No accessibility compliance testing

### ✅ Test Development Recommendations
1. **Immediate (Week 1)**: Create server table and modal tests
2. **Short-term (Week 2-3)**: Add BMC and VPC attachment tests
3. **Medium-term (Month 1)**: Implement power control and bulk operation tests
4. **Long-term (Month 2+)**: Add performance and accessibility tests

## Manual Testing Checklist

### ✅ Quick Validation (5 minutes)
- [ ] Page loads without errors
- [ ] Statistics cards show real data
- [ ] Server table displays with proper columns
- [ ] Add Server button opens modal
- [ ] Basic filters work (type, status)
- [ ] Search functionality responds

### ✅ Comprehensive Validation (30 minutes)
- [ ] All navigation elements working
- [ ] All filter combinations work correctly
- [ ] Bulk operations function properly
- [ ] Add Server modal validates input
- [ ] Individual server actions work
- [ ] BMC connectivity displays correctly
- [ ] VPC attachments show accurately
- [ ] Power control operations function
- [ ] Error states display appropriately
- [ ] Mobile responsiveness acceptable

---

**Total Elements Documented**: 79  
**Elements with Test Coverage**: 3 (3.8%)  
**Critical Gaps**: 76 (96.2%)  
**Next Action**: Create `test/web/server_table_test.go` and `test/web/server_modal_test.go`