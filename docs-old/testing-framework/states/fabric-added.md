# Fabric-Added System State

## 🎯 State Definition  
CNOC system with repositories and fabric CRDs installed but no complete Kubernetes cluster deployment.

**State ID**: `fabric-added`  
**Prerequisites**: Repository-only state → Fabric CRD installation  
**Expected Duration**: 10-30s transition from repository-only  

## 📋 Expected Element States

### Navigation Elements
- **Sidebar**: Visible with all navigation links functional
- **Badge Counts**:
  - `repository-badge`: 3+ (maintained from previous state)
  - `fabric-badge`: 1+ (fabric CRDs now available)
  - `connection-badge`: 8+ (fabric connections available)
  - `server-badge`: 4+ (fabric servers defined)
- **Active States**: Current page properly highlighted

### Page Content
- **Dashboard**: Updated statistics including fabric count
- **Repository Table**: Repositories maintained from previous state
- **Fabric Table**: 
  - Displays installed fabric CRDs
  - Shows fabric names, namespaces, status
  - CRD installation timestamps
- **Connection Table**: Expanded with fabric-defined connections
- **Server Table**: Includes fabric-managed servers
- **Loading States**: Fabric status checks and CRD synchronization

### API Consistency
- **GET /api/v1/dashboard/stats**:
  ```json
  {
    "RepositoryCount": 3,
    "FabricCount": 1,
    "ConnectionCount": 8,
    "ServerCount": 4,
    "LastUpdated": "2025-08-25T02:25:00Z"
  }
  ```
- **GET /api/v1/repositories**: Returns array with 3+ repositories
- **GET /api/v1/fabrics**: Returns array with 1+ fabric CRDs
- **GET /api/v1/connections**: Expanded array with fabric connections
- **WebSocket Updates**: Real-time fabric and CRD status updates

## 🔄 Transition Validation

### From Repository-Only State
- **Trigger**: Fabric CRD installation via repository
- **Before Validation**:
  - Fabric badge shows 0
  - Fabric table empty
  - Connection/server counts lower
- **Transition Process**:
  1. Fabric repository selection
  2. CRD definition parsing
  3. Kubernetes CRD installation
  4. Fabric resource creation
  5. Connection and server discovery
  6. Badge and table updates
- **After Validation**:
  - Fabric badge incremented to 1+
  - Fabric table populated with CRDs
  - Connection/server counts increased
- **Evidence Required**: CRD installation logs, API response changes

### To K8s-Cluster State
- **Trigger**: Full Kubernetes cluster deployment
- **Before Validation**:
  - CRDs available but cluster incomplete
  - Some resources in pending state
- **Transition Requirements**:
  - All fabric CRDs successfully applied
  - Kubernetes namespace created
  - Required cluster resources deployed
- **Duration**: 2-5 minutes for full cluster deployment

## 📊 Performance Baselines

### Page Load Times
- **Dashboard**: <1000ms with fabric data
- **Fabric Page**: <1500ms with CRD listings
- **Individual Fabric**: <1200ms detail view
- **API Responses**: <300ms with fabric data

### CRD Operations
- **Fabric List**: <800ms for 1-2 fabrics
- **CRD Status Check**: <3s per fabric
- **Fabric Installation**: 10-30s depending on complexity
- **WebSocket Updates**: <150ms latency with fabric events

## 🖼️ Visual Evidence

### Required Screenshots
- `fabric-added-dashboard.png`: Dashboard with fabric statistics
- `fabric-added-badges.png`: Navigation badges with fabric count
- `fabric-added-table.png`: Fabric table with CRD listings
- `fabric-added-connections.png`: Expanded connection table

### Annotation Requirements
- Fabric badge count highlighted (1+)
- CRD status indicators visible
- Connection count increase marked
- Server count increase indicated
- API response fabric data overlaid

## ✅ Validation Criteria

### Functional Validation
- [ ] Fabric badge shows correct count (1+)
- [ ] Fabric table displays installed CRDs
- [ ] CRD status indicators functional
- [ ] Connection count increased from repository-only state
- [ ] Server count increased appropriately
- [ ] Fabric installation process works

### API Validation
- [ ] /api/v1/dashboard/stats shows FabricCount: 1+
- [ ] /api/v1/fabrics returns populated array
- [ ] Connection and server counts increased
- [ ] WebSocket provides fabric event updates
- [ ] Response times meet baseline requirements

### Kubernetes Validation
- [ ] CRDs successfully installed in cluster
- [ ] Fabric namespaces created
- [ ] Custom resources can be created
- [ ] RBAC permissions properly configured
- [ ] CRD status reflects actual Kubernetes state

### Visual Validation
- [ ] Fabric data displays properly in tables
- [ ] CRD status colors/icons appropriate
- [ ] Badge counts reflect actual fabric count
- [ ] Connection/server increases visible
- [ ] Loading states during CRD installation

### Performance Validation
- [ ] Fabric list loads within 800ms
- [ ] CRD installation completes within 30s
- [ ] Dashboard updates within 1s of fabric changes
- [ ] WebSocket fabric events within 150ms
- [ ] No memory leaks with fabric data

## 🚨 State-Specific Considerations

### Fabric Management
- **CRD Installation**: Requires Kubernetes cluster access
- **Namespace Management**: Fabric-specific namespaces
- **Resource Dependencies**: CRDs must install in correct order
- **Status Monitoring**: Real-time CRD and resource status

### Data Consistency
- **Badge Synchronization**: Fabric badge matches CRD count
- **Table Accuracy**: Fabric table reflects Kubernetes reality
- **API Alignment**: Dashboard stats match Kubernetes state
- **WebSocket Events**: Fabric changes broadcast immediately

### Kubernetes Integration
- **Cluster Access**: Proper kubeconfig and credentials
- **CRD Lifecycle**: Installation, update, deletion
- **Resource Quotas**: Namespace limits and resource constraints
- **Error Handling**: Failed CRD installation recovery

### Testing Requirements
- Use prestaged fabric CRDs for consistency
- Verify Kubernetes cluster connectivity
- Test CRD installation and removal flows
- Validate error handling for failed installations
- Monitor resource usage during fabric operations

## 🔗 Related States

### Previous: [Repository-Only State](repository-only.md)
- Transition trigger: Fabric CRD installation
- Key differences: Fabric badge incremented, CRDs available

### Next: [K8s-Cluster State](k8s-cluster.md)
- Transition trigger: Full cluster deployment
- Key differences: Complete cluster resources deployed

---
*Auto-generated from test evidence*  
*Last Updated: 2025-08-25*  
*Validation Status: Evidence Collected (2025-08-25 02:31:24)*