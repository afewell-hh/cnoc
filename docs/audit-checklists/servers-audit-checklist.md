# Servers Page Audit Checklist

## Page Metadata
- **URL**: `/crds/servers`
- **Purpose**: Manage compute servers, BMCs, and endpoint devices connected to the fabric, supporting server hardware monitoring, network interface management, and fabric connectivity
- **Template**: `crds/servers_list.html` with `base_with_sidebar.html` layout
- **Data Sources**: 
  - Primary: Server Handler (`HandleServersList`) from `/internal/web/handlers.go`
  - Statistics: `getComprehensiveStats()` method with server counts and BMC connections
  - Server Data: `Servers []Server` with hardware specifications and network interfaces
  - Fabric Data: Server-fabric association (CRITICAL - servers CANNOT exist without fabrics)
  - Dependencies: **CRITICAL** - Servers must be associated with fabrics (fabric-centric domain model)

## Audit Checklist

| Section | Element/Feature | What to Check | Correct Expected State | Test Coverage | Test File | Notes |
|---------|-----------------|---------------|------------------------|---------------|-----------|-------|
| **Page Structure & Layout** |
| | HTML DOCTYPE | Presence of `<!DOCTYPE html>` | Must be present at start of document | Yes | `/test/web/comprehensive_gui_audit_test.go` | Critical for standards compliance |
| | HTML Completion | Document ends with `</html>` | Must be present at end of document | Yes | `/test/web/comprehensive_gui_audit_test.go` | Ensures complete document structure |
| | Page Title | `<title>` contains "Servers - CNOC" | Should match template definition `{{define "title"}}Servers{{end}}` | Yes | `/internal/web/crd_template_validation_test.go` | SEO and browser tab identification |
| | Meta Charset | UTF-8 charset declaration | Must be `<meta charset="UTF-8">` | Partial | Base template coverage | Character encoding specification |
| | Viewport Meta | Responsive viewport settings | Must include `width=device-width, initial-scale=1.0` | Partial | Base template coverage | Mobile responsiveness |
| | Bootstrap CSS | CDN link for Bootstrap 5.3 | Must load from jsdelivr.net/npm/bootstrap@5.3.0 | No | Not specifically tested | Critical UI framework |
| | Bootstrap Icons | CDN link for Bootstrap Icons | Must load bootstrap-icons@1.11.0 | No | Not specifically tested | Icon library dependency |
| **Navigation & Sidebar** |
| | Sidebar Structure | `<nav class="sidebar">` element present | Must contain sidebar navigation | Yes | `/test/web/sidebar_navigation_test.go` | Primary navigation component |
| | Active Page State | Servers nav link highlighted | Should have `active` class ONLY on servers page | **UNKNOWN** | Needs validation | Navigation state consistency |
| | Server Badge Count | Server count in navigation badge | Should show actual server count from stats (`{{.Stats.ServerCount}}`) | **UNKNOWN** | Needs validation | Shows real server count |
| | Breadcrumb Navigation | Server breadcrumb structure | Should show: Home > CRDs > Wiring API > Servers | Yes | Template structure correct | Four-level navigation hierarchy |
| | Breadcrumb Links | All breadcrumb links functional | Home="/", CRDs="/crds", Wiring API="#" (no link), Servers=active | Partial | Links should be tested | Navigation consistency |
| **Page Header & Actions** |
| | Page Title Display | H1 with server icon | Should show "Network Servers" with bi-server icon | No | Not specifically tested | Page identification |
| | Page Description | Subtitle explanation | "Manage compute servers, BMCs, and endpoint devices connected to the fabric" | No | Not specifically tested | Context for users |
| | Create Server Button | Primary action button | Should trigger modal with data-bs-target="#createServerModal" | No | Not specifically tested | Primary user action |
| | Button Accessibility | Proper ARIA labels | Create button should have accessible labels | No | Not specifically tested | Accessibility compliance |
| **Statistics Cards** |
| | Total Servers Card | Blue primary card | Should display `{{.Stats.ServerCount}}` with server icon | Partial | Template has data binding | Critical metric display |
| | Active Servers Card | Green success card | Should display `{{.Stats.ActiveServerCount}}` with check-circle icon | No | Not specifically tested | Operational status indicator |
| | BMC Connections Card | Yellow warning card | Should display `{{.Stats.BMCConnectionCount}}` with cpu icon | No | Not specifically tested | Hardware management metric |
| | VPC Attachments Card | Blue info card | Should display `{{.Stats.ServerVPCAttachmentCount}}` with link icon | No | Not specifically tested | Network attachment metric |
| | Card Icon Consistency | Bootstrap icon usage | All cards should use consistent bi-* icon classes | No | Not specifically tested | Visual consistency |
| | Card Responsiveness | col-md-3 grid layout | Should stack properly on mobile devices | No | Not specifically tested | Mobile UX |
| | Statistics Accuracy | Real vs demo data | When no fabrics exist, server counts should be 0 (servers require fabrics) | **CRITICAL ISSUE** | Fabric dependency validation | Business rule enforcement |
| **Networking Context Help** |
| | Help Alert Structure | Bootstrap primary alert | Should have collapsible help section with networking info | No | Not specifically tested | User education component |
| | Server Connectivity Overview | Technical explanation | Should explain BMC, Management, Data connection types | No | Not specifically tested | Professional networking context |
| | Connection Types | BMC/Management/Data info | Should detail IPMI/Redfish, OS management, high-speed data interfaces | No | Not specifically tested | Hardware management education |
| | Integration Points | System relationships | Should explain VPC Attachments, Switch Connections, External Systems | No | Not specifically tested | System architecture education |
| **Filters and Search** |
| | Filter Card Structure | Bordered card with header | Should have collapsible filter section | No | Not specifically tested | Advanced user functionality |
| | Fabric Filter Dropdown | Fabric selection filter | Should populate from `{{range .Fabrics}}` with all available fabrics | No | Not specifically tested | Primary filter dependency |
| | Type Filter Options | Server type filtering | Should include Compute, Storage, Network Appliance, Control Plane | No | Not specifically tested | Hardware type filtering |
| | Status Filter Options | Server status filtering | Should include Active, Pending, Error, Maintenance | No | Not specifically tested | Operational filtering |
| | Search Field | Real-time search functionality | Should search Name, IP, MAC with search icon | No | Not specifically tested | User search experience |
| | Clear Filters Button | Reset functionality | Should clear all filters and refresh results | No | Not specifically tested | User control |
| **Server Data Table** |
| | Table Structure | Bootstrap table-responsive | Should handle overflow on mobile with horizontal scroll | No | Not specifically tested | Mobile data display |
| | Table Headers | All required columns | Name, Type, Management IP, BMC Address, Fabric, Status, Connections, VPC Attachments, Last Sync, Actions | Yes | Template has correct headers | Complete data representation |
| | Checkbox Selection | Row selection mechanism | Select-all checkbox should control individual row checkboxes | No | Not specifically tested | Bulk operations prerequisite |
| | Server Name Display | Primary identification | Should show server name with description (if available) as secondary text | Yes | Template has name display logic | Core data validation |
| | Server Type Display | Hardware classification | Should show type badges with icons (compute/storage/network) | Yes | Template has type badges | Hardware type identification |
| | **Bootstrap Type Badge Issue** | **CRITICAL BUG** | **Server.GetTypeBadgeClass() returns Bootstrap 4 classes (badge-primary/badge-success) instead of Bootstrap 5 (bg-primary/bg-success)** | **FAILING** | `/internal/web/handlers.go` lines | **Major styling inconsistency** |
| | Type Icon Consistency | Hardware type icons | Should show bi-cpu for compute, bi-hdd for storage, bi-router for network | Yes | Template has icon logic | Visual hardware identification |
| | Management IP Display | Network configuration | Should show actual IP addresses with code styling or "Not configured" | Yes | Template has IP display logic | Network configuration visibility |
| | BMC Address Display | Hardware management | Should show BMC IP addresses with code styling or "Not configured" | Yes | Template has BMC display logic | Hardware management access |
| | Fabric Information | Parent resource display | Should show FabricID with link to fabric detail | Yes | Template has fabric links | Fabric relationship navigation |
| | Status Indicators | Operational state | Should show status badges (Active=green, Pending=yellow, Error=red) | Yes | Template has status badges | Operational visibility |
| | **Bootstrap Status Badge Issue** | **CRITICAL BUG** | **Server.GetStatusBadgeClass() returns Bootstrap 4 classes (badge-success/badge-danger) instead of Bootstrap 5 (bg-success/bg-danger)** | **FAILING** | `/internal/web/handlers.go` lines | **Major styling inconsistency** |
| | Status Icon Consistency | Visual status indicators | Should show bi-check-circle, bi-clock, bi-exclamation-triangle based on status | Yes | Template has status icons | Quick status assessment |
| | Connection Count | Network connectivity | Should show connection count with "Links" badge | Yes | Template has connection display | Network relationship indicator |
| | VPC Attachment Count | Cloud connectivity | Should show VPC attachment count with "VPCs" badge | Yes | Template has VPC attachment display | Cloud integration indicator |
| | Last Sync Display | GitOps status | Should show human-readable sync time with sync source | Yes | Template has sync time logic | GitOps operational visibility |
| | Actions Column | Row operations | Should provide View, Edit, Validate, Sync, Delete actions | Yes | Template has action buttons | CRUD operations access |
| | Dropdown Actions | Additional operations | Should show Validate, Sync, View Connections, VPC Attachments, Ping Test | Yes | Template has dropdown menu | Extended functionality |
| **Hardware Specifications Data** |
| | CPU Specifications | Hardware details | Should show actual CPU specs when available in server data | **MISSING** | No CPU field in Server struct | Hardware monitoring gap |
| | Memory Capacity | Hardware details | Should show actual memory capacity when available | **MISSING** | No memory field in Server struct | Hardware monitoring gap |
| | Storage Information | Hardware details | Should show storage configuration when available | **MISSING** | No storage field in Server struct | Hardware monitoring gap |
| | Network Interfaces | Network hardware | Should show actual NIC information, speeds, connection status | **MISSING** | No NIC field in Server struct | Network hardware gap |
| | Power Status | Operational state | Should show server power state (on/off) from BMC | **MISSING** | No power status field | Operational monitoring gap |
| | Health Status | Hardware health | Should show hardware health indicators from BMC monitoring | **MISSING** | No health status field | Hardware monitoring gap |
| **Table Data Validation** |
| | Server Count Consistency | Statistics vs table | Statistics cards should match actual table row count | **UNKNOWN** | Needs validation | Data consistency validation |
| | Hardware Data Accuracy | Real hardware specs | Should show actual server hardware specifications when available | **FAILING** | Missing hardware fields | Technical hardware monitoring |
| | Management IP Validation | Network configuration | Management IPs should be valid IP addresses when present | **UNKNOWN** | Needs validation | Network configuration accuracy |
| | BMC Address Validation | Hardware management | BMC addresses should be valid IP addresses when present | **UNKNOWN** | Needs validation | Hardware management accuracy |
| | Fabric Dependency | Business rule | Servers should only exist when associated fabric exists | **CRITICAL** | Business logic validation needed | Domain model integrity |
| | Status Accuracy | Real vs hardcoded | Server status should reflect actual operational state | **UNKNOWN** | Needs validation | Operational accuracy |
| | Connection Count Accuracy | Network relationships | Connection count should match actual server connection resources | **UNKNOWN** | Needs validation | Network relationship accuracy |
| | VPC Attachment Accuracy | Cloud relationships | VPC attachment count should match actual attachment resources | **UNKNOWN** | Needs validation | Cloud relationship accuracy |
| **Interactive Elements** |
| | Row Selection | Checkbox functionality | Individual checkboxes should update select-all state correctly | No | Not specifically tested | Bulk operations prerequisite |
| | Select All Behavior | Master checkbox | Should select/deselect all visible rows (respecting filters) | No | Not specifically tested | Bulk selection behavior |
| | Filter Application | Real-time filtering | Filters should hide/show rows without page reload | No | Not specifically tested | Interactive user experience |
| | Search Functionality | Live search | Search should filter servers by name, IP, MAC without page reload | No | Not specifically tested | Search user experience |
| | Sorting Functionality | Column sorting | Table columns should be sortable (name, type, status, etc.) | No | Not specifically tested | Data organization |
| | Pagination Controls | Large dataset handling | Should handle pagination when server count exceeds page size | No | Not specifically tested | Scalability feature |
| | Action Button States | Context-sensitive UI | Bulk action buttons should enable/disable based on selection | No | Not specifically tested | Dynamic UI feedback |
| **Bulk Operations** |
| | Bulk Validate | Multi-server validation | Should validate selected servers and show results summary | No | Not specifically tested | Operational efficiency |
| | Bulk Sync | Multi-server synchronization | Should sync selected servers to GitOps and show progress | No | Not specifically tested | GitOps bulk operations |
| | Refresh Functionality | Data reload | Should refresh server data from backend services | No | Not specifically tested | Data freshness |
| | Export Options | Data export | Should support CSV, JSON, YAML export of selected servers | No | Not specifically tested | Data portability |
| **Create Server Modal** |
| | Modal Structure | Bootstrap modal dialog | Should use proper modal-lg size with header, body, footer | No | Not specifically tested | User input interface |
| | Fabric Selection | Required field | Should populate fabric dropdown from available fabrics | No | Not specifically tested | Required business dependency |
| | Server Type Selection | Hardware classification | Should provide Compute, Storage, Network Appliance, Control options | Yes | Template has type options | Hardware type configuration |
| | Management IP Validation | Network configuration | Should validate IP address format for management interface | No | Not specifically tested | Network configuration validation |
| | BMC Address Validation | Hardware management | Should validate IP address format for BMC interface | No | Not specifically tested | Hardware management validation |
| | Server Profile Selection | Configuration presets | Should provide Default, High Performance, Storage Optimized profiles | Yes | Template has profile options | Configuration management |
| | Form Validation | Input validation | Should validate required fields before submission | No | Not specifically tested | Data integrity |
| | Creation Success | User feedback | Should show success message and refresh page after creation | No | Not specifically tested | User experience feedback |
| | Error Handling | Failure scenarios | Should handle and display creation errors appropriately | No | Not specifically tested | Error user experience |
| **Server Actions & Operations** |
| | View Server Details | Navigation action | Should navigate to server detail page | No | Not specifically tested | Information access |
| | Edit Server | Modification action | Should navigate to server edit page | No | Not specifically tested | Data modification |
| | Validate Server | Configuration check | Should validate server configuration and show results | No | Not specifically tested | Configuration validation |
| | Sync Server | GitOps operation | Should force sync server to GitOps repository | No | Not specifically tested | GitOps integration |
| | Ping Test | Network connectivity | Should test network connectivity to server | No | Not specifically tested | Network troubleshooting |
| | View Connections | Relationship navigation | Should navigate to connections filtered by server | Yes | Template has connection links | Relationship navigation |
| | View VPC Attachments | Cloud relationship navigation | Should navigate to VPC attachments filtered by server | Yes | Template has VPC links | Cloud relationship navigation |
| | Delete Server | Data removal | Should delete server with confirmation and impact warning | No | Not specifically tested | Data lifecycle management |
| **Empty State Handling** |
| | No Fabrics State | Dependency validation | When no fabrics exist, should show appropriate empty state | **CRITICAL** | Business rule validation needed | Fabric-centric model enforcement |
| | No Servers State | Clean empty display | When no servers exist in fabric, should show meaningful empty state | No | Not specifically tested | User guidance |
| | Filter Empty Results | Search feedback | When filters return no results, should show "no matches" message | No | Not specifically tested | Search experience |
| | Loading States | Async operation feedback | Should show loading indicators during data fetching | No | Not specifically tested | Performance perception |
| **Business Logic Validation** |
| | Fabric-Server Relationship | Domain model integrity | Servers MUST be associated with fabrics, cannot exist independently | **CRITICAL** | Domain validation needed | Core business rule |
| | Server Type Validation | Hardware classification | Server types should be validated against supported hardware types | **UNKNOWN** | Needs validation | Hardware type enforcement |
| | IP Address Uniqueness | Network constraints | Management and BMC IPs should be unique within fabric scope | **UNKNOWN** | Needs validation | Network configuration constraints |
| | Status Propagation | Operational accuracy | Server status should reflect actual hardware and network state | **UNKNOWN** | Needs validation | Operational reliability |
| | Hardware Specification Validation | Technical constraints | Hardware specs should be validated against realistic limits | **MISSING** | No hardware fields | Hardware monitoring integrity |
| | BMC Connectivity | Hardware management | BMC addresses should be reachable for management operations | **UNKNOWN** | Needs validation | Hardware management reliability |
| **JavaScript Functionality** |
| | Server List JavaScript | Core functionality | All server list functions should work (filter, search, create, etc.) | Partial | Basic template structure | Core page functionality |
| | Real-time Updates | Dynamic content | Server counts and status should update without page refresh | No | Not specifically tested | Live operational data |
| | Error Handling | Graceful degradation | JavaScript errors should not break basic page functionality | No | Not specifically tested | Robustness |
| | Form Interactions | Modal functionality | Create server modal should handle all form interactions properly | No | Not specifically tested | User input handling |
| | Navigation Updates | Page state | Navigation should update correctly when viewing server details | No | Not specifically tested | Navigation consistency |
| **Performance & Accessibility** |
| | Page Load Performance | Initial render time | Page should load critical content within acceptable time | No | Not specifically tested | Performance requirement |
| | Table Performance | Large dataset handling | Should handle 100+ servers without performance degradation | No | Not specifically tested | Scalability requirement |
| | Keyboard Navigation | Accessibility compliance | All interactive elements should be keyboard accessible | No | Not specifically tested | Accessibility requirement |
| | Screen Reader Support | ARIA labels | Should provide proper ARIA labels for screen reader users | No | Not specifically tested | Accessibility compliance |
| | Color Contrast | Visual accessibility | Should meet WCAG contrast requirements for all text | No | Not specifically tested | Visual accessibility |

