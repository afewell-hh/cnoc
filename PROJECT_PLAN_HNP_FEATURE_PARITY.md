# 🎯 CNOC HNP Feature Parity Implementation - Phase 1 Domain Foundation

## 📋 **Project Overview**

**Objective**: Implement complete HNP (Hedgehog NetBox Plugin) equivalent functionality in CNOC (Cloud NetOps Command) to achieve feature parity while maintaining clean Go architecture and domain-driven design principles.

**Current Status**: 
- ✅ Repository cleaned and organized (189 files archived)
- ✅ CNOC application running with basic health endpoints
- ✅ Domain models for Fabric and CRD partially implemented
- ⚠️ **Needs**: Complete API implementation, Web UI, and GitOps integration

## 🏗️ **Architecture Analysis - Current vs Target**

### **Current CNOC State (Implemented)**
- ✅ Basic Go application structure with domain-driven design
- ✅ Fabric domain model with status enums (planned/active/maintenance/retired)
- ✅ CRD domain model supporting 12 HNP types (VPC, External, Connection, Switch, etc.)
- ✅ Connection and Sync status tracking
- ✅ Basic health endpoint at http://localhost:8080/health
- ✅ Test infrastructure with FORGE validation patterns

### **HNP Features Requiring Implementation**
Based on analysis of the roadmap documents and HNP prototype:

**1. Fabric Management (Missing APIs & UI)**
- Create/Read/Update/Delete operations for fabrics
- Connection testing to Kubernetes clusters
- Sync operation triggering
- Status monitoring dashboard

**2. CRD Management (Missing Complete Implementation)**
- Full CRUD operations for all 12 CRD types
- CRD list views with pagination
- CRD detail views with YAML display
- Bulk operations interface

**3. GitOps Integration (Not Implemented)**
- Git repository management
- Bidirectional synchronization
- YAML parsing and validation
- Drift detection and reporting

**4. Web User Interface (Basic Structure Only)**
- Overview dashboard with statistics
- Fabric management interface
- CRD management interface (12 types)
- GitOps operations interface

## 📋 **Implementation Plan - 4 Week Sprint**

### **Week 1: Domain Models and Data Layer** ⚡ **IMMEDIATE NEXT TASKS**

#### **Day 1-2: Complete Domain Models**
```go
// Priority 1: Complete Fabric domain model
type Fabric struct {
    ID               string          `json:"id" db:"id"`
    Name             string          `json:"name" db:"name"`
    Description      string          `json:"description" db:"description"`
    Status           FabricStatus    `json:"status" db:"status"`
    ConnectionStatus ConnectionStatus `json:"connection_status" db:"connection_status"`
    SyncStatus       SyncStatus      `json:"sync_status" db:"sync_status"`
    KubernetesServer string          `json:"kubernetes_server" db:"kubernetes_server"`
    GitRepository    string          `json:"git_repository" db:"git_repository"`
    GitOpsDirectory  string          `json:"gitops_directory" db:"gitops_directory"`
    Created          time.Time       `json:"created" db:"created"`
    LastModified     time.Time       `json:"last_modified" db:"last_modified"`
}
```

**Tasks**:
- [ ] **Priority 1**: Complete Fabric struct implementation in `/internal/domain/fabric.go`
- [ ] **Priority 1**: Add database operations (Create, Read, Update, Delete)
- [ ] **Priority 1**: Implement Fabric repository interface
- [ ] **Priority 2**: Complete CRDResource model with all 12 types
- [ ] **Priority 2**: Add CRD repository operations

#### **Day 3-4: Database Schema Implementation**
**Tasks**:
- [ ] **Priority 1**: Create PostgreSQL migration for fabric table
- [ ] **Priority 1**: Create PostgreSQL migration for crd_resources table
- [ ] **Priority 2**: Add proper indexing for performance
- [ ] **Priority 2**: Implement foreign key relationships
- [ ] **Priority 3**: Add database connection pooling optimization

#### **Day 5-7: Domain Services**
**Tasks**:
- [ ] **Priority 1**: Implement FabricService with business logic
- [ ] **Priority 1**: Implement CRDService with validation
- [ ] **Priority 2**: Add domain event handling
- [ ] **Priority 3**: Implement caching layer

### **Week 2: API Layer Implementation**

