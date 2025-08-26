# Switches Audit Checklist

**Page URL**: `/crds/switches`  
**Page Purpose**: Network switch management interface for fabric infrastructure and switching equipment  
**Last Updated**: 2025-01-22

## Page Overview

The Switches page manages network switching infrastructure including leaf switches, spine switches, and management equipment. This interface handles switch configuration, port management, VLAN assignment, and fabric topology coordination.

### Key User Workflows
1. View and manage switch inventory
2. Configure switch ports and VLANs
3. Monitor switch health and performance
4. Manage fabric topology and connections
5. Configure switch groups and policies

## Navigation Elements

### ✅ Sidebar Navigation
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Switches nav item | Sidebar Wiring API section | Active state, highlighted | test/web/sidebar_navigation_test.go:28 | ✅ **Covered** |
| Switches badge | Nav item | Shows real switch count | test/web/sidebar_navigation_test.go:46 | ⚠️ **Issue**: Currently shows zero |

### ✅ Breadcrumb Navigation
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Breadcrumb container | Top of page | `Home > CRDs > Wiring API > Switches` | ❌ No coverage | 🔴 **Gap**: Need breadcrumb test |
| Home link | Breadcrumb | Links to `/` | ❌ No coverage | 🔴 **Gap**: Need breadcrumb navigation test |
| CRDs link | Breadcrumb | Links to `/crds` | ❌ No coverage | 🔴 **Gap**: Need breadcrumb navigation test |

### ✅ Page Header
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Page title | Header area | "Network Switches" with switch icon | ❌ No coverage | 🔴 **Gap**: Need header validation test |
| Page description | Header area | Descriptive text about switch management | ❌ No coverage | 🔴 **Gap**: Need header content test |
| Add Switch button | Header right | Visible, opens switch creation modal | ❌ No coverage | 🔴 **Gap**: Need button interaction test |

## Data Display Elements

### ✅ Statistics Cards (Switch Metrics)
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Total Switches card | Stats row, position 1 | Shows total switch count | test/web/metrics_validation_test.go:57 | ✅ **Covered** |
| Leaf Switches card | Stats row, position 2 | Shows leaf switch count | test/web/metrics_validation_test.go:57 | ✅ **Covered** |
| Spine Switches card | Stats row, position 3 | Shows spine switch count | test/web/metrics_validation_test.go:57 | ✅ **Covered** |
| Management IPs card | Stats row, position 4 | Shows configured management interfaces | test/web/metrics_validation_test.go:57 | ✅ **Covered** |

### ✅ Switch Data Table
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Table container | Main content area | Responsive table with switch data | ❌ No coverage | 🔴 **Gap**: Need table structure test |
| Table headers | Table head | Name, Type, Model, Management IP, Status, Ports, VLANs, Group, Last Sync, Actions | ❌ No coverage | 🔴 **Gap**: Need table header test |
| Select all checkbox | Table header | Selects/deselects all visible switches | ❌ No coverage | 🔴 **Gap**: Need bulk selection test |
| Switch row data | Table body | Displays switch information correctly | ❌ No coverage | 🔴 **Gap**: Need data display test |
| Switch type indicators | Type column | Leaf, Spine, ToR, Access badges | ❌ No coverage | 🔴 **Gap**: Need type indicator test |
| Status indicators | Status column | Color-coded badges (online/offline/configuring) | ❌ No coverage | 🔴 **Gap**: Need status indicator test |
| Management IP display | Management IP column | Shows switch management interface | ❌ No coverage | 🔴 **Gap**: Need management IP test |
| Port utilization | Ports column | Shows used/total ports with utilization | ❌ No coverage | 🔴 **Gap**: Need port utilization test |
| VLAN assignments | VLANs column | Shows configured VLANs count | ❌ No coverage | 🔴 **Gap**: Need VLAN display test |
| Switch group membership | Group column | Links to associated switch group | ❌ No coverage | 🔴 **Gap**: Need group membership test |

### ✅ Switch Topology View
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Fabric topology diagram | Alternative view | Visual fabric topology with switches | ❌ No coverage | 🔴 **Gap**: Need topology view test |
| Leaf-spine visualization | Topology view | Shows leaf-spine architecture | ❌ No coverage | 🔴 **Gap**: Need leaf-spine display test |
| Inter-switch links | Topology view | Visual representation of switch connections | ❌ No coverage | 🔴 **Gap**: Need inter-switch links test |
| Switch health indicators | Topology view | Color-coded switch status in topology | ❌ No coverage | 🔴 **Gap**: Need topology health test |

