#!/bin/bash
# setup-cnoc.sh - Initialize CNOC system for testing
# FORGE Evidence Collection: Comprehensive setup with validation

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
LOG_FILE="$PROJECT_ROOT/setup-cnoc.log"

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

# Initialize log file
echo "CNOC Setup Log - $(date)" > "$LOG_FILE"

log "Starting CNOC system setup..."

# Check prerequisites
check_prerequisites() {
    log "Checking prerequisites..."
    
    # Check Go installation
    if ! command -v go &> /dev/null; then
        error "Go is not installed or not in PATH"
        exit 1
    fi
    
    local go_version=$(go version | grep -oE 'go[0-9]+\.[0-9]+' | sed 's/go//')
    log "Go version: $go_version"
    
    # Check PostgreSQL
    if ! command -v psql &> /dev/null; then
        warn "PostgreSQL client not found - using environment service"
    fi
    
    # Check Node.js for E2E tests
    if ! command -v node &> /dev/null; then
        warn "Node.js not found - E2E tests may fail"
    else
        local node_version=$(node --version)
        log "Node.js version: $node_version"
    fi
    
    success "Prerequisites check completed"
}

# Setup test configuration
setup_test_config() {
    log "Creating test configuration..."
    
    cat > "$PROJECT_ROOT/test-config.yaml" << EOF
# CNOC Test Configuration
server:
  port: 8080
  host: localhost
  debug: true
  
database:
  host: \${POSTGRES_HOST:-localhost}
  port: \${POSTGRES_PORT:-5432}
  database: \${POSTGRES_DB:-cnoc_test}
  username: \${POSTGRES_USER:-cnoc}
  password: \${POSTGRES_PASSWORD:-cnoc_test_password}
  ssl_mode: disable
  max_connections: 10
  
logging:
  level: debug
  format: json
  output: server.log
  
gitops:
  base_path: "./test/prestaged"
  sync_interval: 30s
  
testing:
  mode: true
  reset_database: true
  seed_data: true
EOF
    
    success "Test configuration created"
}