## Critical Issues Identified

### High Priority (Blocking)
1. **Bootstrap Class Inconsistency**: Server.GetTypeBadgeClass() and GetStatusBadgeClass() return Bootstrap 4 classes (badge-primary, badge-success) instead of Bootstrap 5 classes (bg-primary, bg-success) - This is a KNOWN ISSUE affecting styling
2. **Missing Hardware Specification Fields**: Server struct lacks CPU, Memory, Storage, Network Interface fields for proper hardware monitoring
3. **Fabric Dependency Violation**: Servers may display when no fabrics exist, violating fabric-centric domain model
4. **Statistics Accuracy**: Server count statistics accuracy not validated against actual server data

### Medium Priority (UX Issues)
1. **Missing Hardware Data Integration**: No actual hardware specifications displayed (CPU, memory, storage, NICs)
2. **Power/Health Status Missing**: No server power state or hardware health indicators from BMC
3. **Filter Functionality**: Advanced filters and search functionality not validated
4. **Bulk Operations**: No validation of bulk validate/sync functionality
5. **Modal Form Validation**: Create server modal form validation not tested

### Low Priority (Enhancement)
1. **Performance Testing**: No testing of table performance with large server datasets
2. **Accessibility Testing**: Missing ARIA labels and keyboard navigation testing
3. **Mobile Responsiveness**: Limited testing of mobile layout adaptation
4. **Hardware Monitoring Integration**: No BMC integration for real hardware status