## Interactive Elements

### ✅ Filtering and Search
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Switch type filter | Filters section | Dropdown (Leaf, Spine, ToR, Access, All) | ❌ No coverage | 🔴 **Gap**: Need type filter test |
| Status filter | Filters section | Dropdown (Online, Offline, Configuring, All) | ❌ No coverage | 🔴 **Gap**: Need status filter test |
| Fabric filter | Filters section | Dropdown with fabric options | ❌ No coverage | 🔴 **Gap**: Need fabric filter test |
| Switch group filter | Filters section | Dropdown with switch group options | ❌ No coverage | 🔴 **Gap**: Need group filter test |
| Model filter | Filters section | Dropdown with switch model options | ❌ No coverage | 🔴 **Gap**: Need model filter test |
| Port utilization filter | Filters section | Filter by port usage percentage | ❌ No coverage | 🔴 **Gap**: Need utilization filter test |
| Search input | Filters section | Search by name, IP, MAC, model | ❌ No coverage | 🔴 **Gap**: Need search functionality test |
| Advanced filters toggle | Filters section | Expands hardware and configuration filters | ❌ No coverage | 🔴 **Gap**: Need advanced filters test |

### ✅ Bulk Operations
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Bulk configuration push | Table header | Pushes config to selected switches | ❌ No coverage | 🔴 **Gap**: Need bulk config test |
| Bulk reboot button | Table header | Reboots selected switches | ❌ No coverage | 🔴 **Gap**: Need bulk reboot test |
| Bulk group assignment | Table header | Assigns selected switches to group | ❌ No coverage | 🔴 **Gap**: Need bulk group test |
| Bulk VLAN assignment | Table header | Assigns VLANs to selected switches | ❌ No coverage | 🔴 **Gap**: Need bulk VLAN test |
| Refresh button | Table header | Refreshes switch data | ❌ No coverage | 🔴 **Gap**: Need refresh test |
| Export dropdown | Table header | Export to CSV, JSON, YAML | ❌ No coverage | 🔴 **Gap**: Need export functionality test |

### ✅ Add Switch Modal
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Modal container | Overlay | Bootstrap modal with switch configuration form | ❌ No coverage | 🔴 **Gap**: Need modal test |
| Switch type selection | Modal form | Radio buttons for Leaf/Spine/ToR/Access | ❌ No coverage | 🔴 **Gap**: Need type selection test |
| Basic information fields | Modal form | Name, description, fabric assignment | ❌ No coverage | 🔴 **Gap**: Need basic info test |
| Hardware specifications | Modal form | Model, serial number, port count | ❌ No coverage | 🔴 **Gap**: Need hardware config test |
| Management interface | Modal form | Management IP, SNMP community, credentials | ❌ No coverage | 🔴 **Gap**: Need management config test |
| Port configuration | Modal form | Port types, speeds, breakout options | ❌ No coverage | 🔴 **Gap**: Need port config test |
| VLAN configuration | Modal form | Default VLANs, native VLAN settings | ❌ No coverage | 🔴 **Gap**: Need VLAN config test |
| Switch group assignment | Modal form | Select switch groups for membership | ❌ No coverage | 🔴 **Gap**: Need group selection test |
| Form validation | Modal form | Validates required fields and conflicts | ❌ No coverage | 🔴 **Gap**: Need form validation test |

### ✅ Individual Switch Actions
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| View details button | Action column | Opens switch details page | ❌ No coverage | 🔴 **Gap**: Need view details test |
| Edit button | Action column | Opens switch edit modal | ❌ No coverage | 🔴 **Gap**: Need edit functionality test |
| Port configuration | Actions dropdown | Opens port management interface | ❌ No coverage | 🔴 **Gap**: Need port config test |
| VLAN management | Actions dropdown | Opens VLAN configuration interface | ❌ No coverage | 🔴 **Gap**: Need VLAN management test |
| Configuration backup | Actions dropdown | Downloads switch configuration | ❌ No coverage | 🔴 **Gap**: Need config backup test |
| Configuration push | Actions dropdown | Pushes configuration to switch | ❌ No coverage | 🔴 **Gap**: Need config push test |
| Reboot switch | Actions dropdown | Reboots the switch | ❌ No coverage | 🔴 **Gap**: Need reboot action test |
| View topology | Actions dropdown | Shows switch in fabric topology | ❌ No coverage | 🔴 **Gap**: Need topology view test |
| Delete action | Actions dropdown | Confirms and removes switch | ❌ No coverage | 🔴 **Gap**: Need delete action test |