# Setup database schema
setup_database() {
    log "Setting up database schema..."
    
    # Check if PostgreSQL service is available
    if ! pg_isready -h "${POSTGRES_HOST:-localhost}" -p "${POSTGRES_PORT:-5432}" -U "${POSTGRES_USER:-cnoc}" -d "${POSTGRES_DB:-cnoc_test}" &>/dev/null; then
        warn "PostgreSQL service not ready - schema setup skipped"
        return
    fi
    
    # Apply database migrations if they exist
    if [ -d "$PROJECT_ROOT/migrations" ]; then
        log "Applying database migrations..."
        for migration in "$PROJECT_ROOT/migrations"/*.sql; do
            if [ -f "$migration" ]; then
                log "Applying migration: $(basename "$migration")"
                PGPASSWORD="${POSTGRES_PASSWORD:-cnoc_test_password}" psql \
                    -h "${POSTGRES_HOST:-localhost}" \
                    -p "${POSTGRES_PORT:-5432}" \
                    -U "${POSTGRES_USER:-cnoc}" \
                    -d "${POSTGRES_DB:-cnoc_test}" \
                    -f "$migration" || warn "Migration $(basename "$migration") failed"
            fi
        done
    fi
    
    success "Database setup completed"
}

# Setup prestaged repositories
setup_prestaged_repos() {
    log "Setting up prestaged repositories..."
    
    if [ ! -x "$SCRIPT_DIR/create_prestaged_repositories.sh" ]; then
        error "Prestaged repositories script not found or not executable"
        exit 1
    fi
    
    cd "$PROJECT_ROOT"
    "$SCRIPT_DIR/create_prestaged_repositories.sh" || {
        error "Failed to create prestaged repositories"
        exit 1
    }
    
    success "Prestaged repositories setup completed"
}

# Validate CNOC server build
validate_server_build() {
    log "Validating CNOC server build..."
    
    cd "$PROJECT_ROOT"
    
    if [ ! -f "cnoc-server" ]; then
        log "Building CNOC server..."
        go build -o cnoc-server ./cmd/main.go || {
            error "Failed to build CNOC server"
            exit 1
        }
    fi
    
    chmod +x cnoc-server
    
    # Test server binary
    if ./cnoc-server --version &>/dev/null; then
        success "CNOC server binary validated"
    else
        warn "CNOC server version check failed - may still work"
    fi
}

# Setup E2E test dependencies
setup_e2e_dependencies() {
    log "Setting up E2E test dependencies..."
    
    local typescript_dir="$PROJECT_ROOT/test/e2e/typescript"
    
    if [ ! -d "$typescript_dir" ]; then
        warn "E2E TypeScript directory not found - E2E tests may not work"
        return
    fi
    
    cd "$typescript_dir"
    
    if [ -f "package.json" ]; then
        log "Installing Node.js dependencies..."
        npm ci || {
            error "Failed to install Node.js dependencies"
            exit 1
        }
        
        log "Installing Playwright browsers..."
        npx playwright install chromium || {
            warn "Failed to install Playwright browsers"
        }
    fi
    
    success "E2E dependencies setup completed"
}

# Create evidence collection directories
setup_evidence_directories() {
    log "Setting up evidence collection directories..."
    
    mkdir -p "$PROJECT_ROOT/evidence"
    mkdir -p "$PROJECT_ROOT/test-results"
    mkdir -p "$PROJECT_ROOT/screenshots"
    mkdir -p "$PROJECT_ROOT/logs"
    
    # Set permissions
    chmod 755 "$PROJECT_ROOT/evidence"
    chmod 755 "$PROJECT_ROOT/test-results"
    chmod 755 "$PROJECT_ROOT/screenshots"
    chmod 755 "$PROJECT_ROOT/logs"
    
    success "Evidence collection directories created"
}

# Generate system inventory
generate_system_inventory() {
    log "Generating system inventory..."
    
    cat > "$PROJECT_ROOT/system-inventory.json" << EOF
{
  "timestamp": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "setup_script_version": "1.0.0",
  "environment": {
    "go_version": "$(go version 2>/dev/null || echo 'not available')",
    "node_version": "$(node --version 2>/dev/null || echo 'not available')",
    "os": "$(uname -s)",
    "arch": "$(uname -m)"
  },
  "database": {
    "host": "${POSTGRES_HOST:-localhost}",
    "port": "${POSTGRES_PORT:-5432}",
    "database": "${POSTGRES_DB:-cnoc_test}"
  },
  "server": {
    "binary_exists": $([ -f "$PROJECT_ROOT/cnoc-server" ] && echo "true" || echo "false"),
    "config_file": "test-config.yaml"
  },
  "directories": {
    "prestaged_repos": "$(find "$PROJECT_ROOT/test/prestaged" -name "*.git" -type d 2>/dev/null | wc -l)",
    "e2e_tests": "$(find "$PROJECT_ROOT/test/e2e" -name "*.spec.ts" 2>/dev/null | wc -l)"
  }
}
EOF
    
    success "System inventory generated"
}

# Main execution
main() {
    log "CNOC Setup Starting - FORGE Evidence Collection Mode"
    log "============================================="
    
    check_prerequisites
    setup_test_config
    setup_database
    setup_prestaged_repos
    validate_server_build
    setup_e2e_dependencies
    setup_evidence_directories
    generate_system_inventory
    
    log "============================================="
    success "CNOC setup completed successfully!"
    log "Next steps:"
    log "  1. Run './scripts/setup-state.sh <state>' to initialize system state"
    log "  2. Start server with './cnoc-server --config=test-config.yaml'"
    log "  3. Run E2E tests with 'cd test/e2e/typescript && npx playwright test'"
    
    log "Evidence files:"
    log "  - System Inventory: $PROJECT_ROOT/system-inventory.json"
    log "  - Setup Log: $LOG_FILE"
    log "  - Test Config: $PROJECT_ROOT/test-config.yaml"
}

# Run main function
main "$@"