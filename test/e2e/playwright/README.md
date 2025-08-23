# CNOC Playwright E2E Testing Guide

## 🎯 Purpose
Comprehensive browser-level end-to-end testing to eliminate "death by 1000 papercuts" - the small GUI issues that compound into major operational problems.

## 📍 Location & Structure
```
/home/ubuntu/cc/cnoc/test/e2e/playwright/
├── README.md                    # This guide
├── package.json                 # NPM dependencies and scripts
├── playwright.config.ts         # Playwright configuration
├── tests/                       # Test suites organized by feature
│   ├── navigation/             
│   │   └── badges.spec.ts      # Navigation badge system tests
│   ├── dashboard/
│   │   └── metrics.spec.ts     # Dashboard metrics validation
│   └── repositories/
│       └── management.spec.ts  # Repository CRUD operations
└── test-results/               # Test execution results
    ├── junit.xml              # JUnit format for CI
    └── results.json           # JSON format results
```

## 🚀 Quick Start

### Prerequisites
```bash
# Ensure CNOC server is running
./cnoc-server

# Install Playwright dependencies (first time only)
cd /home/ubuntu/cc/cnoc/test/e2e/playwright
npm install
npx playwright install --with-deps
```

### Running Tests
```bash
# Run all E2E tests
npm run test:e2e

# Run tests with visual browser (debugging)
npm run test:e2e:headed

# Run specific test suite
npm run test:e2e:badges        # Navigation badges only
npm run test:e2e:dashboard     # Dashboard tests only
npm run test:e2e:repository    # Repository tests only

# Run tests matching pattern
npx playwright test --grep "Navigation Badge"

# Debug mode (opens Playwright Inspector)
npm run test:e2e:debug
```

## 📝 Writing New Tests

### FORGE TDD Methodology
Follow the RED-GREEN-REFACTOR cycle:

1. **RED Phase**: Write failing tests first
2. **GREEN Phase**: Implement fixes to make tests pass
3. **REFACTOR Phase**: Optimize without breaking tests

### Test File Template
```typescript
import { test, expect } from '@playwright/test';

test.describe('Feature Name @critical', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to starting page
    await page.goto('/');
    await page.waitForLoadState('networkidle');
  });

  test('should perform expected behavior', async ({ page }) => {
    // Arrange - Set up test conditions
    const element = page.locator('[data-testid="element-id"]');
    
    // Act - Perform user actions
    await element.click();
    
    // Assert - Verify expected outcome
    await expect(element).toBeVisible();
    await expect(element).toHaveText('Expected Text');
  });
});
```

### Naming Conventions
- **Test Files**: `feature-name.spec.ts`
- **Test Suites**: Use `test.describe()` with clear feature names
- **Test Names**: Start with "should" and describe expected behavior
- **Tags**: Use `@critical` for P0 issues, `@regression` for regression tests

### Selector Best Practices
```typescript
// GOOD - Use data attributes for test stability
page.locator('[data-testid="submit-button"]')
page.locator('[data-badge="repository-count"]')

// ACCEPTABLE - Use semantic HTML when appropriate
page.locator('button:has-text("Submit")')
page.locator('h1:has-text("Dashboard")')

// AVOID - Brittle selectors that may change
page.locator('.btn-primary.mt-3')  // Classes may change
page.locator('#dynamic-id-123')     // IDs may be generated
```

## 🔍 Common Test Patterns

### Navigation Badge Validation
```typescript
// Check badge count
const badge = page.locator('[data-badge="repository-count"]');
await expect(badge).toHaveText('3');

// Verify updateSidebarCounts() function
await page.evaluate(() => window.updateSidebarCounts());
```

### Form Submission Testing
```typescript
// Fill and submit form
await page.fill('input[name="name"]', 'Test Repository');
await page.fill('input[name="url"]', 'https://github.com/test/repo.git');
await page.selectOption('select[name="authType"]', 'none');
await page.click('button[type="submit"]');

// Verify success
await expect(page.locator('.alert-success')).toBeVisible();
```

### WebSocket Testing
```typescript
// Monitor WebSocket messages
const wsMessages = [];
page.on('websocket', ws => {
  ws.on('framereceived', frame => {
    wsMessages.push(JSON.parse(frame.payload));
  });
});
```

### API Endpoint Testing
```typescript
// Test API response
const response = await page.request.get('/api/v1/stats');
const data = await response.json();
expect(data.RepositoryCount).toBe(3);
```

## 🎯 Testing Priorities

### P0 - Critical (Must Test)
- Navigation badge counts and updates
- Authentication and authorization
- Core CRUD operations (Create, Read, Update, Delete)
- Form validation and submission
- Critical error states

### P1 - Important
- Real-time WebSocket updates
- Responsive design breakpoints
- Pagination and filtering
- Search functionality
- Data consistency across pages

### P2 - Nice to Have
- Animation and transitions
- Accessibility features
- Browser compatibility edge cases
- Performance metrics

## 🐛 Debugging Tips

### Visual Debugging
```bash
# Run with headed browser to see what's happening
npm run test:e2e:headed

# Use debug mode for step-by-step execution
npm run test:e2e:debug
```

### Console Logging in Tests
```typescript
// Log element text
const text = await element.textContent();
console.log('Element text:', text);

// Log page URL
console.log('Current URL:', page.url());

// Take screenshot for debugging
await page.screenshot({ path: 'debug-screenshot.png' });
```

### Common Issues & Solutions

**Issue**: Tests timeout waiting for elements
```typescript
// Solution: Increase timeout or wait for specific conditions
await page.waitForSelector('[data-testid="element"]', { timeout: 10000 });
await page.waitForLoadState('networkidle');
```

**Issue**: Flaky tests due to timing
```typescript
// Solution: Use proper wait conditions
await page.waitForResponse('/api/v1/stats');
await page.waitForFunction(() => document.querySelector('.badge').textContent !== '0');
```

## 📊 Test Reports

### Viewing HTML Report
```bash
# After test run, view detailed HTML report
npm run test:e2e:report
```

### CI Integration
Test results are saved in standard formats:
- `test-results/junit.xml` - For CI systems
- `test-results/results.json` - For custom processing
- `playwright-report/` - HTML report with screenshots/videos

## 🔄 Maintenance

### Updating Playwright
```bash
# Update to latest version
npm update @playwright/test
npx playwright install --with-deps
```

### Test Cleanup
```bash
# Remove test artifacts
rm -rf test-results/ playwright-report/
```

## 📚 Resources

- [Playwright Documentation](https://playwright.dev/docs/intro)
- [FORGE TDD Methodology](/docs/02_development/symphony_orchestration_guide.md)
- [CNOC Architecture](/CLAUDE.md)
- [GitHub Issues](https://github.com/afewell-hh/cnoc/issues)

## 🤝 Contributing

When adding new tests:
1. Follow the established directory structure
2. Use consistent naming conventions
3. Add appropriate tags (@critical, @regression)
4. Update this README if adding new test categories
5. Ensure tests pass locally before committing
6. Include test updates with feature PRs

## 🚨 Important Notes

- **Server Dependency**: Tests require CNOC server running on http://localhost:8080
- **Browser Installation**: Microsoft Edge tests may fail if Edge is not installed (non-critical)
- **Parallel Execution**: Tests run in parallel by default for speed
- **Isolation**: Each test should be independent and not rely on other tests
- **Cleanup**: Tests should clean up any data they create

---
*Last Updated: 2025-08-23*
*Maintained by: CNOC Development Team*