## Test Coverage Analysis

### Existing Test Coverage
- **Basic Server Structure**: `/internal/web/crd_template_validation_test.go` tests basic Server struct
- **Template Data Population**: Basic server list data population testing
- **Badge Method Testing**: Tests for GetTypeBadgeClass() and GetStatusBadgeClass() methods
- **Page Title Testing**: Server page title validation exists

### Major Test Coverage Gaps
- **Bootstrap Class Validation**: No tests verify Bootstrap 5 class usage vs Bootstrap 4
- **Hardware Specification Testing**: No tests for CPU, memory, storage, NIC data display
- **Fabric Dependency Validation**: No tests enforce server-fabric business relationship
- **Real Hardware Data Integration**: No tests verify server data includes actual hardware specs
- **Interactive Features**: No testing of filters, search, bulk operations, modal forms
- **BMC Integration**: No testing of BMC connectivity, power status, health monitoring
- **Business Logic**: No validation of IP uniqueness, hardware constraints, operational status
- **Error Scenarios**: No testing of service failures, invalid data, edge cases
- **Performance**: No testing of large dataset handling or response times

## Recommended Audit Actions

### Immediate (Fix Blocking Issues)
1. **Fix Bootstrap Class Inconsistency**: Update Server.GetTypeBadgeClass() and GetStatusBadgeClass() to return Bootstrap 5 classes (bg-primary, bg-success, etc.)
2. **Add Hardware Specification Fields**: Extend Server struct with CPU, Memory, Storage, NetworkInterfaces fields
3. **Implement Fabric Dependency Validation**: Ensure servers page shows empty state when no fabrics exist
4. **Validate Statistics Calculation**: Server counts should be derived from actual fabric-server associations

