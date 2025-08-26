# CNOC Testing Framework

**Philosophy**: Testing as living documentation - tests define and validate system behavior  
**Methodology**: Behavior-Driven Development (BDD) + Test-Driven Development (TDD) + Specification by Example (SbE)  
**Coverage**: End-to-end system validation with comprehensive test scenarios  

## Testing Architecture

### End-to-End Scenarios  
**Location**: [e2e-scenarios/](./e2e-scenarios/)  
**Purpose**: Complete user journey testing from UI to database  
**Coverage**: All critical user paths and system integrations  

### Validation Suites
**Location**: [validation-suites/](./validation-suites/)  
**Purpose**: System validation and compliance testing  
**Coverage**: Performance, security, reliability, and functional validation  

## Test Categories

### 1. User Journey Tests (E2E)
```yaml
GitOps_Workflow_Tests:
  - Repository authentication and management
  - Fabric creation and configuration  
  - CRD synchronization and validation
  - System state monitoring and alerts

CRD_Management_Tests:
  - All 10 CRD types create/read/update/delete
  - Bulk operations and data export
  - Search, filter, and navigation
  - Data integrity and validation

Administrative_Tests:
  - User authentication and authorization
  - System configuration and settings
  - Monitoring and observability
  - Backup and recovery procedures
```

### 2. System Integration Tests
```yaml
Database_Integration:
  - PostgreSQL connection and operations
  - Redis caching functionality  
  - Data persistence and retrieval
  - Transaction integrity

Kubernetes_Integration:
  - ArgoCD synchronization
  - GitOps workflow validation
  - Resource management
  - Health monitoring

External_Service_Integration:
  - GitHub repository integration
  - Authentication provider integration
  - Monitoring system integration
  - Notification systems
```

### 3. Performance Validation Tests
```yaml
Response_Time_Tests:
  - API response times <200ms
  - Page load times <2s
  - Database query performance
  - Concurrent user handling

Resource_Usage_Tests:
  - Memory usage under load
  - CPU utilization patterns
  - Database connection pooling
  - Cache hit ratio optimization

Scalability_Tests:
  - User load testing
  - Data volume testing  
  - Concurrent operation testing
  - Resource scaling validation
```

### 4. Security Validation Tests  
```yaml
Authentication_Tests:
  - User login and session management
  - Repository authentication
  - API key validation
  - Token expiration handling

Authorization_Tests:
  - Role-based access control
  - Resource permission validation
  - Administrative function protection
  - Data access restrictions

Security_Compliance:
  - HTTPS enforcement
  - Input validation and sanitization
  - SQL injection prevention
  - XSS attack prevention
```

## Test Implementation Structure

### BDD Feature Files
**Location**: `../specifications-new/features/`  
**Format**: Gherkin syntax for human-readable specifications  
**Purpose**: Bridge between business requirements and technical tests

```gherkin
Feature: GitOps Repository Management
  As a network operations engineer
  I want to manage Git repositories for fabric definitions
  So that I can maintain infrastructure as code

  Scenario: Add New Repository
    Given I am logged into CNOC
    When I navigate to the repositories page
    And I click "Add Repository"
    And I enter repository URL "https://github.com/example/fabric-repo.git"  
    And I provide valid authentication credentials
    And I click "Save Repository"
    Then the repository should be added to the list
    And the repository status should show as "Connected"
    And the repository should be available for fabric creation
```

### Test Automation Framework
**Location**: `../test/`  
**Technology**: Go test framework + Playwright for E2E  
**Integration**: CI/CD pipeline automation  

### Live System Validation
**Location**: [validation-suites/](./validation-suites/)  
**Purpose**: Continuous validation of live system behavior  
**Frequency**: Every commit, daily comprehensive validation

## Test Data Management

### Test Fixtures
**Location**: `../test/e2e/fixtures/`  
**Purpose**: Consistent test data for repeatable testing  
**Content**: Repository configurations, CRD samples, user profiles

### Mock Services
**Purpose**: Isolated testing without external dependencies  
**Coverage**: GitHub API, authentication services, external integrations  
**Validation**: Mock behavior matches real service behavior

