# CNOC Testing Framework Documentation

## 🎯 Overview
Living documentation framework that automatically updates with test results and evidence from the comprehensive state-based testing system.

**GitHub Issue**: #42 - PHASE 3: Documentation Framework Generation  
**Status**: Implementation in Progress  
**Methodology**: FORGE TDD with evidence-based validation  

## 🏗️ Framework Architecture

### Directory Structure
```
docs/testing-framework/
├── README.md                    # This overview document
├── states/                      # System state documentation
│   ├── unconfigured.md         # Fresh system state
│   ├── repository-only.md      # Git repositories added
│   ├── fabric-added.md         # Fabric CRDs installed
│   └── k8s-cluster.md          # Full K8s cluster state
├── validation/                  # Element validation specs
│   ├── navigation-badges.md    # Badge count validation
│   ├── page-elements.md        # UI component validation
│   └── state-transitions.md    # State change validation
├── playwright/                  # Playwright testing guides
│   ├── setup-guide.md          # Test environment setup
│   ├── writing-tests.md        # Test development guide
│   └── troubleshooting.md      # Common issues & solutions
└── evidence/                   # Automated evidence collection
    ├── screenshots/            # Baseline & comparison images
    ├── reports/                # Test execution reports
    └── metrics/                # Performance & timing data
```

## 🔄 Automated Documentation Pipeline

### Evidence Collection System
The documentation framework automatically:

1. **Collects Test Results**: Integrates with Playwright test execution
2. **Captures Screenshots**: Baseline images for visual regression testing
3. **Records API Responses**: Validation data for backend consistency
4. **Measures Performance**: Timing metrics for performance baselines
5. **Generates Reports**: Living documentation updated with each test run

### State-Based Documentation
Each system state includes:
- **Expected Element States**: Specific UI component requirements
- **API Consistency**: Backend data validation criteria
- **Transition Validation**: Requirements for state changes
- **Evidence Requirements**: Screenshots, metrics, and API proof

## 🎯 Quality Gates

### Documentation Accuracy
- 100% of system states documented with validation criteria
- Zero ambiguity in expected behavior specifications
- All screenshots current and properly annotated
- Performance baselines established and maintained

### Automation Requirements
- Documentation generation time <30s per state
- Automated evidence collection for all test scenarios
- Real-time updates with test result changes
- Version control integration for documentation states

## 🚀 Usage

### Automated Generation
```bash
# Generate documentation from current test results
go run ./cmd/doc-generator --source=playwright-results --output=docs/testing-framework/

# Update documentation with new evidence
go run ./cmd/doc-generator --update-evidence --state=all

# Validate documentation accuracy against live system
go run ./cmd/doc-generator --validate --state=repository-only
```

### Manual Verification
```bash
# Run documentation framework tests
go test ./test/e2e/documentation_framework_test.go -v

# Validate all state documentation
./scripts/validate-documentation.sh

# Generate performance baseline report
./scripts/collect-baselines.sh
```

## 📊 Integration Points

### With Playwright Framework
- Reads test results from `/test/e2e/playwright/test-results/`
- Processes screenshots from test execution
- Integrates with existing 456 test suite

### With CNOC Infrastructure
- Uses existing Go CLI architecture
- Integrates with domain-driven design patterns
- Leverages current Bootstrap 5.3 + vanilla JS frontend

### With FORGE Methodology
- Follows red-green-refactor cycle
- Requires evidence-based validation
- Maintains comprehensive test coverage

## 🔧 Technical Implementation

### Core Components
- **DocumentationGenerator**: Main generation engine
- **EvidenceCollector**: Screenshot and metric collection
- **StateValidator**: Live system consistency checks
- **TemplateEngine**: Markdown generation from evidence

### Data Flow
1. Playwright tests execute with evidence collection
2. Results processed by DocumentationGenerator
3. Templates populated with current evidence
4. Documentation updated in version control
5. Validation run against live system state

## 🚨 Important Notes

- **Live System Dependency**: Documentation validates against running CNOC server
- **Evidence Integrity**: All claims must be backed by quantitative metrics
- **Version Control**: Documentation changes tracked with test changes
- **Automation Priority**: Manual documentation updates discouraged

---
*Generated from FORGE TDD methodology - Issue #42*  
*Last Updated: 2025-08-25*  
*Maintained by: CNOC Development Team*