### Short Term (Improve Functionality)
1. **Add Hardware Data Display**: Show actual server hardware specifications in table and detail views
2. **Implement BMC Integration**: Add power status and health monitoring from BMC interfaces
3. **Test Filter Functionality**: Validate all filter options work correctly with real server data
4. **Validate Bulk Operations**: Test bulk validate/sync operations with proper error handling
5. **Test Modal Form**: Validate create server modal with comprehensive form validation

### Long Term (Enhance Experience)
1. **Performance Testing**: Validate table performance with 100+ servers
2. **Accessibility Compliance**: Add ARIA labels and keyboard navigation support
3. **Mobile Optimization**: Test and optimize mobile responsive behavior
4. **Hardware Monitoring**: Integrate real-time hardware monitoring and alerting
5. **Professional Features**: Add advanced server management, inventory tracking, and hardware lifecycle management

## Business Rule Validation Requirements

### Critical Domain Rules
1. **Servers cannot exist without fabrics** - This is fundamental to the fabric-centric domain model
2. **Management IP addresses must be unique within fabric scope** - Network configuration requirement
3. **BMC addresses must be unique and reachable** - Hardware management requirement
4. **Server status must reflect actual hardware and network state** - Operational accuracy requirement
5. **Server types must align with supported hardware classifications** - Hardware management requirement

