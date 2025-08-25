#!/bin/bash

# FORGE TDD GREEN PHASE: Prestaged Repository Creation Script
# This script creates the 4 required prestaged repositories for state-based testing
# 
# Repository Requirements:
# 1. gitops-test-unconfigured: Empty repository (README only)  
# 2. gitops-test-repository-only: Basic repository structure
# 3. gitops-test-fabric-added: Complete CRD structure (51 files)
# 4. gitops-test-k8s-cluster: CRDs + Kubernetes manifests

set -euo pipefail

# Constants from test requirements
REPO_PREFIX="gitops-test"
GITHUB_ORG="afewell-hh"
FGD_PATH="gitops/hedgehog/fabric-1"

# CRD counts (must match test expectations exactly)
CONNECTIONS_COUNT=27
SERVERS_COUNT=11
SWITCHES_COUNT=7
VPCS_COUNT=2
SWITCHGROUPS_COUNT=3
TESTS_COUNT=1
TOTAL_CRD_COUNT=51

# Working directory
WORK_DIR="/tmp/prestaged-repos-creation"
rm -rf "$WORK_DIR"
mkdir -p "$WORK_DIR"

log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*"
}

error() {
    echo "[ERROR] $*" >&2
    exit 1
}

check_requirements() {
    log "Checking requirements..."
    
    if ! command -v gh &> /dev/null; then
        error "GitHub CLI (gh) is required but not installed"
    fi
    
    if ! gh auth status &> /dev/null; then
        error "GitHub CLI not authenticated. Please run 'gh auth login'"
    fi
    
    if ! command -v git &> /dev/null; then
        error "Git is required but not installed"
    fi
    
    log "Requirements check passed"
}

create_crd_file() {
    local crd_type="$1"
    local api_version="$2" 
    local kind="$3"
    local name="$4"
    local file_path="$5"
    
    cat > "$file_path" << EOF
apiVersion: $api_version
kind: $kind
metadata:
  name: $name
  namespace: default
  labels:
    fabric.githedgehog.com/fabric: fabric-1
    test.githedgehog.com/generated: "true"
spec:
  # Generated test CRD for state-based testing
  # This file contains valid Kubernetes YAML structure
  # for deterministic CNOC GUI validation
  description: "Test $kind for $name"
  enabled: true
  configuration:
    type: "$crd_type"
    priority: 100
EOF
}

generate_crd_files() {
    local base_dir="$1"
    local crd_dir="$base_dir/$FGD_PATH"
    
    log "Generating CRD files in $crd_dir"
    
    # Create connections (27 files)
    mkdir -p "$crd_dir/connections"
    for i in $(seq 1 $CONNECTIONS_COUNT); do
        local name="fabric-connection-$(printf "%02d" $i)"
        create_crd_file "connection" "wiring.githedgehog.com/v1alpha2" "Connection" "$name" "$crd_dir/connections/$name.yaml"
    done
    
    # Create servers (11 files)
    mkdir -p "$crd_dir/servers"
    for i in $(seq 1 $SERVERS_COUNT); do
        local name="server-$(printf "%02d" $i)"
        create_crd_file "server" "wiring.githedgehog.com/v1alpha2" "Server" "$name" "$crd_dir/servers/$name.yaml"
    done
    
    # Create switches (7 files)
    mkdir -p "$crd_dir/switches"
    for i in $(seq 1 $SWITCHES_COUNT); do
        local name="switch-$(printf "%02d" $i)"
        create_crd_file "switch" "wiring.githedgehog.com/v1alpha2" "Switch" "$name" "$crd_dir/switches/$name.yaml"
    done
    
    # Create VPCs (2 files)
    mkdir -p "$crd_dir/vpcs"
    for i in $(seq 1 $VPCS_COUNT); do
        local name="vpc-$(printf "%02d" $i)"
        create_crd_file "vpc" "vpc.githedgehog.com/v1alpha2" "VPC" "$name" "$crd_dir/vpcs/$name.yaml"
    done
    
    # Create switch-groups (3 files)
    mkdir -p "$crd_dir/switch-groups"
    for i in $(seq 1 $SWITCHGROUPS_COUNT); do
        local name="switch-group-$(printf "%02d" $i)"
        create_crd_file "switchgroup" "wiring.githedgehog.com/v1alpha2" "SwitchGroup" "$name" "$crd_dir/switch-groups/$name.yaml"
    done
    
    # Create test (1 file)
    mkdir -p "$crd_dir/test"
    create_crd_file "test" "test.githedgehog.com/v1alpha2" "Test" "fabric-test-01" "$crd_dir/test/fabric-test-01.yaml"
    
    # Validate file count
    local actual_count=$(find "$crd_dir" -name "*.yaml" | wc -l)
    if [ "$actual_count" -ne "$TOTAL_CRD_COUNT" ]; then
        error "CRD file count mismatch: expected $TOTAL_CRD_COUNT, got $actual_count"
    fi
    
    log "Generated $actual_count CRD files successfully"
}

