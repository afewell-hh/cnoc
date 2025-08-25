#!/bin/bash
# setup-state.sh - Initialize CNOC to specific system state
# FORGE Evidence Collection: State-based testing automation

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
STATE="${1:-}"
LOG_FILE="$PROJECT_ROOT/state-setup-${STATE}-$(date +%Y%m%d-%H%M%S).log"

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

log() {
    echo -e "${BLUE}[$(date +'%Y-%m-%d %H:%M:%S')]${NC} $1" | tee -a "$LOG_FILE"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1" | tee -a "$LOG_FILE"
}

success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1" | tee -a "$LOG_FILE"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1" | tee -a "$LOG_FILE"
}

# Validate input
if [ -z "$STATE" ]; then
    error "Usage: $0 <state>"
    error "Available states: unconfigured, repository-only, fabric-added, k8s-cluster"
    exit 1
fi

# Initialize log file
echo "CNOC State Setup Log - $STATE - $(date)" > "$LOG_FILE"

log "Starting CNOC state initialization: $STATE"

# Reset system to clean state
reset_system() {
    log "Resetting system to clean state..."
    
    # Stop any running CNOC server instances
    pkill -f "cnoc-server" || true
    sleep 2
    
    # Clean database if available
    if command -v psql &> /dev/null && pg_isready -h "${POSTGRES_HOST:-localhost}" -p "${POSTGRES_PORT:-5432}" -U "${POSTGRES_USER:-cnoc}" -d "${POSTGRES_DB:-cnoc_test}" &>/dev/null; then
        log "Cleaning database..."
        PGPASSWORD="${POSTGRES_PASSWORD:-cnoc_test_password}" psql \
            -h "${POSTGRES_HOST:-localhost}" \
            -p "${POSTGRES_PORT:-5432}" \
            -U "${POSTGRES_USER:-cnoc}" \
            -d "${POSTGRES_DB:-cnoc_test}" \
            -c "DROP SCHEMA IF EXISTS public CASCADE; CREATE SCHEMA public;" || warn "Database reset failed"
    fi
    
    # Clean state directories
    rm -rf "$PROJECT_ROOT/gitops-state" || true
    rm -rf "$PROJECT_ROOT/fabric-state" || true  
    rm -rf "$PROJECT_ROOT/k8s-state" || true
    
    # Clean previous evidence
    find "$PROJECT_ROOT/evidence" -name "*-$(date +%Y%m%d)*" -type f -delete 2>/dev/null || true
    
    success "System reset completed"
}

# Add repository to system
add_repository() {
    local repo_name="$1"
    local repo_path="$PROJECT_ROOT/test/prestaged/$repo_name"
    
    log "Adding repository: $repo_name"
    
    if [ ! -d "$repo_path" ]; then
        error "Repository $repo_name not found in prestaged repositories"
        return 1
    fi
    
    # Create gitops state directory
    mkdir -p "$PROJECT_ROOT/gitops-state"
    
    # Simulate repository addition
    cat > "$PROJECT_ROOT/gitops-state/$repo_name.json" << EOF
{
  "name": "$repo_name",
  "path": "$repo_path",
  "url": "file://$repo_path",
  "status": "connected",
  "last_sync": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "commit_count": $(cd "$repo_path" && git rev-list --count HEAD 2>/dev/null || echo "0"),
  "branches": $(cd "$repo_path" && git branch -r 2>/dev/null | wc -l || echo "1")
}
EOF
    
    # Add to database if available
    if command -v psql &> /dev/null && pg_isready -h "${POSTGRES_HOST:-localhost}" -p "${POSTGRES_PORT:-5432}" -U "${POSTGRES_USER:-cnoc}" -d "${POSTGRES_DB:-cnoc_test}" &>/dev/null; then
        PGPASSWORD="${POSTGRES_PASSWORD:-cnoc_test_password}" psql \
            -h "${POSTGRES_HOST:-localhost}" \
            -p "${POSTGRES_PORT:-5432}" \
            -U "${POSTGRES_USER:-cnoc}" \
            -d "${POSTGRES_DB:-cnoc_test}" \
            -c "CREATE TABLE IF NOT EXISTS repositories (id SERIAL PRIMARY KEY, name TEXT UNIQUE, url TEXT, status TEXT, created_at TIMESTAMP DEFAULT NOW());" || true
        
        PGPASSWORD="${POSTGRES_PASSWORD:-cnoc_test_password}" psql \
            -h "${POSTGRES_HOST:-localhost}" \
            -p "${POSTGRES_PORT:-5432}" \
            -U "${POSTGRES_USER:-cnoc}" \
            -d "${POSTGRES_DB:-cnoc_test}" \
            -c "INSERT INTO repositories (name, url, status) VALUES ('$repo_name', 'file://$repo_path', 'connected') ON CONFLICT (name) DO UPDATE SET status = 'connected';" || warn "Database repository insertion failed"
    fi
    
    success "Repository $repo_name added successfully"
}