### Hardware Monitoring Requirements
1. **CPU specifications should be displayed when available** - Hardware inventory requirement
2. **Memory capacity should be monitored and displayed** - Resource management requirement
3. **Storage configuration should be tracked** - Capacity planning requirement
4. **Network interface status should be monitored** - Network troubleshooting requirement
5. **Power status should be available from BMC** - Operational management requirement
6. **Hardware health should be monitored via BMC** - Preventive maintenance requirement

### Test Priority Matrix
- **P0 (Critical)**: Bootstrap class fixes, fabric dependency, hardware field additions, statistics consistency
- **P1 (High)**: Hardware data integration, BMC integration, filter functionality, bulk operations
- **P2 (Medium)**: Performance, accessibility, mobile responsiveness, error handling
- **P3 (Low)**: Advanced features, hardware monitoring, lifecycle management, professional tools

## Known Bootstrap Issues to Validate

### Confirmed Bootstrap 4 vs 5 Class Issues
1. **Server Type Badges**: GetTypeBadgeClass() returns "badge-primary", "badge-success", "badge-info" (should be "bg-primary", "bg-success", "bg-info")
2. **Server Status Badges**: GetStatusBadgeClass() returns "badge-success", "badge-danger", "badge-warning" (should be "bg-success", "bg-danger", "bg-warning")
3. **Consistency Check**: All other CRD pages may have similar Bootstrap 4 class issues that need validation

### Impact Assessment
- **Visual Impact**: Badges may not display correctly or have incorrect styling
- **Consistency Impact**: Inconsistent styling across server types and statuses
- **User Experience**: Professional appearance degraded by styling inconsistencies
- **Maintenance Impact**: Mixed Bootstrap versions create technical debt