# External Systems Audit Checklist

**Page URL**: `/crds/external-systems`  
**Page Purpose**: External system integration management for BGP peers, external networks, and third-party connectivity  
**Last Updated**: 2025-01-22

## Page Overview

The External Systems page manages integration with external networks, BGP peers, and third-party systems. This interface handles external connectivity configuration, BGP session management, route policy configuration, and external network monitoring.

### Key User Workflows
1. View and manage external system integrations
2. Configure BGP peering relationships
3. Monitor external connectivity health
4. Manage route policies and filtering
5. Configure external attachments and routing

## Navigation Elements

### ✅ Sidebar Navigation
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| External Systems nav item | Sidebar VPC API section | Active state, highlighted | test/web/sidebar_navigation_test.go:26 | ✅ **Covered** |
| External Systems badge | Nav item | Shows real external system count | test/web/sidebar_navigation_test.go:46 | ⚠️ **Issue**: Currently shows zero |

### ✅ Breadcrumb Navigation
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Breadcrumb container | Top of page | `Home > CRDs > VPC API > External Systems` | ❌ No coverage | 🔴 **Gap**: Need breadcrumb test |
| Home link | Breadcrumb | Links to `/` | ❌ No coverage | 🔴 **Gap**: Need breadcrumb navigation test |
| CRDs link | Breadcrumb | Links to `/crds` | ❌ No coverage | 🔴 **Gap**: Need breadcrumb navigation test |

### ✅ Page Header
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Page title | Header area | "External Systems" with external network icon | ❌ No coverage | 🔴 **Gap**: Need header validation test |
| Page description | Header area | Descriptive text about external integration | ❌ No coverage | 🔴 **Gap**: Need header content test |
| Add External System button | Header right | Visible, opens external system creation modal | ❌ No coverage | 🔴 **Gap**: Need button interaction test |

## Data Display Elements

### ✅ Statistics Cards (External System Metrics)
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Total External Systems card | Stats row, position 1 | Shows total external system count | test/web/metrics_validation_test.go:71 | ✅ **Covered** |
| Active Connections card | Stats row, position 2 | Shows active external connections | test/web/metrics_validation_test.go:71 | ✅ **Covered** |
| BGP Peers card | Stats row, position 3 | Shows BGP peering sessions | test/web/metrics_validation_test.go:71 | ✅ **Covered** |
| External Attachments card | Stats row, position 4 | Shows external attachments count | test/web/metrics_validation_test.go:71 | ✅ **Covered** |

### ✅ External Systems Data Table
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Table container | Main content area | Responsive table with external system data | ❌ No coverage | 🔴 **Gap**: Need table structure test |
| Table headers | Table head | Name, Type, IP Address, ASN, Status, Peers, Routes, Attachments, Last Sync, Actions | ❌ No coverage | 🔴 **Gap**: Need table header test |
| Select all checkbox | Table header | Selects/deselects all visible external systems | ❌ No coverage | 🔴 **Gap**: Need bulk selection test |
| External system row data | Table body | Displays external system information correctly | ❌ No coverage | 🔴 **Gap**: Need data display test |
| System type indicators | Type column | BGP, Static, OSPF, Direct badges | ❌ No coverage | 🔴 **Gap**: Need type indicator test |
| Status indicators | Status column | Color-coded badges (connected/disconnected/configuring) | ❌ No coverage | 🔴 **Gap**: Need status indicator test |
| IP address display | IP column | Shows external system IP addresses | ❌ No coverage | 🔴 **Gap**: Need IP display test |
| ASN display | ASN column | Shows Autonomous System Number | ❌ No coverage | 🔴 **Gap**: Need ASN display test |
| BGP peer count | Peers column | Shows number of BGP peering sessions | ❌ No coverage | 🔴 **Gap**: Need peer count test |
| Route count | Routes column | Shows learned/advertised route counts | ❌ No coverage | 🔴 **Gap**: Need route count test |
| Attachment count | Attachments column | Links to external attachments | ❌ No coverage | 🔴 **Gap**: Need attachment count test |

### ✅ BGP Session Details
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| BGP session table | Expandable rows | Shows individual BGP sessions | ❌ No coverage | 🔴 **Gap**: Need BGP session test |
| Session status | BGP details | Established/Idle/Active/Connect status | ❌ No coverage | 🔴 **Gap**: Need session status test |
| Route statistics | BGP details | Received/advertised route counts | ❌ No coverage | 🔴 **Gap**: Need route stats test |
| Session uptime | BGP details | Shows BGP session duration | ❌ No coverage | 🔴 **Gap**: Need uptime display test |