#### **REST API Endpoints (HNP Equivalent)**
```bash
# Fabric Management API
GET    /api/fabrics              # Fabric list with pagination
POST   /api/fabrics              # Create new fabric
GET    /api/fabrics/{id}         # Fabric detail view
PUT    /api/fabrics/{id}         # Update fabric
DELETE /api/fabrics/{id}         # Delete fabric
POST   /api/fabrics/{id}/sync    # Trigger GitOps sync
POST   /api/fabrics/{id}/test    # Test Kubernetes connection

# CRD Management API (12 types)
GET    /api/crds/{type}          # CRD list by type (vpc, external, connection, etc.)
POST   /api/crds/{type}          # Create CRD
GET    /api/crds/{type}/{id}     # CRD detail view
PUT    /api/crds/{type}/{id}     # Update CRD
DELETE /api/crds/{type}/{id}     # Delete CRD

# GitOps Operations API
GET    /api/gitops/repositories  # Git repository management
POST   /api/gitops/sync          # Trigger sync operation
GET    /api/gitops/status        # Sync status monitoring
```

**Tasks**:
- [ ] **Priority 1**: Implement Fabric API handlers
- [ ] **Priority 1**: Add input validation and error handling
- [ ] **Priority 2**: Implement CRD API handlers for all 12 types
- [ ] **Priority 2**: Add API middleware (logging, auth, CORS)
- [ ] **Priority 3**: Implement GitOps API endpoints

### **Week 3: Web UI Implementation**

#### **GUI Components (HNP Equivalent)**
**Tasks**:
- [ ] **Priority 1**: Overview dashboard with fabric statistics
- [ ] **Priority 1**: Fabric list view with pagination (25 items)
- [ ] **Priority 1**: Fabric detail view with connection testing
- [ ] **Priority 2**: Fabric create/edit forms with validation
- [ ] **Priority 2**: CRD list views for all 12 types
- [ ] **Priority 2**: CRD detail views with YAML display
- [ ] **Priority 3**: CRD create/edit forms
- [ ] **Priority 3**: GitOps management interface

### **Week 4: GitOps Integration & Final Testing**

#### **GitOps Features (HNP Equivalent)**
**Tasks**:
- [ ] **Priority 1**: Git repository connection and authentication
- [ ] **Priority 1**: YAML file parsing and CRD synchronization
- [ ] **Priority 2**: Bidirectional sync (K8s → Database → Git)
- [ ] **Priority 2**: Configuration drift detection
- [ ] **Priority 3**: Automated conflict resolution
- [ ] **Priority 3**: Comprehensive integration testing

## 🎯 **Feature Parity Matrix**

| HNP Feature | CNOC Status | Implementation | Priority |
|-------------|-------------|----------------|----------|
| **Fabric Management** | | | |
| Fabric CRUD operations | 🔶 Partial | Domain model exists, need API | P1 |
| Connection testing | ❌ Missing | Kubernetes connectivity check | P1 |
| Sync operations | ❌ Missing | GitOps integration | P2 |
| Status monitoring | 🔶 Partial | Basic status, need dashboard | P1 |
| **CRD Management** | | | |
| 12 CRD types support | 🔶 Partial | Domain model exists, need API | P1 |
| CRD CRUD operations | ❌ Missing | REST API endpoints | P1 |
| List/detail views | ❌ Missing | Web UI components | P2 |
| YAML editing | ❌ Missing | Web forms + validation | P3 |
| **GitOps Operations** | | | |
| Git repository model | ❌ Missing | Repository domain model | P2 |
| Sync operations | ❌ Missing | YAML parsing + K8s client | P2 |
| Drift detection | ❌ Missing | Configuration comparison | P3 |
| **User Interface** | | | |
| Overview dashboard | 🔶 Basic | Statistics + navigation | P1 |
| Fabric management UI | ❌ Missing | Complete CRUD interface | P1 |
| CRD management UI | ❌ Missing | 12 type interfaces | P2 |
| GitOps UI | ❌ Missing | Repository + sync interface | P3 |

## 🚀 **Immediate Next Steps (Start Today)**

### **Step 1: Complete Domain Foundation** (Today - Tomorrow)
1. **Complete Fabric domain model** in `/internal/domain/fabric.go`
2. **Add database operations** for Fabric CRUD
3. **Create PostgreSQL migrations** for fabric and crd_resources tables
4. **Validate domain model design** with existing test infrastructure

### **Step 2: API Foundation** (Day 3-4)
1. **Implement Fabric REST API** endpoints
2. **Add API routing** and middleware
3. **Test API functionality** with curl/Postman
4. **Validate API design** against HNP equivalent

### **Step 3: GUI Foundation** (Day 5-7)
1. **Extend existing dashboard** with fabric management
2. **Add fabric list view** with basic CRUD operations
3. **Implement fabric detail view** with status display
4. **Test GUI functionality** in browser

