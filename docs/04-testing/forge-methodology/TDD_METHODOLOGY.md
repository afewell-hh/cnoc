# FORGE TDD Methodology

**Philosophy**: Test-First Development with Evidence-Based Validation  
**Framework**: RED-GREEN-REFACTOR with quantitative evidence requirements  
**Application**: Complete system validation from unit tests to E2E scenarios  

## FORGE TDD Core Principles

### Test-First Development Enforcement
- **RED Phase**: Tests must be written BEFORE implementation
- **Evidence Requirement**: Tests must fail with documented error messages
- **Implementation Blocking**: No code changes without failing tests
- **Quantitative Validation**: Specific metrics and success criteria defined

### Three-Phase Process

#### Phase 1: RED - Failing Tests with Evidence
```markdown
Requirements:
1. Write comprehensive test cases that define expected behavior
2. Execute tests to confirm they FAIL with specific error messages
3. Document exact failure evidence (error messages, stack traces, metrics)
4. Define quantitative success criteria for Green phase
```

**Example RED Phase Evidence**:
```bash
$ go test -v ./test/integration/service_persistence_test.go
=== FAIL: TestServicePersistence/FabricCreationPersistsAfterRestart (0.00s)
    Error: dial tcp [::1]:9000: connect: connection refused
    
Root Cause: Server uses web.NewServiceFactory() (mock) instead of database.NewServiceFactory() (persistent)
```

#### Phase 2: GREEN - Implementation with Passing Tests
```markdown
Requirements:
1. Implement MINIMAL code to make tests pass
2. Verify all tests pass with quantitative evidence
3. Validate performance requirements are met
4. Confirm no regression in existing functionality
```

**Example GREEN Phase Evidence**:
```bash
$ go test -v ./test/integration/service_persistence_test.go
=== PASS: TestServicePersistence/FabricCreationPersistsAfterRestart (1.23s)
    Performance: API response < 200ms, Database query < 50ms
    Evidence: 3 records persisted to PostgreSQL fabrics table
```

#### Phase 3: REFACTOR - Code Quality with Maintained Tests
```markdown
Requirements:
1. Improve code quality without changing behavior
2. All existing tests must continue to pass
3. Performance requirements must be maintained or improved
4. Code maintainability metrics must improve
```

## Testing Architecture Patterns

### 1. Service Layer Testing Pattern
**Purpose**: Validate service persistence and data integrity

```go
// Pattern: Service restart validation
func TestServicePersistence(t *testing.T) {
    // Arrange: Create initial state
    client := setupTestClient()
    initialData := createTestData()
    
    // Act: Perform operation and restart service
    response := client.CreateFabric(initialData)
    restartService()
    
    // Assert: Validate persistence
    postRestartData := client.GetFabrics()
    require.Equal(t, initialData.Count, len(postRestartData))
}
```

### 2. Navigation State Machine Testing Pattern
**Purpose**: Validate UI state consistency across pages

```go
// Pattern: Cross-page navigation validation
func TestNavigationConsistency(t *testing.T) {
    testCases := []struct {
        url                string
        expectedActiveLink string
        description        string
    }{
        {"/", "Overview", "Dashboard highlights Overview"},
        {"/fabrics", "Fabrics", "Fabrics page highlights Fabrics only"},
    }
    
    for _, tc := range testCases {
        resp := httpGet(tc.url)
        activeLinks := extractActiveLinks(resp.Body)
        require.Len(t, activeLinks, 1, "Should have exactly one active link")
        require.Equal(t, tc.expectedActiveLink, activeLinks[0])
    }
}
```

### 3. Template Validation Testing Pattern  
**Purpose**: Validate template content and rendering

```go
// Pattern: Template content validation
func TestTemplateValidation(t *testing.T) {
    templateContent := readTemplate("dashboard.html")
    
    // RED: Should not contain deprecated patterns
    deprecatedPattern := `{{.*\.Stats\.FabricCount.*}}`
    matches := countPatternMatches(templateContent, deprecatedPattern)
    require.Equal(t, 0, matches, "Template should not contain deprecated patterns")
    
    // GREEN: Should contain expected static content
    expectedContent := "Manage fabric deployments"
    require.Contains(t, templateContent, expectedContent)
}
```

### 4. End-to-End Workflow Testing Pattern
**Purpose**: Validate complete user workflows with browser automation

