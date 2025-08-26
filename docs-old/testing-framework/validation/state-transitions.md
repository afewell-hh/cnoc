# State Transition Validation

## 🎯 Overview
Comprehensive validation specifications for system state changes and the transitions between unconfigured, repository-only, fabric-added, and k8s-cluster states.

**Critical Requirement**: All state transitions must be validated with quantitative evidence  
**Performance Target**: State transitions complete within defined time bounds  
**Validation Method**: Before/after state comparison with evidence collection  

## 🔄 State Transition Map

```mermaid
stateDiagram-v2
    [*] --> Unconfigured
    Unconfigured --> RepositoryOnly : Add Repository
    RepositoryOnly --> FabricAdded : Install Fabric CRDs
    FabricAdded --> K8sCluster : Deploy Cluster
    K8sCluster --> FabricAdded : Remove Cluster
    FabricAdded --> RepositoryOnly : Remove Fabric
    RepositoryOnly --> Unconfigured : Remove All Repos
```

## 📋 Transition Specifications

### Unconfigured → Repository-Only
- **Trigger**: First Git repository addition via GUI
- **Duration**: ≤3 seconds
- **Before State Validation**:
  - All badges show 0
  - All tables empty with "No [resource] configured" messages
  - API `/dashboard/stats` returns all zero counts
  - Dashboard shows welcome/get-started messaging
- **Transition Process**:
  1. Repository form validation and submission
  2. Git URL accessibility verification
  3. Repository cloning/connection establishment
  4. Database record creation
  5. Badge and table updates via WebSocket
- **After State Validation**:
  - Repository badge shows 1+ (incremented)
  - Repository table populated with new entry
  - Connection and server badges may increment (if discovered)
  - API `/dashboard/stats` reflects new repository count
  - Dashboard statistics updated
- **Evidence Required**:
  - Screenshot: before/after badge counts
  - API response: before/after `/dashboard/stats`
  - Form submission: successful repository creation
  - WebSocket events: badge update messages

### Repository-Only → Fabric-Added
- **Trigger**: Fabric CRD installation from repository
- **Duration**: 10-30 seconds (CRD complexity dependent)
- **Before State Validation**:
  - Repository badge shows 3+ (stable)
  - Fabric badge shows 0
  - Fabric table empty
  - Connection/server counts at repository-only levels
- **Transition Process**:
  1. Fabric repository selection
  2. CRD definition parsing and validation
  3. Kubernetes CRD installation
  4. Fabric namespace creation
  5. Fabric resource instantiation
  6. Connection and server discovery from fabric definitions
- **After State Validation**:
  - Fabric badge incremented to 1+
  - Fabric table populated with CRD entries
  - Connection badge increased (fabric connections)
  - Server badge increased (fabric servers)
  - CRD status shows "Running" or "Ready"
- **Evidence Required**:
  - Kubernetes: CRD installation confirmation
  - API response: fabric count and status updates
  - Screenshot: fabric table population
  - Logs: CRD installation success messages

### Fabric-Added → K8s-Cluster  
- **Trigger**: Complete cluster deployment initiation
- **Duration**: 2-5 minutes (resource complexity dependent)
- **Before State Validation**:
  - Fabric CRDs installed but cluster incomplete
  - Some resources in "Pending" state
  - Partial connection/server topology
- **Transition Process**:
  1. Namespace preparation and RBAC setup
  2. Fabric resource deployment (pods, services, configmaps)
  3. Network policy establishment
  4. Service mesh configuration (if applicable)
  5. Health check validation and readiness probes
  6. Complete topology discovery and mapping
- **After State Validation**:
  - All resource status shows "Running"
  - Connection badge at maximum expected count (12+)
  - Server badge at maximum expected count (8+)
  - Cluster health API reports "healthy"
  - Complete network topology visible
- **Evidence Required**:
  - Kubernetes: All pods in Running state
  - API response: cluster health status "healthy"  
  - Screenshot: complete topology visualization
  - Metrics: resource utilization within acceptable ranges

## ✅ Transition Validation Matrix

### Performance Validation
| Transition | Max Duration | Key Metrics |
|------------|--------------|-------------|
| Unconfigured → Repository-Only | 3s | Repository connection time |
| Repository-Only → Fabric-Added | 30s | CRD installation time |
| Fabric-Added → K8s-Cluster | 5min | Cluster deployment time |

