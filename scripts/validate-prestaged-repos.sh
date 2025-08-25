#!/bin/bash
# validate-prestaged-repos.sh - Validate prestaged repositories for testing
# FORGE Validation: Evidence-based repository validation

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
VALIDATION_RESULTS="$PROJECT_ROOT/test/prestaged/validation-results.json"
LOG_FILE="$PROJECT_ROOT/test/prestaged/validation.log"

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

# Ensure prestaged directory exists
mkdir -p "$PROJECT_ROOT/test/prestaged"

# Initialize log
echo "Prestaged Repositories Validation - $(date)" > "$LOG_FILE"

log "Starting prestaged repositories validation..."

# Expected repositories for each state
declare -A EXPECTED_REPOS
EXPECTED_REPOS[unconfigured]=""
EXPECTED_REPOS[repository-only]="gitops-test-repository-only"
EXPECTED_REPOS[fabric-added]="gitops-test-fabric-added"
EXPECTED_REPOS[k8s-cluster]="gitops-test-k8s-cluster"

# Initialize validation results
init_validation_results() {
    cat > "$VALIDATION_RESULTS" << EOF
{
  "validation_timestamp": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "validation_type": "prestaged_repositories",
  "forge_methodology": true,
  "total_repositories": 0,
  "valid_repositories": 0,
  "invalid_repositories": 0,
  "repositories": {},
  "state_mapping": {
    "unconfigured": [],
    "repository-only": [],
    "fabric-added": [],
    "k8s-cluster": []
  },
  "validation_status": "pending"
}
EOF
}