# Add fabric to system
add_fabric() {
    local fabric_name="$1"
    local fabric_path="$2"
    
    log "Adding fabric: $fabric_name at $fabric_path"
    
    # Create fabric state directory
    mkdir -p "$PROJECT_ROOT/fabric-state"
    
    # Generate fabric configuration
    cat > "$PROJECT_ROOT/fabric-state/$fabric_name.yaml" << EOF
apiVersion: fabric.hedgehog.com/v1alpha1
kind: Fabric
metadata:
  name: $fabric_name
  namespace: hedgehog-fabric
spec:
  description: "Test fabric for state-based testing"
  switches:
    count: 4
    type: "VS1000"
  servers:
    count: 8
    type: "compute"
  connections:
    leaf_spine_links: 12
    server_links: 16
status:
  phase: "Ready"
  conditions:
    - type: "Ready"
      status: "True"
      lastTransitionTime: "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
EOF
    
    # Create fabric metadata
    cat > "$PROJECT_ROOT/fabric-state/$fabric_name-metadata.json" << EOF
{
  "name": "$fabric_name",
  "path": "$fabric_path",
  "created_at": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "status": "active",
  "switch_count": 4,
  "server_count": 8,
  "connection_count": 28,
  "vpc_count": 3,
  "external_count": 2
}
EOF
    
    # Add to database if available
    if command -v psql &> /dev/null && pg_isready -h "${POSTGRES_HOST:-localhost}" -p "${POSTGRES_PORT:-5432}" -U "${POSTGRES_USER:-cnoc}" -d "${POSTGRES_DB:-cnoc_test}" &>/dev/null; then
        PGPASSWORD="${POSTGRES_PASSWORD:-cnoc_test_password}" psql \
            -h "${POSTGRES_HOST:-localhost}" \
            -p "${POSTGRES_PORT:-5432}" \
            -U "${POSTGRES_USER:-cnoc}" \
            -d "${POSTGRES_DB:-cnoc_test}" \
            -c "CREATE TABLE IF NOT EXISTS fabrics (id SERIAL PRIMARY KEY, name TEXT UNIQUE, path TEXT, status TEXT, switch_count INT, server_count INT, created_at TIMESTAMP DEFAULT NOW());" || true
        
        PGPASSWORD="${POSTGRES_PASSWORD:-cnoc_test_password}" psql \
            -h "${POSTGRES_HOST:-localhost}" \
            -p "${POSTGRES_PORT:-5432}" \
            -U "${POSTGRES_USER:-cnoc}" \
            -d "${POSTGRES_DB:-cnoc_test}" \
            -c "INSERT INTO fabrics (name, path, status, switch_count, server_count) VALUES ('$fabric_name', '$fabric_path', 'active', 4, 8) ON CONFLICT (name) DO UPDATE SET status = 'active';" || warn "Database fabric insertion failed"
    fi
    
    success "Fabric $fabric_name added successfully"
}

# Configure Kubernetes cluster
configure_k8s() {
    local cluster_name="$1"
    
    log "Configuring Kubernetes cluster: $cluster_name"
    
    # Create k8s state directory
    mkdir -p "$PROJECT_ROOT/k8s-state"
    
    # Generate cluster configuration
    cat > "$PROJECT_ROOT/k8s-state/$cluster_name.yaml" << EOF
apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://test-cluster.example.com:6443
    certificate-authority-data: LS0tLS1CRUdJTi... # Mock certificate
  name: $cluster_name
contexts:
- context:
    cluster: $cluster_name
    user: $cluster_name-admin
  name: $cluster_name
current-context: $cluster_name
users:
- name: $cluster_name-admin
  user:
    client-certificate-data: LS0tLS1CRUdJTi... # Mock certificate
    client-key-data: LS0tLS1CRUdJTi... # Mock key
EOF
    
    # Create cluster metadata
    cat > "$PROJECT_ROOT/k8s-state/$cluster_name-metadata.json" << EOF
{
  "name": "$cluster_name",
  "status": "ready",
  "version": "v1.28.0",
  "node_count": 3,
  "namespace_count": 8,
  "pod_count": 45,
  "service_count": 12,
  "deployment_count": 18,
  "created_at": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "last_seen": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
}
EOF
    
    # Add ArgoCD application simulation
    cat > "$PROJECT_ROOT/k8s-state/argocd-apps.json" << EOF
{
  "applications": [
    {
      "name": "hedgehog-fabric",
      "namespace": "argocd",
      "status": "Synced",
      "health": "Healthy",
      "sync_revision": "$(cd "$PROJECT_ROOT/test/prestaged/gitops-test-k8s-cluster" 2>/dev/null && git rev-parse HEAD || echo 'mock-revision')",
      "last_sync": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    }
  ]
}
EOF
    
    success "Kubernetes cluster $cluster_name configured successfully"
}