## Interactive Elements

### ✅ Filtering and Search
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| System type filter | Filters section | Dropdown (BGP, Static, OSPF, Direct, All) | ❌ No coverage | 🔴 **Gap**: Need type filter test |
| Status filter | Filters section | Dropdown (Connected, Disconnected, Configuring, All) | ❌ No coverage | 🔴 **Gap**: Need status filter test |
| ASN filter | Filters section | Input field for ASN filtering | ❌ No coverage | 🔴 **Gap**: Need ASN filter test |
| Route count filter | Filters section | Filter by number of routes | ❌ No coverage | 🔴 **Gap**: Need route count filter test |
| Fabric filter | Filters section | Dropdown with fabric options | ❌ No coverage | 🔴 **Gap**: Need fabric filter test |
| Search input | Filters section | Search by name, IP, ASN, description | ❌ No coverage | 🔴 **Gap**: Need search functionality test |
| Advanced filters toggle | Filters section | Expands BGP and routing filters | ❌ No coverage | 🔴 **Gap**: Need advanced filters test |

### ✅ Bulk Operations
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Bulk enable button | Table header | Enables selected external systems | ❌ No coverage | 🔴 **Gap**: Need bulk enable test |
| Bulk disable button | Table header | Disables selected external systems | ❌ No coverage | 🔴 **Gap**: Need bulk disable test |
| Bulk route refresh | Table header | Refreshes routes for selected systems | ❌ No coverage | 🔴 **Gap**: Need bulk route refresh test |
| Bulk policy apply | Table header | Applies policies to selected systems | ❌ No coverage | 🔴 **Gap**: Need bulk policy test |
| Refresh button | Table header | Refreshes external system data | ❌ No coverage | 🔴 **Gap**: Need refresh test |
| Export dropdown | Table header | Export to CSV, JSON, YAML | ❌ No coverage | 🔴 **Gap**: Need export functionality test |

### ✅ Add External System Modal
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Modal container | Overlay | Bootstrap modal with external system form | ❌ No coverage | 🔴 **Gap**: Need modal test |
| System type selection | Modal form | Radio buttons for BGP/Static/OSPF/Direct | ❌ No coverage | 🔴 **Gap**: Need type selection test |
| Basic information fields | Modal form | Name, description, fabric assignment | ❌ No coverage | 🔴 **Gap**: Need basic info test |
| Network configuration | Modal form | IP addresses, subnets, gateway settings | ❌ No coverage | 🔴 **Gap**: Need network config test |
| BGP configuration | Modal form | ASN, router ID, BGP parameters | ❌ No coverage | 🔴 **Gap**: Need BGP config test |
| Route policy configuration | Modal form | Import/export policies, filtering rules | ❌ No coverage | 🔴 **Gap**: Need policy config test |
| Authentication settings | Modal form | BGP MD5, OSPF authentication | ❌ No coverage | 🔴 **Gap**: Need auth config test |
| Form validation | Modal form | Validates required fields and conflicts | ❌ No coverage | 🔴 **Gap**: Need form validation test |

### ✅ Individual External System Actions
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| View details button | Action column | Opens external system details page | ❌ No coverage | 🔴 **Gap**: Need view details test |
| Edit button | Action column | Opens external system edit modal | ❌ No coverage | 🔴 **Gap**: Need edit functionality test |
| BGP session management | Actions dropdown | Opens BGP session management interface | ❌ No coverage | 🔴 **Gap**: Need BGP management test |
| Route policy management | Actions dropdown | Opens route policy configuration | ❌ No coverage | 🔴 **Gap**: Need policy management test |
| Connection test | Actions dropdown | Tests connectivity to external system | ❌ No coverage | 🔴 **Gap**: Need connection test |
| Route refresh | Actions dropdown | Forces route table refresh | ❌ No coverage | 🔴 **Gap**: Need route refresh test |
| View attachments | Actions dropdown | Shows external attachments | ❌ No coverage | 🔴 **Gap**: Need attachments view test |
| Delete action | Actions dropdown | Confirms and removes external system | ❌ No coverage | 🔴 **Gap**: Need delete action test |

## Visual Design Elements