## Visual Design Elements

### ✅ Bootstrap Styling
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Card components | Statistics and content | Bootstrap 5 card styling | ❌ No coverage | 🔴 **Gap**: Need styling consistency test |
| Button styling | All buttons | Bootstrap button classes with appropriate colors | ❌ No coverage | 🔴 **Gap**: Need button styling test |
| Badge styling | Status and type indicators | Bootstrap badges with semantic colors | ❌ No coverage | 🔴 **Gap**: Need badge styling test |
| Table styling | Switch data table | Bootstrap table classes with hover effects | ❌ No coverage | 🔴 **Gap**: Need table styling test |
| Form styling | Modal forms | Bootstrap form controls and validation | ❌ No coverage | 🔴 **Gap**: Need form styling test |

### ✅ Switch-Specific Visual Elements
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Switch type icons | Throughout interface | Distinct icons for leaf/spine/tor/access | ❌ No coverage | 🔴 **Gap**: Need icon consistency test |
| Status color coding | Status indicators | Green (online), red (offline), yellow (configuring) | ❌ No coverage | 🔴 **Gap**: Need color coding test |
| Port utilization bars | Port columns | Visual bars showing port usage percentage | ❌ No coverage | 🔴 **Gap**: Need utilization bars test |
| Fabric topology visualization | Topology view | Interactive fabric diagram | ❌ No coverage | 🔴 **Gap**: Need topology visualization test |

### ✅ Help and Context Information
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Switch types help | Add modal | Explains different switch types and roles | ❌ No coverage | 🔴 **Gap**: Need help content test |
| Port configuration guide | Port config | Guidance on port types and breakouts | ❌ No coverage | 🔴 **Gap**: Need port guidance test |
| VLAN configuration help | VLAN fields | Explains VLAN assignment and trunking | ❌ No coverage | 🔴 **Gap**: Need VLAN help test |
| Fabric topology help | Topology view | Explains fabric architecture and best practices | ❌ No coverage | 🔴 **Gap**: Need topology help test |

## Performance Requirements

### ✅ Page Load Performance
| Requirement | Expected State | Current Test Coverage | Gap Analysis |
|-------------|----------------|---------------------|--------------|
| Initial page load | < 2 seconds | ❌ No coverage | 🔴 **Gap**: Need performance test |
| Switch table rendering | < 1 second for 500 switches | ❌ No coverage | 🔴 **Gap**: Need table performance test |
| Topology view rendering | < 3 seconds for complex fabrics | ❌ No coverage | 🔴 **Gap**: Need topology performance test |
| Filter response time | < 300ms | ❌ No coverage | 🔴 **Gap**: Need filter performance test |

### ✅ Data Accuracy
| Requirement | Expected State | Current Test Coverage | Gap Analysis |
|-------------|----------------|---------------------|--------------|
| Switch metrics accuracy | Real data, not static values | test/web/metrics_validation_test.go:57 | ✅ **Covered** |
| Port status synchronization | Real-time port status updates | ❌ No coverage | 🔴 **Gap**: Need port sync test |
| VLAN configuration accuracy | Shows current VLAN assignments | ❌ No coverage | 🔴 **Gap**: Need VLAN accuracy test |
| Management connectivity | Accurate management interface status | ❌ No coverage | 🔴 **Gap**: Need management accuracy test |

## Error States

### ✅ Empty Data Handling
| Scenario | Expected State | Current Test Coverage | Gap Analysis |
|----------|----------------|---------------------|--------------|
| No switches exist | Shows empty state with add guidance | ❌ No coverage | 🔴 **Gap**: Need empty state test |
| No fabric configured | Appropriate messaging for fabric requirement | ❌ No coverage | 🔴 **Gap**: Need no-fabric state test |
| Filter returns no results | Shows "no results" message | ❌ No coverage | 🔴 **Gap**: Need filter empty state test |

### ✅ Switch Error Handling
| Scenario | Expected State | Current Test Coverage | Gap Analysis |
|----------|----------------|---------------------|--------------|
| Switch offline | Shows offline status with troubleshooting info | ❌ No coverage | 🔴 **Gap**: Need offline state test |
| Management unreachable | Shows management error with connectivity guidance | ❌ No coverage | 🔴 **Gap**: Need management error test |
| Configuration conflicts | Shows config conflict errors and resolution | ❌ No coverage | 🔴 **Gap**: Need config conflict test |
| Port errors | Shows port-specific errors and status | ❌ No coverage | 🔴 **Gap**: Need port error test |
| VLAN conflicts | Shows VLAN configuration conflicts | ❌ No coverage | 🔴 **Gap**: Need VLAN conflict test |