## 🎯 **Success Criteria**

**Phase 1 Complete When**:
- [ ] All Fabric operations working (create, read, update, delete, test connection)
- [ ] Basic CRD operations implemented for all 12 types
- [ ] Web UI allows fabric management equivalent to HNP prototype
- [ ] Database schema supports all domain models
- [ ] API endpoints provide complete fabric and basic CRD functionality

**Quality Gates**:
- [ ] FORGE validation patterns maintained throughout
- [ ] Domain-driven design principles preserved
- [ ] Test coverage >80% for all new code
- [ ] API response times <200ms
- [ ] GUI loads and operates without errors

## 🔧 **Technical Details**

### **Database Schema Required**
```sql
-- Priority 1: Fabric table
CREATE TABLE fabrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'planned',
    connection_status VARCHAR(20) NOT NULL DEFAULT 'unknown',
    sync_status VARCHAR(20) NOT NULL DEFAULT 'never_synced',
    kubernetes_server TEXT,
    git_repository TEXT,
    gitops_directory TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Priority 2: CRD resources table
CREATE TABLE crd_resources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    fabric_id UUID REFERENCES fabrics(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    kind VARCHAR(100) NOT NULL,
    api_version VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL, -- 12 CRD types
    spec JSONB,
    status JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    last_synced_at TIMESTAMP
);
```

### **Go Application Structure**
```
internal/
├── domain/
│   ├── fabric.go              # ✅ Partial - needs completion
│   ├── crd.go                 # ✅ Partial - needs completion  
│   └── gitops/
│       └── git_repository.go  # ❌ Needs implementation
├── api/
│   └── rest/
│       ├── fabric_handler.go  # ❌ Needs implementation
│       └── crd_handler.go     # ❌ Needs implementation
├── services/
│   ├── fabric_service.go      # ❌ Needs implementation
│   └── crd_service.go         # ❌ Needs implementation
└── infrastructure/
    ├── database/
    │   ├── fabric_repo.go     # ❌ Needs implementation
    │   └── crd_repo.go        # ❌ Needs implementation
    └── kubernetes/
        └── k8s_client.go      # 🔶 Partial - needs fabric integration
```

## 📊 **Expected Deliverables**

### **Week 1 Deliverables**
- [ ] Complete Fabric domain model with all status enums
- [ ] PostgreSQL schema with migrations
- [ ] Fabric repository with CRUD operations
- [ ] CRD repository with basic operations
- [ ] Domain services with business logic

### **Week 2 Deliverables**
- [ ] Complete Fabric REST API (7 endpoints)
- [ ] Basic CRD REST API (5 endpoints per type)
- [ ] API middleware and error handling
- [ ] Postman collection for testing
- [ ] API documentation

### **Week 3 Deliverables**
- [ ] Extended CNOC dashboard with fabric statistics
- [ ] Fabric management interface (list, detail, create, edit)
- [ ] Basic CRD browsing interface
- [ ] Navigation between all views
- [ ] UI testing and validation

### **Week 4 Deliverables**
- [ ] GitOps service implementation
- [ ] Git repository connection testing
- [ ] Basic synchronization functionality
- [ ] Integration testing suite
- [ ] Performance validation

## 🎪 **Agent Coordination Strategy**

This implementation will use **Symphony-Level Agent Coordination** with:

- **testing-validation-engineer**: Pre-implementation test creation and validation
- **implementation-specialist**: Core Go development with domain-driven patterns
- **api-design-specialist**: REST API design and OpenAPI specification
- **frontend-developer**: Web UI components and user experience
- **database-architect**: PostgreSQL schema design and optimization
- **gitops-specialist**: Git integration and synchronization logic

All coordination follows **FORGE methodology** with evidence-based validation at each milestone.

## 🔗 **GitHub Repository Setup**

To track this project properly, consider setting up a GitHub repository:

```bash
# Create new repository on GitHub (via web interface or gh cli)
gh repo create cnoc --public --description "Cloud NetOps Command - HNP Feature Parity Implementation"

# Connect local repository
git remote add origin https://github.com/YOUR_USERNAME/cnoc.git
git branch -M main
git push -u origin main

# Create GitHub issue from this plan
gh issue create --title "CNOC HNP Feature Parity Implementation - Phase 1 Domain Foundation" --body-file PROJECT_PLAN_HNP_FEATURE_PARITY.md
```

---

**Ready to begin Phase 1 implementation. Next visible change: Complete fabric management functionality (approximately 3-4 days).**

**This plan provides the complete path from current CNOC state to full HNP feature parity, ensuring systematic implementation while maintaining architectural quality.**