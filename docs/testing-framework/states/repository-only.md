# Repository-Only System State

## 🎯 State Definition
CNOC system with Git repositories configured but no fabric CRDs or Kubernetes clusters deployed.

**State ID**: `repository-only`  
**Prerequisites**: Unconfigured state → Repository addition  
**Expected Duration**: 3s transition from unconfigured  

## 📋 Expected Element States

### Navigation Elements
- **Sidebar**: Visible with all navigation links functional
- **Badge Counts**:
  - `repository-badge`: 3+ (typical test configuration)
  - `fabric-badge`: 0 (no CRDs installed yet)
  - `connection-badge`: 5+ (connections defined)
  - `server-badge`: 2+ (servers configured)
- **Active States**: Current page properly highlighted

### Page Content
- **Dashboard**: Statistics summary with repository count
- **Repository Table**: 
  - Displays configured repositories with status
  - Shows repository names, URLs, authentication types
  - Status indicators (connected, pending, error)
- **Fabric Table**: Empty state "No fabrics configured"
- **Connection Table**: Active connections listed
- **Loading States**: Repository status checks may show spinners

### API Consistency
- **GET /api/v1/dashboard/stats**:
  ```json
  {
    "RepositoryCount": 3,
    "FabricCount": 0,
    "ConnectionCount": 5,
    "ServerCount": 2,
    "LastUpdated": "2025-08-25T02:20:00Z"
  }
  ```
- **GET /api/v1/repositories**: Returns array with 3+ repositories
- **GET /api/v1/fabrics**: Returns `[]` (empty - no CRDs)
- **WebSocket Updates**: Real-time repository status updates

## 🔄 Transition Validation

### From Unconfigured State
- **Trigger**: Git repository addition via GUI
- **Before Validation**:
  - Repository badge shows 0
  - Repository table empty
  - Dashboard shows "Get Started"
- **Transition Process**:
  1. Repository form completion
  2. URL validation and authentication
  3. Repository cloning/connection
  4. Database record creation
  5. UI and badge updates
- **After Validation**:
  - Repository badge incremented
  - Repository appears in table
  - Dashboard shows updated statistics
- **Evidence Required**: Form submission, API response, UI update

### To Fabric-Added State
- **Trigger**: Fabric CRD installation
- **Before Validation**:
  - Fabric badge shows 0
  - Fabric table empty
  - No Kubernetes resources
- **Transition Requirements**:
  - Repository with fabric definitions available
  - Kubernetes cluster accessible
  - Proper authentication configured
- **Duration**: 10-30s depending on CRD complexity

## 📊 Performance Baselines

### Page Load Times
- **Dashboard**: <900ms with repository data
- **Repository Page**: <1200ms with table data
- **Individual Repository**: <800ms detail view
- **API Responses**: <200ms with data

### Data Loading
- **Repository List**: <500ms for 3 repositories
- **Repository Status Check**: <2s per repository
- **Form Submission**: <1s repository addition
- **WebSocket Updates**: <100ms latency

## 🖼️ Visual Evidence

### Required Screenshots
- `repository-only-dashboard.png`: Dashboard with repository statistics
- `repository-only-badges.png`: Navigation badges with counts
- `repository-only-table.png`: Repository table populated
- `repository-only-fabric-empty.png`: Empty fabric state maintained

### Annotation Requirements
- Repository badge count highlighted
- Table row count visible
- Repository status indicators marked
- API response data overlaid

## ✅ Validation Criteria

### Functional Validation
- [ ] Repository badge shows correct count (3+)
- [ ] Repository table displays all configured repositories
- [ ] Repository status indicators work correctly
- [ ] Fabric table remains empty (0 count)
- [ ] Add repository functionality works

### API Validation
- [ ] /api/v1/dashboard/stats shows correct RepositoryCount
- [ ] /api/v1/repositories returns populated array
- [ ] /api/v1/fabrics still returns empty array
- [ ] WebSocket provides real-time updates
- [ ] Response times meet baseline requirements

### Visual Validation
- [ ] Repository data displays properly in tables
- [ ] Badge counts match actual data counts
- [ ] Empty fabric state messaging consistent
- [ ] Repository status icons/colors appropriate
- [ ] Responsive design maintained

### Performance Validation
- [ ] Repository list loads within 500ms
- [ ] Dashboard statistics update within 1s
- [ ] Form submissions complete within 1s
- [ ] WebSocket updates within 100ms latency
- [ ] No memory leaks with data present

## 🚨 State-Specific Considerations

### Repository Management
- **Authentication**: SSH keys, tokens, username/password
- **Status Tracking**: Connected, pending, error, unknown
- **URL Validation**: Git URL format and accessibility
- **Cloning Process**: May take several seconds

### Data Consistency
- **Badge Synchronization**: Must match actual repository count
- **Table Updates**: Real-time status changes reflected
- **API Alignment**: Dashboard stats match individual endpoints
- **WebSocket Events**: Repository changes broadcast immediately

### Testing Requirements
- Use prestaged test repositories for consistency
- Verify authentication methods work correctly
- Test repository addition and removal flows
- Validate error handling for invalid repositories

## 🔗 Related States

### Previous: [Unconfigured State](unconfigured.md)
- Transition trigger: First repository addition
- Key differences: Badge counts, populated tables

### Next: [Fabric-Added State](fabric-added.md)  
- Transition trigger: Fabric CRD installation
- Key differences: Fabric badge incremented, CRDs available

---
*Auto-generated from test evidence*  
*Last Updated: 2025-08-25*  
*Validation Status: Evidence Collected (2025-08-25 02:31:24)*