### ✅ Bootstrap Styling
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Card components | Statistics and content | Bootstrap 5 card styling | ❌ No coverage | 🔴 **Gap**: Need styling consistency test |
| Button styling | All buttons | Bootstrap button classes with appropriate colors | ❌ No coverage | 🔴 **Gap**: Need button styling test |
| Badge styling | Status and type indicators | Bootstrap badges with semantic colors | ❌ No coverage | 🔴 **Gap**: Need badge styling test |
| Table styling | External system data table | Bootstrap table classes with hover effects | ❌ No coverage | 🔴 **Gap**: Need table styling test |
| Form styling | Modal forms | Bootstrap form controls and validation | ❌ No coverage | 🔴 **Gap**: Need form styling test |

### ✅ External System-Specific Visual Elements
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| System type icons | Throughout interface | Distinct icons for BGP/Static/OSPF/Direct | ❌ No coverage | 🔴 **Gap**: Need icon consistency test |
| Connection status indicators | Status columns | Visual indicators for connectivity state | ❌ No coverage | 🔴 **Gap**: Need connection indicators test |
| BGP session status visualization | BGP details | Visual representation of session states | ❌ No coverage | 🔴 **Gap**: Need BGP visualization test |
| Route count visualization | Route columns | Visual indicators for route volume | ❌ No coverage | 🔴 **Gap**: Need route visualization test |

### ✅ Help and Context Information
| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| External system types help | Add modal | Explains different integration types | ❌ No coverage | 🔴 **Gap**: Need help content test |
| BGP configuration guide | BGP fields | Guidance on BGP setup and best practices | ❌ No coverage | 🔴 **Gap**: Need BGP guidance test |
| Route policy help | Policy fields | Explains route filtering and policies | ❌ No coverage | 🔴 **Gap**: Need policy help test |
| ASN assignment guidance | ASN fields | Guidance on ASN selection and conflicts | ❌ No coverage | 🔴 **Gap**: Need ASN guidance test |

## Performance Requirements

### ✅ Page Load Performance
| Requirement | Expected State | Current Test Coverage | Gap Analysis |
|-------------|----------------|---------------------|--------------|
| Initial page load | < 2 seconds | ❌ No coverage | 🔴 **Gap**: Need performance test |
| External systems table rendering | < 1 second for 200 systems | ❌ No coverage | 🔴 **Gap**: Need table performance test |
| BGP session details loading | < 500ms for session expansion | ❌ No coverage | 🔴 **Gap**: Need BGP details performance test |
| Filter response time | < 300ms | ❌ No coverage | 🔴 **Gap**: Need filter performance test |

### ✅ Data Accuracy
| Requirement | Expected State | Current Test Coverage | Gap Analysis |
|-------------|----------------|---------------------|--------------|
| External system metrics accuracy | Real data, not static values | test/web/metrics_validation_test.go:71 | ✅ **Covered** |
| BGP session status accuracy | Real-time BGP session status | ❌ No coverage | 🔴 **Gap**: Need BGP accuracy test |
| Route count synchronization | Accurate route table counts | ❌ No coverage | 🔴 **Gap**: Need route sync test |
| Connection status accuracy | Real-time connectivity status | ❌ No coverage | 🔴 **Gap**: Need connection accuracy test |

## Error States

### ✅ Empty Data Handling
| Scenario | Expected State | Current Test Coverage | Gap Analysis |
|----------|----------------|---------------------|--------------|
| No external systems exist | Shows empty state with add guidance | ❌ No coverage | 🔴 **Gap**: Need empty state test |
| No BGP peers configured | Appropriate messaging for BGP requirement | ❌ No coverage | 🔴 **Gap**: Need no-BGP state test |
| Filter returns no results | Shows "no results" message | ❌ No coverage | 🔴 **Gap**: Need filter empty state test |

### ✅ External System Error Handling
| Scenario | Expected State | Current Test Coverage | Gap Analysis |
|----------|----------------|---------------------|--------------|
| External system unreachable | Shows unreachable status with troubleshooting | ❌ No coverage | 🔴 **Gap**: Need unreachable state test |
| BGP session down | Shows session down with diagnostic information | ❌ No coverage | 🔴 **Gap**: Need BGP down test |
| Route policy conflicts | Shows policy conflict errors and resolution | ❌ No coverage | 🔴 **Gap**: Need policy conflict test |
| Authentication failures | Shows auth failure status and guidance | ❌ No coverage | 🔴 **Gap**: Need auth failure test |
| ASN conflicts | Shows ASN conflict errors and recommendations | ❌ No coverage | 🔴 **Gap**: Need ASN conflict test |