```typescript
// Pattern: Complete workflow validation with Playwright
test.describe('Complete Workflow Validation', () => {
  test('should complete repository creation to fabric sync workflow', async ({ page }) => {
    // RED Phase: Verify initial empty state
    await page.goto('/repositories');
    const initialCount = await page.locator('.repository-count').textContent();
    expect(initialCount).toBe('0');
    
    // GREEN Phase: Complete workflow
    await createRepository(page, testRepositoryData);
    await createFabric(page, testFabricData);
    await syncFabricWithRepository(page);
    
    // REFACTOR Phase: Validate end state
    const finalCount = await page.locator('.repository-count').textContent();
    expect(finalCount).toBe('1');
    
    const syncStatus = await page.locator('.sync-status').textContent();
    expect(syncStatus).toContain('Synced');
  });
});
```

## Evidence Requirements

### Quantitative Metrics
Every test must provide measurable evidence:

```yaml
Performance_Requirements:
  api_response_time: <200ms
  database_query_time: <50ms
  page_load_time: <2s
  memory_usage: <100MB baseline

Coverage_Requirements:
  unit_test_coverage: >90%
  integration_coverage: 100% API endpoints
  e2e_coverage: 100% critical user journeys
  
Quality_Gates:
  service_restart_data_loss: 0% tolerance
  navigation_consistency: 100% single active link
  template_rendering: 100% success rate
```

### Failure Documentation
All RED phase failures must be documented with:

1. **Exact Error Messages**: Complete stack traces and error output
2. **Root Cause Analysis**: Technical explanation of why failure occurs
3. **Reproduction Steps**: Exact commands to reproduce the failure
4. **Success Criteria**: Specific metrics for GREEN phase validation

### Evidence Storage Locations
```
/docs/05-evidence/validation/
├── service-layer-validation/     # Service persistence evidence
├── navigation-validation/        # UI navigation evidence  
├── template-validation/          # Template rendering evidence
├── e2e-workflow-validation/      # End-to-end workflow evidence
└── performance-validation/       # Performance benchmark evidence
```

## Integration with Existing Framework

### Compatibility with Current Testing Structure
- **Unit Tests**: Existing Go tests enhanced with FORGE evidence requirements
- **Integration Tests**: Service layer tests with persistence validation
- **E2E Tests**: Playwright tests with workflow validation
- **Performance Tests**: Load testing with quantitative benchmarks

### CI/CD Integration
```yaml
FORGE_Pipeline:
  pre_commit:
    - unit_tests_with_coverage
    - integration_tests_fast
  
  pull_request:
    - full_test_suite
    - performance_validation
    - e2e_critical_paths
    
  merge_to_main:
    - comprehensive_validation
    - evidence_collection
    - quality_gate_validation
```

## Advanced FORGE Patterns

### Mutation Testing Integration
```go
// Pattern: Test quality validation through code mutation
func TestMutationCoverage(t *testing.T) {
    // Run mutations on production code
    mutationResults := runMutationTesting("./internal/services/")
    
    // Verify test suite detects mutations
    require.Greater(t, mutationResults.DetectionRate, 0.90, 
        "Test suite should detect >90% of code mutations")
}
```

### Property-Based Testing Integration
```go
// Pattern: Property validation with random inputs
func TestFabricProperties(t *testing.T) {
    quick.Check(func(name string, config FabricConfig) bool {
        fabric := CreateFabric(name, config)
        
        // Property: Every fabric should have valid UUID
        return isValidUUID(fabric.ID) && 
               fabric.Name == name &&
               fabric.Config.Equals(config)
    }, nil)
}
```

### Adversarial Testing Integration
```go
// Pattern: Security and resilience validation
func TestAdversarialInputs(t *testing.T) {
    adversarialInputs := []string{
        "'; DROP TABLE fabrics; --",
        "<script>alert('xss')</script>",
        strings.Repeat("A", 1000000), // Buffer overflow attempt
    }
    
    for _, input := range adversarialInputs {
        response := submitFormWithInput(input)
        require.NotEqual(t, 500, response.StatusCode, 
            "Should handle adversarial input gracefully")
    }
}
```

## Success Metrics and Validation

### FORGE TDD Effectiveness Metrics
- **Test-First Compliance**: 100% tests written before implementation
- **Evidence Quality**: All failures documented with root cause analysis
- **False Positive Rate**: <1% (vs historical "hundreds/thousands")
- **Regression Detection**: >95% of regressions caught by test suite
- **Implementation Speed**: 2.8x faster with proper test-first approach

### Quality Gate Enforcement
- **No Code Without Tests**: Zero tolerance for implementation before tests
- **Evidence-Based Completion**: Quantitative proof required for all claims
- **Cross-Validation**: Independent verification of test effectiveness
- **Performance Requirements**: All performance targets must be met

---

**🤖 Generated with Claude Code - FORGE TDD Methodology**  
*Evidence-Based Test-First Development for Enterprise Systems*  
*Zero tolerance for false completion claims*