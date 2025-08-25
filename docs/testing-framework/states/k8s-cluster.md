# K8s-Cluster System State

## 🎯 State Definition
Complete CNOC system with repositories, fabric CRDs, and fully deployed Kubernetes cluster infrastructure.

**State ID**: `k8s-cluster`  
**Prerequisites**: Fabric-added state → Full cluster deployment  
**Expected Duration**: 2-5 minutes transition from fabric-added  

## 📋 Expected Element States

### Navigation Elements
- **Sidebar**: Visible with all navigation links functional
- **Badge Counts**:
  - `repository-badge`: 3+ (maintained from previous states)
  - `fabric-badge`: 1+ (CRDs fully deployed)
  - `connection-badge`: 12+ (all fabric connections active)
  - `server-badge`: 8+ (full server topology)
- **Active States**: Current page properly highlighted

### Page Content
- **Dashboard**: Complete infrastructure overview with all metrics
- **Repository Table**: All repositories with deployment status
- **Fabric Table**: 
  - CRDs with "Running" status
  - All fabric resources successfully deployed
  - Namespace and resource utilization metrics
- **Connection Table**: Complete network topology mapped
- **Server Table**: Full server inventory with health status
- **Loading States**: Minimal - cluster in steady state

### API Consistency
- **GET /api/v1/dashboard/stats**:
  ```json
  {
    "RepositoryCount": 3,
    "FabricCount": 1,
    "ConnectionCount": 12,
    "ServerCount": 8,
    "ClusterHealth": "healthy",
    "DeployedPods": 15,
    "RunningServices": 5,
    "LastUpdated": "2025-08-25T02:30:00Z"
  }
  ```
- **GET /api/v1/repositories**: All repositories show "deployed" status
- **GET /api/v1/fabrics**: All fabrics show "running" status
- **GET /api/v1/cluster/health**: Returns healthy cluster metrics
- **WebSocket Updates**: Real-time cluster health and resource updates

## 🔄 Transition Validation

### From Fabric-Added State
- **Trigger**: Complete cluster deployment initiation
- **Before Validation**:
  - CRDs installed but resources pending
  - Partial cluster deployment
  - Some connections/servers not fully configured
- **Transition Process**:
  1. Namespace preparation and RBAC setup
  2. Fabric resource deployment (pods, services, configmaps)
  3. Network policy and connection establishment
  4. Server role assignment and configuration
  5. Health checks and readiness validation
  6. Full topology discovery and mapping
- **After Validation**:
  - All badges show maximum expected counts
  - All resources in "running" state
  - Complete network topology visible
  - Cluster health reports "healthy"
- **Evidence Required**: Deployment logs, resource status, health metrics

### State Maintenance
- **Ongoing Monitoring**: Continuous health checks
- **Auto-scaling**: Resource adjustment based on load
- **Update Management**: Rolling updates without service disruption
- **Backup Operations**: Regular state persistence

## 📊 Performance Baselines

### Page Load Times
- **Dashboard**: <1200ms with full cluster data
- **Cluster Overview**: <2000ms with topology mapping
- **Individual Resource**: <1000ms detail views
- **API Responses**: <400ms with full dataset

### Cluster Operations
- **Resource List**: <1000ms for complete inventory
- **Health Check**: <500ms cluster-wide status
- **Deployment Status**: <2s for multi-resource status
- **WebSocket Updates**: <200ms latency with cluster events

### Resource Utilization
- **CPU Usage**: <60% average across nodes
- **Memory Usage**: <70% average across nodes
- **Network Latency**: <10ms intra-cluster communication
- **Storage I/O**: <100ms average response time

## 🖼️ Visual Evidence

### Required Screenshots
- `k8s-cluster-dashboard.png`: Complete dashboard with all metrics
- `k8s-cluster-badges.png`: Navigation badges at maximum counts
- `k8s-cluster-topology.png`: Network topology visualization
- `k8s-cluster-health.png`: Cluster health status overview

### Annotation Requirements
- All badge counts highlighted (final state)
- Resource status indicators (all green/running)
- Network topology connections mapped
- Performance metrics overlaid
- Cluster health status prominently marked

## ✅ Validation Criteria

### Functional Validation
- [ ] All navigation badges show expected counts
- [ ] All tables populated with running resources
- [ ] Cluster health status shows "healthy"
- [ ] Network topology completely mapped
- [ ] All server roles properly assigned
- [ ] Resource scaling operations functional

### API Validation
- [ ] /api/v1/dashboard/stats shows complete metrics
- [ ] All resource endpoints return populated arrays
- [ ] /api/v1/cluster/health reports healthy status
- [ ] WebSocket provides real-time cluster events
- [ ] Response times meet baseline requirements

### Kubernetes Validation
- [ ] All CRDs successfully deployed and running
- [ ] All namespaces created and configured
- [ ] All pods in Running state
- [ ] All services accessible and responding
- [ ] Network policies properly enforced
- [ ] RBAC permissions correctly configured

### Performance Validation
- [ ] Dashboard loads within 1200ms with full data
- [ ] Cluster operations complete within baselines
- [ ] Resource utilization within acceptable ranges
- [ ] Network latency under 10ms intra-cluster
- [ ] No memory leaks under steady-state load

### Integration Validation
- [ ] GitOps deployment pipeline functional
- [ ] ArgoCD applications synced and healthy
- [ ] Prometheus monitoring collecting metrics
- [ ] Grafana dashboards displaying data
- [ ] cert-manager certificates valid

## 🚨 State-Specific Considerations

### Cluster Management
- **Resource Lifecycle**: Pods, services, configmaps, secrets
- **Network Configuration**: Service mesh, ingress, egress policies
- **Security**: RBAC, network policies, pod security standards
- **Monitoring**: Comprehensive observability stack

### Operational Excellence
- **High Availability**: Multi-replica deployments
- **Disaster Recovery**: Backup and restore procedures
- **Capacity Planning**: Resource usage trending
- **Performance Optimization**: Resource tuning

### Testing Requirements
- Use prestaged cluster configuration for consistency
- Verify all cluster components healthy before testing
- Test complete deployment and rollback flows
- Validate monitoring and alerting systems
- Perform load testing under realistic conditions

### Troubleshooting
- **Pod Issues**: Check logs, events, resource limits
- **Network Problems**: Validate services, endpoints, policies
- **Performance Degradation**: Review metrics, resource usage
- **Deployment Failures**: Check GitOps sync status

## 🔗 Integration Points

### External Systems
- **Git Repositories**: Source of truth for configurations
- **Container Registry**: Image storage and distribution
- **Monitoring Stack**: Prometheus, Grafana, AlertManager
- **Service Mesh**: Istio or similar for advanced networking

### CNOC Components
- **CLI Tools**: cnocfab for cluster operations
- **Web Interface**: Real-time cluster visibility
- **API Gateway**: Unified access to cluster resources
- **WebSocket Events**: Live cluster event streaming

## 🔗 Related States

### Previous: [Fabric-Added State](fabric-added.md)
- Transition trigger: Full cluster deployment
- Key differences: All resources running, complete topology

### Rollback: Any Previous State
- Trigger: Cluster teardown or failure recovery
- Process: Graceful resource cleanup and state restoration

---
*Auto-generated from test evidence*  
*Last Updated: 2025-08-25*  
*Validation Status: Evidence Collected (2025-08-25 02:31:24)*