### ✅ API Error Handling
| Scenario | Expected State | Current Test Coverage | Gap Analysis |
|----------|----------------|---------------------|--------------|
| External system API errors | Shows user-friendly error messages | ❌ No coverage | 🔴 **Gap**: Need API error handling test |
| BGP configuration failures | Handles BGP config errors gracefully | ❌ No coverage | 🔴 **Gap**: Need BGP config error test |
| Route policy application failures | Shows policy application errors | ❌ No coverage | 🔴 **Gap**: Need policy error test |

## Test Coverage Mapping

### ✅ Existing Test Coverage Summary
| Test File | Coverage Areas | Line Numbers | Notes |
|-----------|---------------|--------------|-------|
| `test/web/metrics_validation_test.go` | External system statistics | Lines 71-73 | ✅ Basic metrics testing |
| `test/web/sidebar_navigation_test.go` | Navigation badges | Line 26 | ⚠️ Badges show zero issue |

### ✅ Coverage Gaps Requiring New Tests
| Gap Area | Priority | Recommended Test File | Estimated Effort |
|----------|----------|---------------------|------------------|
| External systems table and data display | 🔴 High | `test/web/external_systems_table_test.go` | 3-4 hours |
| External system creation and editing | 🔴 High | `test/web/external_systems_modal_test.go` | 4-5 hours |
| BGP session management | 🔴 High | `test/web/external_systems_bgp_test.go` | 4-5 hours |
| Route policy configuration | 🔴 High | `test/web/external_systems_policy_test.go` | 3-4 hours |
| External system filtering and search | 🟡 Medium | `test/web/external_systems_filtering_test.go` | 2-3 hours |
| Bulk operations | 🟡 Medium | `test/web/external_systems_bulk_ops_test.go` | 2-3 hours |
| Connection testing | 🟡 Medium | `test/web/external_systems_connectivity_test.go` | 3-4 hours |
| Error state handling | 🟡 Medium | `test/web/external_systems_error_states_test.go` | 3-4 hours |
| Performance testing | 🟢 Low | `test/web/external_systems_performance_test.go` | 2-3 hours |

## Coverage Gap Analysis

### ✅ Critical Gaps (Blocking Issues)
1. **External systems table testing**: No validation of external system data display
2. **Modal functionality**: External system creation/edit modals not tested
3. **BGP session management**: Critical BGP functionality not validated
4. **Route policy configuration**: Policy management not tested

### ✅ High Priority Gaps
1. **Connectivity testing**: No testing of external connectivity validation
2. **Error handling**: No comprehensive error state testing
3. **Visual consistency**: No automated styling validation
4. **Performance**: No automated performance benchmarks

### ✅ Medium Priority Gaps
1. **Filtering functionality**: No testing of external system filters
2. **Bulk operations**: Missing bulk action testing
3. **Route management**: Limited route table testing
4. **Accessibility**: No accessibility compliance testing

### ✅ Test Development Recommendations
1. **Immediate (Week 1)**: Create external systems table and modal tests
2. **Short-term (Week 2-3)**: Add BGP session and route policy tests
3. **Medium-term (Month 1)**: Implement connectivity testing and bulk operation tests
4. **Long-term (Month 2+)**: Add performance and accessibility tests

## Manual Testing Checklist

### ✅ Quick Validation (5 minutes)
- [ ] Page loads without errors
- [ ] Statistics cards show real data
- [ ] External systems table displays with proper columns
- [ ] Add External System button opens modal
- [ ] Basic filters work (type, status)
- [ ] Search functionality responds

### ✅ Comprehensive Validation (30 minutes)
- [ ] All navigation elements working
- [ ] All filter combinations work correctly
- [ ] Bulk operations function properly
- [ ] Add External System modal validates input
- [ ] Individual external system actions work
- [ ] BGP session management functional
- [ ] Route policy configuration working
- [ ] Connection testing operational
- [ ] Error states display appropriately
- [ ] Mobile responsiveness acceptable

---

**Total Elements Documented**: 82  
**Elements with Test Coverage**: 3 (3.7%)  
**Critical Gaps**: 79 (96.3%)  
**Next Action**: Create `test/web/external_systems_table_test.go` and `test/web/external_systems_modal_test.go`