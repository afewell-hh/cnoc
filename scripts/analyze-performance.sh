#!/bin/bash
# analyze-performance.sh - Analyze performance metrics from test results
# FORGE Performance Analysis: Quantitative validation and bottleneck detection

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
RESULTS_DIR="${1:-$PROJECT_ROOT/combined-results}"
REPORT_FILE="$PROJECT_ROOT/performance-report.html"
METRICS_FILE="$PROJECT_ROOT/test-execution-metrics.json"

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

log() {
    echo -e "${BLUE}[$(date +'%Y-%m-%d %H:%M:%S')]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log "Starting performance analysis..."

# Check if results directory exists
if [ ! -d "$RESULTS_DIR" ]; then
    error "Results directory not found: $RESULTS_DIR"
    exit 1
fi

# Collect performance data from all states
collect_performance_data() {
    log "Collecting performance data from test results..."
    
    local temp_data="$PROJECT_ROOT/temp-performance-data.json"
    
    cat > "$temp_data" << EOF
{
  "analysis_timestamp": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "states": {
EOF
    
    local first_state=true
    local states=("unconfigured" "repository-only" "fabric-added" "k8s-cluster")
    
    for state in "${states[@]}"; do
        if [ "$first_state" = true ]; then
            first_state=false
        else
            echo "," >> "$temp_data"
        fi
        
        echo "    \"$state\": {" >> "$temp_data"
        
        # Find performance metrics for this state
        local perf_file=$(find "$RESULTS_DIR" -path "*/$state-*/performance-metrics/response-times.json" | head -1)
        
        if [ -f "$perf_file" ]; then
            log "Found performance data for $state"
            
            # Extract API response times
            local dashboard_time=$(jq -r '.measurements[] | select(.endpoint == "/") | .response_time_ms' "$perf_file" 2>/dev/null || echo "null")
            local api_stats_time=$(jq -r '.measurements[] | select(.endpoint == "/api/v1/dashboard/stats") | .response_time_ms' "$perf_file" 2>/dev/null || echo "null")
            local fabrics_time=$(jq -r '.measurements[] | select(.endpoint == "/fabrics") | .response_time_ms' "$perf_file" 2>/dev/null || echo "null")
            
            cat >> "$temp_data" << EOF
      "response_times": {
        "dashboard_ms": $dashboard_time,
        "api_stats_ms": $api_stats_time,
        "fabrics_ms": $fabrics_time
      },
      "performance_file": "$perf_file"
EOF
        else
            warn "No performance data found for $state"
            cat >> "$temp_data" << EOF
      "response_times": {
        "dashboard_ms": null,
        "api_stats_ms": null,
        "fabrics_ms": null
      },
      "performance_file": null
EOF
        fi
        
        # Add test execution metrics
        local test_result_dir=$(find "$RESULTS_DIR" -path "*/$state-*" -type d | head -1)
        local test_count=0
        local failed_tests=0
        
        if [ -d "$test_result_dir" ]; then
            # Count Playwright test results
            test_count=$(find "$test_result_dir" -name "*.json" -exec grep -l '"status"' {} \; | wc -l)
            failed_tests=$(find "$test_result_dir" -name "*.json" -exec grep -l '"status": "failed"' {} \; | wc -l)
        fi
        
        cat >> "$temp_data" << EOF
,
      "test_metrics": {
        "total_tests": $test_count,
        "failed_tests": $failed_tests,
        "success_rate": $(echo "scale=2; (($test_count - $failed_tests) * 100 / ($test_count + 0.1))" | bc 2>/dev/null || echo "0.0")
      }
EOF
        
        echo "    }" >> "$temp_data"
    done
    
    cat >> "$temp_data" << EOF
  }
}
EOF
    
    mv "$temp_data" "$METRICS_FILE"
    success "Performance data collected: $METRICS_FILE"
}

# Analyze response time trends
analyze_response_times() {
    log "Analyzing response time trends..."
    
    if [ ! -f "$METRICS_FILE" ]; then
        error "Performance metrics file not found: $METRICS_FILE"
        return 1
    fi
    
    # Calculate average response times
    local avg_dashboard=$(jq -r '[.states[].response_times.dashboard_ms | select(. != null)] | add / length' "$METRICS_FILE" 2>/dev/null || echo "0")
    local avg_api=$(jq -r '[.states[].response_times.api_stats_ms | select(. != null)] | add / length' "$METRICS_FILE" 2>/dev/null || echo "0")
    local avg_fabrics=$(jq -r '[.states[].response_times.fabrics_ms | select(. != null)] | add / length' "$METRICS_FILE" 2>/dev/null || echo "0")
    
    # Find slowest endpoints
    local max_dashboard=$(jq -r '[.states[].response_times.dashboard_ms | select(. != null)] | max' "$METRICS_FILE" 2>/dev/null || echo "0")
    local max_api=$(jq -r '[.states[].response_times.api_stats_ms | select(. != null)] | max' "$METRICS_FILE" 2>/dev/null || echo "0")
    local max_fabrics=$(jq -r '[.states[].response_times.fabrics_ms | select(. != null)] | max' "$METRICS_FILE" 2>/dev/null || echo "0")
    
    log "Response Time Analysis:"
    log "  Dashboard avg: ${avg_dashboard}ms (max: ${max_dashboard}ms)"
    log "  API Stats avg: ${avg_api}ms (max: ${max_api}ms)"
    log "  Fabrics avg: ${avg_fabrics}ms (max: ${max_fabrics}ms)"
    
    # Performance thresholds (FORGE requirements)
    local dashboard_threshold=3000  # 3 second page load
    local api_threshold=200        # 200ms API response
    
    # Validate against thresholds
    if (( $(echo "$max_dashboard > $dashboard_threshold" | bc -l) )); then
        warn "Dashboard response time exceeds threshold: ${max_dashboard}ms > ${dashboard_threshold}ms"
    else
        success "Dashboard response time within threshold"
    fi
    
    if (( $(echo "$max_api > $api_threshold" | bc -l) )); then
        warn "API response time exceeds threshold: ${max_api}ms > ${api_threshold}ms"
    else
        success "API response time within threshold"
    fi
}

# Generate performance report HTML
generate_performance_report() {
    log "Generating performance report..."
    
    cat > "$REPORT_FILE" << 'EOF'
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>CNOC Performance Analysis Report</title>
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; background-color: #f5f5f5; }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 20px; border-radius: 8px; margin-bottom: 20px; }
        .card { background: white; padding: 20px; margin: 20px 0; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .metric { display: inline-block; margin: 10px 20px; text-align: center; }
        .metric-value { font-size: 2em; font-weight: bold; color: #667eea; }
        .metric-label { color: #666; }
        .threshold-pass { color: #28a745; }
        .threshold-warn { color: #ffc107; }
        .threshold-fail { color: #dc3545; }
        .chart-container { width: 100%; height: 400px; margin: 20px 0; }
        table { width: 100%; border-collapse: collapse; margin: 20px 0; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #ddd; }
        th { background-color: #f8f9fa; font-weight: 600; }
        .badge { padding: 4px 8px; border-radius: 4px; font-size: 0.8em; font-weight: 500; }
        .badge-success { background-color: #d4edda; color: #155724; }
        .badge-warning { background-color: #fff3cd; color: #856404; }
        .badge-danger { background-color: #f8d7da; color: #721c24; }
    </style>
</head>
<body>
    <div class="header">
        <h1>🚀 CNOC Performance Analysis Report</h1>
        <p>Comprehensive performance metrics and quality gates validation</p>
        <p><strong>Generated:</strong> <span id="timestamp"></span></p>
    </div>

    <div class="card">
        <h2>📊 Executive Summary</h2>
        <div id="summary-metrics">
            <!-- Metrics will be inserted here by JavaScript -->
        </div>
    </div>

    <div class="card">
        <h2>⚡ Response Time Analysis</h2>
        <div class="chart-container">
            <canvas id="responseTimeChart"></canvas>
        </div>
    </div>

    <div class="card">
        <h2>🎯 Quality Gates Status</h2>
        <table id="quality-gates-table">
            <thead>
                <tr>
                    <th>Quality Gate</th>
                    <th>Threshold</th>
                    <th>Current Value</th>
                    <th>Status</th>
                </tr>
            </thead>
            <tbody id="quality-gates-body">
                <!-- Quality gates will be inserted here -->
            </tbody>
        </table>
    </div>

    <div class="card">
        <h2>🔍 State-by-State Performance</h2>
        <table id="state-performance-table">
            <thead>
                <tr>
                    <th>State</th>
                    <th>Dashboard (ms)</th>
                    <th>API Stats (ms)</th>
                    <th>Fabrics (ms)</th>
                    <th>Test Success Rate</th>
                </tr>
            </thead>
            <tbody id="state-performance-body">
                <!-- State performance will be inserted here -->
            </tbody>
        </table>
    </div>

    <div class="card">
        <h2>📈 Performance Trends</h2>
        <div class="chart-container">
            <canvas id="trendChart"></canvas>
        </div>
    </div>

    <script>
        // Load performance data and render charts
        document.getElementById('timestamp').textContent = new Date().toLocaleString();
        
        // This would be populated with actual data from the metrics file
        const performanceData = PERFORMANCE_DATA_PLACEHOLDER;
        
        // Render summary metrics
        function renderSummaryMetrics(data) {
            const summaryDiv = document.getElementById('summary-metrics');
            
            // Calculate overall metrics
            const states = Object.keys(data.states);
            const totalTests = states.reduce((sum, state) => sum + (data.states[state].test_metrics?.total_tests || 0), 0);
            const failedTests = states.reduce((sum, state) => sum + (data.states[state].test_metrics?.failed_tests || 0), 0);
            const overallSuccessRate = ((totalTests - failedTests) / totalTests * 100).toFixed(1);
            
            // Average response times
            const validDashboardTimes = states.map(s => data.states[s].response_times?.dashboard_ms).filter(t => t !== null);
            const avgDashboard = validDashboardTimes.length > 0 ? 
                (validDashboardTimes.reduce((a, b) => a + b, 0) / validDashboardTimes.length).toFixed(0) : 'N/A';
            
            summaryDiv.innerHTML = `
                <div class="metric">
                    <div class="metric-value">${states.length}</div>
                    <div class="metric-label">States Tested</div>
                </div>
                <div class="metric">
                    <div class="metric-value">${totalTests}</div>
                    <div class="metric-label">Total Tests</div>
                </div>
                <div class="metric">
                    <div class="metric-value">${overallSuccessRate}%</div>
                    <div class="metric-label">Success Rate</div>
                </div>
                <div class="metric">
                    <div class="metric-value">${avgDashboard}ms</div>
                    <div class="metric-label">Avg Response Time</div>
                </div>
            `;
        }
        
        // Render response time chart
        function renderResponseTimeChart(data) {
            const ctx = document.getElementById('responseTimeChart').getContext('2d');
            const states = Object.keys(data.states);
            
            new Chart(ctx, {
                type: 'bar',
                data: {
                    labels: states,
                    datasets: [{
                        label: 'Dashboard (ms)',
                        data: states.map(s => data.states[s].response_times?.dashboard_ms || 0),
                        backgroundColor: 'rgba(102, 126, 234, 0.6)',
                        borderColor: 'rgba(102, 126, 234, 1)',
                        borderWidth: 1
                    }, {
                        label: 'API Stats (ms)',
                        data: states.map(s => data.states[s].response_times?.api_stats_ms || 0),
                        backgroundColor: 'rgba(118, 75, 162, 0.6)',
                        borderColor: 'rgba(118, 75, 162, 1)',
                        borderWidth: 1
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    scales: {
                        y: {
                            beginAtZero: true,
                            title: { display: true, text: 'Response Time (ms)' }
                        }
                    },
                    plugins: {
                        title: { display: true, text: 'Response Times by State' }
                    }
                }
            });
        }
        
        // Initialize with placeholder data if available
        if (typeof PERFORMANCE_DATA_PLACEHOLDER !== 'undefined') {
            renderSummaryMetrics(PERFORMANCE_DATA_PLACEHOLDER);
            renderResponseTimeChart(PERFORMANCE_DATA_PLACEHOLDER);
        }
    </script>
</body>
</html>
EOF
    
    # Replace placeholder with actual data
    if [ -f "$METRICS_FILE" ]; then
        local escaped_data=$(jq -c . "$METRICS_FILE" | sed 's/"/\\"/g')
        sed -i "s/PERFORMANCE_DATA_PLACEHOLDER/$escaped_data/" "$REPORT_FILE"
    fi
    
    success "Performance report generated: $REPORT_FILE"
}

# Main execution
main() {
    log "CNOC Performance Analysis"
    log "========================="
    
    collect_performance_data
    analyze_response_times
    generate_performance_report
    
    log "========================="
    success "Performance analysis completed"
    log "Report: $REPORT_FILE"
    log "Metrics: $METRICS_FILE"
}

# Run main function
main "$@"