### Data Consistency Validation
| Validation Point | Check | Evidence |
|------------------|-------|----------|
| Badge Counts | Match API data | API response + screenshot |
| Table Population | Row count = resource count | DOM count vs API count |
| Status Indicators | Reflect actual state | Kubernetes status + UI status |
| WebSocket Updates | Real-time propagation | Message logs + UI updates |

### Rollback Validation
| Rollback Scenario | Trigger | Expected Result |
|-------------------|---------|-----------------|
| Failed Repository Add | Invalid Git URL | Return to unconfigured, error shown |
| Failed CRD Install | Kubernetes error | Remain repository-only, error logged |
| Failed Cluster Deploy | Resource constraints | Remain fabric-added, partial cleanup |

## 🚨 Transition Error Handling

### Repository Addition Failures
- **Invalid URL**: Form validation prevents submission
- **Authentication Error**: Clear error message, form remains populated
- **Network Timeout**: Retry option available, progress indication
- **Database Error**: Transaction rollback, system state preserved

### Fabric Installation Failures
- **CRD Conflicts**: Clear error about existing CRDs
- **Permission Denied**: RBAC error messaging with resolution steps
- **Resource Limits**: Quota exceeded messaging with suggestions
- **Partial Installation**: Cleanup incomplete resources, rollback state

### Cluster Deployment Failures
- **Resource Constraints**: Clear messaging about insufficient resources
- **Network Issues**: Service mesh or networking error details
- **Dependency Failures**: Identify specific failed components
- **Timeout Issues**: Progress indication and estimated completion time

## 📊 Transition Performance Baselines

### Network Operations
- **Repository Clone**: <10s for typical repositories
- **CRD Installation**: <20s for standard fabric CRDs
- **Pod Startup**: <30s for fabric application pods
- **Service Ready**: <10s for service endpoint availability

### Database Operations
- **Record Creation**: <100ms for repository/fabric records
- **Status Updates**: <50ms for state change persistence
- **Query Performance**: <200ms for dashboard statistics
- **Transaction Commits**: <500ms for complex state changes

### UI Update Performance
- **Badge Updates**: <100ms from WebSocket to display
- **Table Refresh**: <200ms for data population
- **Status Indicators**: <50ms for color/icon changes
- **Form State**: <100ms for validation feedback

## 🔧 Transition Testing Patterns

### Before/After Validation
```typescript
// Capture before state
const beforeState = await captureSystemState(page);

// Trigger transition
await performTransitionAction(page);

// Wait for completion
await waitForTransitionComplete(page, maxDuration);

// Capture after state  
const afterState = await captureSystemState(page);

// Validate transition
validateStateTransition(beforeState, afterState, expectedChanges);
```

### Evidence Collection
```typescript
// Collect transition evidence
const evidence = {
  screenshots: await captureBeforeAfterScreenshots(page),
  apiResponses: await captureAPIChanges(beforeAPI, afterAPI),
  websocketEvents: await captureRealtimeUpdates(wsMessages),
  performanceMetrics: await measureTransitionPerformance(startTime, endTime)
};

// Validate evidence completeness
assert.isComplete(evidence, transitionType);
```

### Error State Testing
```typescript
// Test error handling
await triggerTransitionError(page, errorType);
await expect(page.locator('.error-message')).toBeVisible();
await expect(page.locator('.retry-button')).toBeEnabled();

// Verify state preservation  
const errorState = await captureSystemState(page);
assert.equals(errorState, expectedErrorState);
```

## 🖼️ Visual Transition Evidence

### Screenshot Requirements
- `transition-before-[state].png`: Before state capture
- `transition-after-[state].png`: After state capture  
- `transition-progress-[state].png`: Mid-transition state
- `transition-error-[state].png`: Error state capture

### Annotation Requirements
- Badge count changes highlighted
- New table entries marked
- Status indicator changes emphasized
- Performance metrics overlaid
- Error messages clearly visible

## 🔍 Transition Monitoring

### Real-Time Tracking
- **Progress Indicators**: Visual progress during transitions
- **Status Updates**: Real-time status messaging
- **Error Notifications**: Immediate error feedback
- **Completion Confirmation**: Success messaging with evidence

### Observability
- **Logs**: Structured logging for all transition events
- **Metrics**: Performance metrics for transition duration
- **Traces**: Distributed tracing for complex transitions
- **Alerts**: Automated alerts for transition failures

---
*Auto-generated from test evidence*  
*Last Updated: 2025-08-25*  
*Performance Baselines: Based on FORGE methodology requirements*