create_repository() {
    local repo_name="$1"
    local repo_state="$2"
    local description="$3"
    
    local repo_dir="$WORK_DIR/$repo_name"
    
    log "Creating repository: $repo_name (state: $repo_state)"
    
    # Create local directory
    mkdir -p "$repo_dir"
    cd "$repo_dir"
    
    # Initialize git repository
    git init
    git config user.name "FORGE TDD Automation"
    git config user.email "forge-tdd@cnoc.test"
    
    # Create base README
    cat > README.md << EOF
# $repo_name

**FORGE TDD Repository**: State-based testing configuration for CNOC GUI validation

**Repository State**: \`$repo_state\`
**Purpose**: $description
**Created**: $(date -u '+%Y-%m-%d %H:%M:%S UTC')

## Repository Structure

This repository is part of the CNOC prestaged repository system designed for deterministic state-based testing. It represents the **$repo_state** state in the repository state machine.

### Test Usage

This repository is used by CNOC GUI tests to validate:
- Repository import functionality
- CRD parsing and counting
- Fabric creation workflows  
- State transition validation
- UI component rendering with known data

### Integration

Import this repository into CNOC via:
1. Navigate to /repositories in CNOC GUI
2. Add repository with URL: https://github.com/$GITHUB_ORG/$repo_name.git
3. Configure authentication as needed
4. Verify import success and expected CRD counts

---
**Generated by FORGE TDD automation for deterministic testing**
EOF

    # Create repository-specific structure
    case "$repo_state" in
        "unconfigured")
            # Only README.md - no additional structure
            log "Created unconfigured repository structure"
            ;;
            
        "repository-only")
            # Create directory structure with .gitkeep files
            mkdir -p "$FGD_PATH"
            find "$FGD_PATH" -type d -exec touch {}/.gitkeep \;
            log "Created repository-only structure with directories"
            ;;
            
        "fabric-added")
            # Create complete CRD structure
            generate_crd_files "$repo_dir"
            log "Created fabric-added structure with $TOTAL_CRD_COUNT CRD files"
            ;;
            
        "k8s-cluster")
            # Create CRD structure + Kubernetes manifests
            generate_crd_files "$repo_dir"
            
            # Add Kubernetes cluster configuration
            mkdir -p kubernetes
            
            cat > kubernetes/cluster-config.yaml << EOF
apiVersion: v1
kind: ConfigMap
metadata:
  name: hedgehog-cluster-config
  namespace: hedgehog-system
data:
  cluster.yaml: |
    name: fabric-1-cluster
    domain: hedgehog.local
    fabric: fabric-1
    kubernetesVersion: v1.28.0
EOF

            cat > kubernetes/deployment.yaml << EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: hedgehog-controller
  namespace: hedgehog-system
spec:
  replicas: 1
  selector:
    matchLabels:
      app: hedgehog-controller
  template:
    metadata:
      labels:
        app: hedgehog-controller
    spec:
      containers:
      - name: controller
        image: hedgehog/controller:latest
        ports:
        - containerPort: 8080
EOF

            cat > kubernetes/services.yaml << EOF
apiVersion: v1
kind: Service
metadata:
  name: hedgehog-controller-service
  namespace: hedgehog-system
spec:
  selector:
    app: hedgehog-controller
  ports:
  - port: 80
    targetPort: 8080
  type: ClusterIP
EOF
            
            log "Created k8s-cluster structure with CRDs and Kubernetes manifests"
            ;;
            
        *)
            error "Unknown repository state: $repo_state"
            ;;
    esac
    
    # Add all files to git
    git add .
    git commit -m "FORGE TDD: Initial $repo_state repository setup

Created prestaged repository for state-based testing with structure:
- State: $repo_state  
- CRD Files: $(find . -name "*.yaml" -path "./$FGD_PATH/*" 2>/dev/null | wc -l || echo 0)
- Purpose: $description

This repository enables deterministic CNOC GUI validation by providing 
known, controlled data states for comprehensive testing.

🤖 Generated with FORGE TDD automation"

    # Create GitHub repository
    log "Creating GitHub repository: $GITHUB_ORG/$repo_name"
    gh repo create "$GITHUB_ORG/$repo_name" --public --description "$description" || true
    
    # Add remote and push
    git remote add origin "https://github.com/$GITHUB_ORG/$repo_name.git" || true
    git branch -M main
    git push -u origin main --force
    
    log "✅ Repository $repo_name created and pushed successfully"
    
    cd "$WORK_DIR"
}

validate_repositories() {
    log "Validating created repositories..."
    
    local repositories=(
        "$REPO_PREFIX-unconfigured:unconfigured:0"
        "$REPO_PREFIX-repository-only:repository-only:0"  
        "$REPO_PREFIX-fabric-added:fabric-added:$TOTAL_CRD_COUNT"
        "$REPO_PREFIX-k8s-cluster:k8s-cluster:$TOTAL_CRD_COUNT"
    )
    
    for repo_info in "${repositories[@]}"; do
        IFS=':' read -r repo_name repo_state expected_crds <<< "$repo_info"
        
        log "Validating $repo_name..."
        
        # Check if repository is accessible
        if ! gh repo view "$GITHUB_ORG/$repo_name" &> /dev/null; then
            error "Repository $GITHUB_ORG/$repo_name is not accessible"
        fi
        
        # Clone and validate structure
        local temp_dir="$WORK_DIR/validate-$repo_name"
        rm -rf "$temp_dir"
        git clone "https://github.com/$GITHUB_ORG/$repo_name.git" "$temp_dir"
        cd "$temp_dir"
        
        # Count CRD files
        local actual_crds=0
        if [ -d "$FGD_PATH" ]; then
            actual_crds=$(find "$FGD_PATH" -name "*.yaml" 2>/dev/null | wc -l || echo 0)
        fi
        
        if [ "$actual_crds" -ne "$expected_crds" ]; then
            error "Repository $repo_name CRD count mismatch: expected $expected_crds, got $actual_crds"
        fi
        
        log "✅ Repository $repo_name validated: $actual_crds CRDs"
        
        cd "$WORK_DIR"
        rm -rf "$temp_dir"
    done
    
    log "🎉 All repositories validated successfully!"
}

main() {
    log "🚀 FORGE TDD GREEN PHASE: Creating prestaged repositories for state-based testing"
    log "=================================================================="
    
    check_requirements
    
    # Create all 4 repositories
    create_repository "$REPO_PREFIX-unconfigured" "unconfigured" "Empty repository for baseline testing state"
    create_repository "$REPO_PREFIX-repository-only" "repository-only" "Basic repository structure without CRD files"  
    create_repository "$REPO_PREFIX-fabric-added" "fabric-added" "Complete fabric configuration with 51 CRD files"
    create_repository "$REPO_PREFIX-k8s-cluster" "k8s-cluster" "Complete fabric plus Kubernetes cluster configuration"
    
    # Validate all repositories
    validate_repositories
    
    log "🎯 FORGE GREEN PHASE COMPLETE: All 4 prestaged repositories created successfully"
    log ""
    log "📊 Repository Summary:"
    log "  - $REPO_PREFIX-unconfigured: 0 CRDs (empty baseline state)"
    log "  - $REPO_PREFIX-repository-only: 0 CRDs (structure only)" 
    log "  - $REPO_PREFIX-fabric-added: $TOTAL_CRD_COUNT CRDs (complete fabric)"
    log "  - $REPO_PREFIX-k8s-cluster: $TOTAL_CRD_COUNT CRDs + Kubernetes manifests"
    log ""
    log "🧪 Ready for state-based testing integration with CNOC GUI"
    log "Update GitHub Issue #40 with GREEN phase status"
    
    # Clean up working directory
    rm -rf "$WORK_DIR"
}

main "$@"