# Validate individual repository
validate_repository() {
    local repo_name="$1"
    local repo_path="$PROJECT_ROOT/test/prestaged/$repo_name"
    
    log "Validating repository: $repo_name"
    
    local is_valid=true
    local issues=()
    local metadata={}
    
    # Check if directory exists
    if [ ! -d "$repo_path" ]; then
        is_valid=false
        issues+=("directory_missing")
        error "Repository directory missing: $repo_path"
    else
        # Check if it's a Git repository
        if [ ! -d "$repo_path/.git" ]; then
            is_valid=false
            issues+=("not_git_repository")
            error "Not a Git repository: $repo_path"
        else
            # Get Git metadata
            cd "$repo_path"
            
            local commit_count=$(git rev-list --count HEAD 2>/dev/null || echo "0")
            local latest_commit=$(git log -1 --format="%H" 2>/dev/null || echo "none")
            local branch_count=$(git branch -r 2>/dev/null | wc -l || echo "0")
            local has_gitops_structure=false
            
            # Check for GitOps structure
            if [ -d "gitops" ] || [ -d "manifests" ] || [ -d "kubernetes" ]; then
                has_gitops_structure=true
            fi
            
            # Check for required files based on repository type
            if [[ "$repo_name" == *"fabric-added"* ]]; then
                if [ ! -d "gitops/hedgehog" ]; then
                    is_valid=false
                    issues+=("missing_fabric_structure")
                    warn "Missing fabric structure: gitops/hedgehog"
                fi
            fi
            
            if [[ "$repo_name" == *"k8s-cluster"* ]]; then
                if [ ! -d "gitops" ] && [ ! -d "manifests" ]; then
                    is_valid=false
                    issues+=("missing_k8s_structure")
                    warn "Missing Kubernetes manifest structure"
                fi
            fi
            
            # Build metadata
            metadata=$(cat << EOF
{
  "commit_count": $commit_count,
  "latest_commit": "$latest_commit",
  "branch_count": $branch_count,
  "has_gitops_structure": $has_gitops_structure,
  "directory_size": "$(du -sh . | cut -f1)",
  "last_modified": "$(stat -c %Y . 2>/dev/null | xargs -I{} date -d @{} +%Y-%m-%dT%H:%M:%SZ || echo 'unknown')"
}
EOF
            )
            
            cd "$PROJECT_ROOT"
        fi
    fi
    
    # Create issues array for JSON
    local issues_json="[]"
    if [ ${#issues[@]} -gt 0 ]; then
        issues_json=$(printf '"%s",' "${issues[@]}" | sed 's/,$//')
        issues_json="[$issues_json]"
    fi
    
    # Update validation results
    jq --arg name "$repo_name" \
       --argjson valid "$is_valid" \
       --argjson issues "$issues_json" \
       --argjson metadata "$metadata" \
        '.repositories[$name] = {
            "valid": $valid,
            "issues": $issues,
            "metadata": $metadata,
            "validation_timestamp": "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'"
        }' "$VALIDATION_RESULTS" > "${VALIDATION_RESULTS}.tmp" && mv "${VALIDATION_RESULTS}.tmp" "$VALIDATION_RESULTS"
    
    if [ "$is_valid" = true ]; then
        success "Repository $repo_name is valid ✅"
    else
        error "Repository $repo_name has issues ❌"
    fi
    
    return $([ "$is_valid" = true ] && echo 0 || echo 1)
}

# Create missing repositories
create_missing_repositories() {
    log "Creating missing repositories..."
    
    local missing_repos=()
    
    # Check which repositories are expected but missing
    for state in "${!EXPECTED_REPOS[@]}"; do
        local repo_name="${EXPECTED_REPOS[$state]}"
        if [ -n "$repo_name" ] && [ ! -d "$PROJECT_ROOT/test/prestaged/$repo_name" ]; then
            missing_repos+=("$repo_name")
        fi
    done
    
    if [ ${#missing_repos[@]} -eq 0 ]; then
        success "All expected repositories exist"
        return
    fi
    
    log "Creating ${#missing_repos[@]} missing repositories..."
    
    # Use existing create_prestaged_repositories.sh if available
    if [ -x "$SCRIPT_DIR/create_prestaged_repositories.sh" ]; then
        log "Using existing prestaged repositories creation script..."
        "$SCRIPT_DIR/create_prestaged_repositories.sh" || warn "Prestaged repositories creation script failed"
    else
        # Create basic repositories manually
        for repo_name in "${missing_repos[@]}"; do
            log "Creating basic repository: $repo_name"
            
            local repo_path="$PROJECT_ROOT/test/prestaged/$repo_name"
            mkdir -p "$repo_path"
            cd "$repo_path"
            
            # Initialize Git repository
            git init
            git config user.email "test@cnoc.example.com"
            git config user.name "CNOC Test"
            
            # Create basic structure based on repository type
            if [[ "$repo_name" == *"repository-only"* ]]; then
                echo "# Repository-Only Test Repository" > README.md
                mkdir -p docs
                echo "Basic repository for testing" > docs/description.txt
                
            elif [[ "$repo_name" == *"fabric-added"* ]]; then
                echo "# Fabric-Added Test Repository" > README.md
                mkdir -p gitops/hedgehog/fabric-1/raw
                cat > gitops/hedgehog/fabric-1/raw/test-vpc.yaml << 'EOL'
apiVersion: vpc.githedgehog.com/v1alpha1
kind: VPC
metadata:
  name: test-vpc
  namespace: hedgehog-fabric
spec:
  ipv4Namespace: default
  vlanNamespace: default
EOL
                
                cat > gitops/hedgehog/fabric-1/raw/test-vpc-2.yaml << 'EOL'
apiVersion: vpc.githedgehog.com/v1alpha1
kind: VPC
metadata:
  name: test-vpc-2
  namespace: hedgehog-fabric
spec:
  ipv4Namespace: default
  vlanNamespace: default
EOL
                
            elif [[ "$repo_name" == *"k8s-cluster"* ]]; then
                echo "# K8s-Cluster Test Repository" > README.md
                mkdir -p gitops/hedgehog/fabric-1/raw
                mkdir -p manifests/applications
                
                # Copy fabric structure
                cat > gitops/hedgehog/fabric-1/raw/test-vpc.yaml << 'EOL'
apiVersion: vpc.githedgehog.com/v1alpha1
kind: VPC
metadata:
  name: test-vpc
  namespace: hedgehog-fabric
spec:
  ipv4Namespace: default
  vlanNamespace: default
EOL
                
                # Add ArgoCD application
                cat > manifests/applications/hedgehog-fabric.yaml << 'EOL'
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: hedgehog-fabric
  namespace: argocd
spec:
  project: default
  source:
    repoURL: https://github.com/githedgehog/fabric-test
    path: gitops/hedgehog/fabric-1
    targetRevision: HEAD
  destination:
    server: https://kubernetes.default.svc
    namespace: hedgehog-fabric
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
EOL
            fi
            
            # Commit initial files
            git add .
            git commit -m "Initial commit for $repo_name"
            
            success "Created repository: $repo_name"
            cd "$PROJECT_ROOT"
        done
    fi
}

# Validate all repositories
validate_all_repositories() {
    log "Validating all repositories..."
    
    local total_repos=0
    local valid_repos=0
    
    # Find all directories in prestaged that look like repositories
    for repo_dir in "$PROJECT_ROOT/test/prestaged"/*; do
        if [ -d "$repo_dir" ] && [[ "$(basename "$repo_dir")" == gitops-test-* ]]; then
            local repo_name=$(basename "$repo_dir")
            total_repos=$((total_repos + 1))
            
            if validate_repository "$repo_name"; then
                valid_repos=$((valid_repos + 1))
                
                # Map repository to appropriate state
                for state in "${!EXPECTED_REPOS[@]}"; do
                    if [ "${EXPECTED_REPOS[$state]}" = "$repo_name" ]; then
                        jq --arg state "$state" --arg repo "$repo_name" \
                            '.state_mapping[$state] += [$repo]' \
                            "$VALIDATION_RESULTS" > "${VALIDATION_RESULTS}.tmp" && mv "${VALIDATION_RESULTS}.tmp" "$VALIDATION_RESULTS"
                    fi
                done
            fi
        fi
    done
    
    # Update totals
    jq --argjson total "$total_repos" --argjson valid "$valid_repos" \
        '.total_repositories = $total | 
         .valid_repositories = $valid |
         .invalid_repositories = ($total - $valid)' \
        "$VALIDATION_RESULTS" > "${VALIDATION_RESULTS}.tmp" && mv "${VALIDATION_RESULTS}.tmp" "$VALIDATION_RESULTS"
    
    log "Repository validation completed:"
    log "  Total repositories: $total_repos"
    log "  Valid repositories: $valid_repos"
    log "  Invalid repositories: $((total_repos - valid_repos))"
}

# Finalize validation
finalize_validation() {
    log "Finalizing validation results..."
    
    local valid_repos=$(jq -r '.valid_repositories' "$VALIDATION_RESULTS")
    local total_repos=$(jq -r '.total_repositories' "$VALIDATION_RESULTS")
    local status="fail"
    
    if [ "$valid_repos" -eq "$total_repos" ] && [ "$total_repos" -gt 0 ]; then
        status="pass"
    elif [ "$valid_repos" -gt 0 ]; then
        status="partial"
    fi
    
    # Update final status
    jq --arg status "$status" \
        '.validation_status = $status |
         .validation_completed_at = "'$(date -u +%Y-%m-%dT%H:%M:%SZ)'"' \
        "$VALIDATION_RESULTS" > "${VALIDATION_RESULTS}.tmp" && mv "${VALIDATION_RESULTS}.tmp" "$VALIDATION_RESULTS"
    
    if [ "$status" = "pass" ]; then
        success "All repositories validated successfully ✅"
        return 0
    elif [ "$status" = "partial" ]; then
        warn "Some repositories have issues ⚠️"
        return 1
    else
        error "Repository validation failed ❌"
        return 1
    fi
}

# Main execution
main() {
    log "CNOC Prestaged Repositories Validation"
    log "======================================"
    log "FORGE Methodology: Evidence-based repository validation"
    log ""
    
    init_validation_results
    create_missing_repositories
    validate_all_repositories
    finalize_validation
    
    local exit_code=$?
    
    log ""
    log "======================================"
    if [ $exit_code -eq 0 ]; then
        success "Prestaged repositories validation completed successfully"
    else
        warn "Prestaged repositories validation completed with issues"
    fi
    
    log "Results: $VALIDATION_RESULTS"
    log "Log: $LOG_FILE"
    
    # Display summary
    if [ -f "$VALIDATION_RESULTS" ]; then
        local total=$(jq -r '.total_repositories' "$VALIDATION_RESULTS")
        local valid=$(jq -r '.valid_repositories' "$VALIDATION_RESULTS")
        local status=$(jq -r '.validation_status' "$VALIDATION_RESULTS")
        
        log "Validation Summary:"
        log "  - Total: $total repositories"
        log "  - Valid: $valid repositories"
        log "  - Status: $status"
    fi
    
    return $exit_code
}

# Run main function
main "$@"