### Environment Management
```yaml
Test_Environments:
  unit: Local Go tests with mocks
  integration: Local K3s cluster with real services
  staging: Full production-like environment  
  production: Live system validation (read-only)
```

## Quality Gates and Validation

### FORGE Test Requirements
Every implementation must provide:
1. **Red Phase Evidence**: Failing tests proving requirements not met
2. **Green Phase Evidence**: Passing tests proving requirements satisfied  
3. **Refactor Evidence**: Code quality and maintainability validation
4. **Integration Evidence**: End-to-end system behavior validation

### Coverage Requirements
- **Unit Test Coverage**: >90% for all Go packages
- **Integration Coverage**: All API endpoints and database operations
- **E2E Coverage**: All critical user journeys and system workflows  
- **Performance Coverage**: All performance requirements validated

### Validation Criteria
```yaml
Test_Success_Criteria:
  unit_tests: All unit tests pass
  integration_tests: All integration tests pass  
  e2e_tests: All critical user journeys validated
  performance_tests: All performance requirements met
  security_tests: All security controls validated
  live_validation: Live system matches expected behavior
```

## Test Execution and Reporting

### Automated Execution
- **Pre-commit**: Fast unit and integration tests
- **CI Pipeline**: Full test suite on every pull request
- **Scheduled**: Comprehensive E2E and performance testing daily
- **Live Monitoring**: Continuous live system validation

### Evidence Collection
- **Test Results**: Detailed pass/fail evidence with metrics
- **Performance Metrics**: Response times, resource usage, throughput  
- **Coverage Reports**: Code and feature coverage analysis
- **Quality Metrics**: Code quality and maintainability scores

### Reporting and Monitoring
- **Dashboard**: Real-time test status and system health
- **Alerts**: Immediate notification of test failures or performance issues
- **Trends**: Historical test performance and system reliability trends  
- **Evidence Archive**: Complete test evidence for compliance and auditing

## Migration from Scattered Tests (COMPLETED)

### ✅ Consolidation Complete
- **FORGE TDD Methodology**: Comprehensive test-first development patterns documented
- **E2E Testing Framework**: Playwright-based browser automation fully deployed  
- **Evidence-Based Validation**: Systematic evidence collection and storage structure
- **Quality Gate Integration**: CI/CD pipeline with FORGE compliance validation

### Enhanced Framework Structure
```
/docs/04-testing/
├── README.md                           # This comprehensive framework overview
├── TESTING_FRAMEWORK_EVOLUTION.md      # Complete consolidation history and methodology integration
├── forge-methodology/                  # FORGE TDD patterns and practices
│   ├── TDD_METHODOLOGY.md             # Core test-first development guide  
│   └── E2E_PATTERNS.md                # End-to-end testing comprehensive patterns
├── e2e-scenarios/                      # Complete user journey testing scenarios
└── validation-suites/                 # System validation and compliance testing

/test/                                  # Enhanced test execution structure
├── unit/                              # Unit testing with FORGE evidence requirements
├── integration/                       # Service integration with persistence validation
├── web/                               # Web interface testing (FORGE enhanced)
├── e2e/playwright/                    # Browser automation (operational, preserved in place)
└── performance/                       # Load and performance testing

/docs/05-evidence/validation/           # Evidence collection and analysis
├── SERVICE_LAYER_ARCHITECTURE_EVIDENCE.md  # Service persistence validation evidence
├── E2E_COMPREHENSIVE_VALIDATION.md         # End-to-end testing validation results
└── [systematic evidence storage]           # Quantitative validation evidence
```

### Key Achievements
✅ **Zero Functionality Loss**: All existing test capabilities preserved and enhanced  
✅ **FORGE TDD Integration**: Test-first development with evidence-based validation  
✅ **Comprehensive E2E Coverage**: Browser automation eliminating "death by 1000 papercuts"  
✅ **Evidence-Based Quality Gates**: Quantitative validation requirements enforced  
✅ **CI/CD Integration**: Automated testing with comprehensive evidence collection

---

**🤖 Generated with Claude Code - Comprehensive Testing Framework**  
*Zero test functionality loss during reorganization*  
*Complete E2E coverage for all system functionality*