# Generate state evidence
generate_state_evidence() {
    local state="$1"
    local evidence_file="$PROJECT_ROOT/evidence/state-${state}-$(date +%Y%m%d-%H%M%S).json"
    
    log "Generating state evidence: $evidence_file"
    
    # Base evidence structure
    cat > "$evidence_file" << EOF
{
  "state": "$state",
  "timestamp": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "setup_duration_ms": $(( ($(date +%s%N) - $(date +%s%N --date="$(head -1 "$LOG_FILE" | grep -oE '[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}')")) / 1000000 )),
  "repositories": {
    "count": $(find "$PROJECT_ROOT/gitops-state" -name "*.json" 2>/dev/null | wc -l),
    "files": $(find "$PROJECT_ROOT/gitops-state" -name "*.json" -exec basename {} \; 2>/dev/null | tr '\n' ',' | sed 's/,$//')
  },
  "fabrics": {
    "count": $(find "$PROJECT_ROOT/fabric-state" -name "*.yaml" 2>/dev/null | wc -l),
    "files": $(find "$PROJECT_ROOT/fabric-state" -name "*.yaml" -exec basename {} \; 2>/dev/null | tr '\n' ',' | sed 's/,$//')
  },
  "k8s_clusters": {
    "count": $(find "$PROJECT_ROOT/k8s-state" -name "*-metadata.json" 2>/dev/null | wc -l),
    "files": $(find "$PROJECT_ROOT/k8s-state" -name "*-metadata.json" -exec basename {} \; 2>/dev/null | tr '\n' ',' | sed 's/,$//')
  },
  "expected_outcomes": {
EOF

    # Add state-specific expected outcomes
    case $state in
        "unconfigured")
            cat >> "$evidence_file" << EOF
    "dashboard_stats": {
      "fabric_count": 0,
      "repository_count": 0,
      "crd_count": 0,
      "in_sync_count": 0
    },
    "navigation_badges": {
      "all_zero": true,
      "loading_states": false
    }
EOF
            ;;
        "repository-only")
            cat >> "$evidence_file" << EOF
    "dashboard_stats": {
      "fabric_count": 0,
      "repository_count": 1,
      "crd_count": 0,
      "in_sync_count": 0
    },
    "navigation_badges": {
      "repository_badge": "1",
      "other_badges": "0"
    }
EOF
            ;;
        "fabric-added")
            cat >> "$evidence_file" << EOF
    "dashboard_stats": {
      "fabric_count": 1,
      "repository_count": 1,
      "crd_count": 33,
      "in_sync_count": 33
    },
    "navigation_badges": {
      "fabric_badge": "1",
      "repository_badge": "1",
      "crd_badges": "> 0"
    }
EOF
            ;;
        "k8s-cluster")
            cat >> "$evidence_file" << EOF
    "dashboard_stats": {
      "fabric_count": 1,
      "repository_count": 1,
      "crd_count": 33,
      "in_sync_count": 33,
      "k8s_nodes": 3,
      "k8s_pods": 45
    },
    "navigation_badges": {
      "all_populated": true,
      "real_time_updates": true
    }
EOF
            ;;
    esac
    
    cat >> "$evidence_file" << EOF
  },
  "validation_checkpoints": [
    "system_reset_completed",
    "state_initialization_completed",
    "evidence_collection_completed"
  ]
}
EOF
    
    success "State evidence generated: $evidence_file"
}

# State-specific setup functions
setup_unconfigured_state() {
    log "Setting up unconfigured state..."
    reset_system
    success "Unconfigured state setup completed"
}

setup_repository_only_state() {
    log "Setting up repository-only state..."
    reset_system
    add_repository "gitops-test-repository-only"
    success "Repository-only state setup completed"
}

setup_fabric_added_state() {
    log "Setting up fabric-added state..."
    reset_system
    add_repository "gitops-test-fabric-added"
    add_fabric "test-fabric" "gitops/hedgehog/fabric-1"
    success "Fabric-added state setup completed"
}

setup_k8s_cluster_state() {
    log "Setting up k8s-cluster state..."
    reset_system
    add_repository "gitops-test-k8s-cluster"
    add_fabric "test-fabric" "gitops/hedgehog/fabric-1"
    configure_k8s "test-cluster"
    success "K8s-cluster state setup completed"
}

# Main execution
main() {
    log "CNOC State Setup - $STATE"
    log "========================="
    
    case $STATE in
        "unconfigured")
            setup_unconfigured_state
            ;;
        "repository-only")
            setup_repository_only_state
            ;;
        "fabric-added")
            setup_fabric_added_state
            ;;
        "k8s-cluster")
            setup_k8s_cluster_state
            ;;
        *)
            error "Unknown state: $STATE"
            error "Available states: unconfigured, repository-only, fabric-added, k8s-cluster"
            exit 1
            ;;
    esac
    
    generate_state_evidence "$STATE"
    
    log "========================="
    success "State setup completed: $STATE"
    log "Evidence file: $PROJECT_ROOT/evidence/state-${STATE}-$(date +%Y%m%d-%H%M%S).json"
    log "Setup log: $LOG_FILE"
    
    log "Next steps:"
    log "  1. Start CNOC server: ./cnoc-server --config=test-config.yaml"
    log "  2. Run E2E tests: cd test/e2e/typescript && npx playwright test --grep '@$STATE'"
    log "  3. Collect evidence: ./scripts/collect-evidence.sh $STATE"
}

# Run main function
main "$@"