### ✅ API Error Handling
| Scenario | Expected State | Current Test Coverage | Gap Analysis |
|----------|----------------|---------------------|--------------|
| Switch management API errors | Shows user-friendly error messages | ❌ No coverage | 🔴 **Gap**: Need API error handling test |
| Configuration push failures | Handles config deployment errors gracefully | ❌ No coverage | 🔴 **Gap**: Need config push error test |
| SNMP communication failures | Shows SNMP error states and alternatives | ❌ No coverage | 🔴 **Gap**: Need SNMP error test |

## Test Coverage Mapping

### ✅ Existing Test Coverage Summary
| Test File | Coverage Areas | Line Numbers | Notes |
|-----------|---------------|--------------|-------|
| `test/web/metrics_validation_test.go` | Switch statistics | Lines 57-59 | ✅ Basic metrics testing |
| `test/web/sidebar_navigation_test.go` | Navigation badges | Line 28 | ⚠️ Badges show zero issue |

### ✅ Coverage Gaps Requiring New Tests
| Gap Area | Priority | Recommended Test File | Estimated Effort |
|----------|----------|---------------------|------------------|
| Switch table and data display | 🔴 High | `test/web/switch_table_test.go` | 3-4 hours |
| Switch creation and editing | 🔴 High | `test/web/switch_modal_test.go` | 4-5 hours |
| Port configuration management | 🔴 High | `test/web/switch_port_config_test.go` | 4-5 hours |
| VLAN management | 🔴 High | `test/web/switch_vlan_test.go` | 3-4 hours |
| Fabric topology visualization | 🔴 High | `test/web/switch_topology_test.go` | 5-6 hours |
| Configuration management | 🟡 Medium | `test/web/switch_config_test.go` | 3-4 hours |
| Switch filtering and search | 🟡 Medium | `test/web/switch_filtering_test.go` | 2-3 hours |
| Bulk operations | 🟡 Medium | `test/web/switch_bulk_ops_test.go` | 2-3 hours |
| Error state handling | 🟡 Medium | `test/web/switch_error_states_test.go` | 3-4 hours |
| Performance testing | 🟢 Low | `test/web/switch_performance_test.go` | 2-3 hours |

## Coverage Gap Analysis

### ✅ Critical Gaps (Blocking Issues)
1. **Switch table testing**: No validation of switch data display
2. **Modal functionality**: Switch creation/edit modals not tested
3. **Port configuration**: Critical port management not validated
4. **VLAN management**: VLAN configuration functionality not tested
5. **Topology visualization**: Fabric topology display not validated

### ✅ High Priority Gaps
1. **Configuration management**: No testing of switch config operations
2. **Error handling**: No comprehensive error state testing
3. **Visual consistency**: No automated styling validation
4. **Performance**: No automated performance benchmarks

### ✅ Medium Priority Gaps
1. **Filtering functionality**: No testing of switch filters
2. **Bulk operations**: Missing bulk action testing
3. **Management interface**: Limited management connectivity testing
4. **Accessibility**: No accessibility compliance testing

### ✅ Test Development Recommendations
1. **Immediate (Week 1)**: Create switch table and modal tests
2. **Short-term (Week 2-3)**: Add port configuration and VLAN management tests
3. **Medium-term (Month 1)**: Implement topology visualization and bulk operation tests
4. **Long-term (Month 2+)**: Add configuration management and performance tests

## Manual Testing Checklist

### ✅ Quick Validation (5 minutes)
- [ ] Page loads without errors
- [ ] Statistics cards show real data
- [ ] Switch table displays with proper columns
- [ ] Add Switch button opens modal
- [ ] Basic filters work (type, status)
- [ ] Search functionality responds

### ✅ Comprehensive Validation (35 minutes)
- [ ] All navigation elements working
- [ ] All filter combinations work correctly
- [ ] Bulk operations function properly
- [ ] Add Switch modal validates input
- [ ] Individual switch actions work
- [ ] Port configuration interface functional
- [ ] VLAN management working correctly
- [ ] Fabric topology view displays properly
- [ ] Configuration push/backup operations work
- [ ] Error states display appropriately
- [ ] Mobile responsiveness acceptable

---

**Total Elements Documented**: 87  
**Elements with Test Coverage**: 3 (3.4%)  
**Critical Gaps**: 84 (96.6%)  
**Next Action**: Create `test/web/switch_table_test.go` and `test/web/switch_modal_test.go`