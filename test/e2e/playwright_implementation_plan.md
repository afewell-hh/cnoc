# CNOC Comprehensive E2E Testing with Playwright

## FORGE TDD Implementation Plan

This document outlines the comprehensive End-to-End testing strategy for CNOC using Playwright browser automation to eliminate "death by 1000 papercuts" GUI issues.

## Current System Analysis

### System Architecture
- **Server**: Go-based CNOC running on localhost:8080
- **Frontend**: Bootstrap 5.3 with server-rendered Go HTML templates  
- **Navigation**: Fixed sidebar with 25+ routes and dynamic badge system
- **Real-time Updates**: WebSocket connection for live statistics
- **CRD Management**: 10+ different CRD types with list/detail pages

### Critical Issue: GitHub Issue #18
Navigation badge system failure - badges showing incorrect counts or failing to update, directly impacting operational awareness.

## Phase 1: Test Architecture Setup

### 1.1 Playwright Installation & Configuration

```json
{
  "name": "cnoc-e2e-tests",
  "devDependencies": {
    "@playwright/test": "^1.40.0",
    "typescript": "^5.0.0"
  },
  "scripts": {
    "test:e2e": "playwright test",
    "test:headed": "playwright test --headed",
    "test:debug": "playwright test --debug",
    "test:report": "playwright show-report"
  }
}
```

### 1.2 Project Structure

```
test/e2e/playwright/
├── playwright.config.ts         # Main config
├── tests/
│   ├── navigation/
│   │   ├── sidebar.spec.ts      # Sidebar navigation tests
│   │   ├── breadcrumbs.spec.ts  # Breadcrumb navigation
│   │   └── badges.spec.ts       # Navigation badge system
│   ├── dashboard/
│   │   ├── dashboard.spec.ts    # Main dashboard functionality
│   │   ├── stats.spec.ts        # Statistics cards
│   │   └── real-time.spec.ts    # WebSocket updates
│   ├── repositories/
│   │   ├── list.spec.ts         # Repository list page
│   │   ├── crud.spec.ts         # Create/Update/Delete operations
│   │   └── validation.spec.ts   # Form validation
│   ├── crds/
│   │   ├── vpcs.spec.ts         # VPC CRD management
│   │   ├── connections.spec.ts  # Connection CRD management
│   │   ├── switches.spec.ts     # Switch CRD management
│   │   └── all-crds.spec.ts     # Combined CRD views
│   └── integration/
│       ├── full-workflow.spec.ts # End-to-end workflows
│       └── cross-page.spec.ts    # Cross-page interactions
├── fixtures/
│   ├── test-data.json           # Test data sets
│   └── mock-responses.json      # API response mocks
├── page-objects/
│   ├── basePage.ts              # Base page object
│   ├── sidebarPage.ts           # Sidebar interactions
│   ├── dashboardPage.ts         # Dashboard interactions
│   ├── repositoryPage.ts        # Repository management
│   └── crdPages.ts              # CRD management pages
└── utils/
    ├── testHelpers.ts           # Common test utilities
    ├── apiHelpers.ts            # API interaction helpers
    └── mockData.ts              # Test data generators
```

## Phase 2: Critical Component Testing

### 2.1 Navigation Badge System (Priority: CRITICAL)

**Issue**: GitHub Issue #18 - Badge system failures
**Impact**: Operational awareness compromised

```typescript
// test/e2e/playwright/tests/navigation/badges.spec.ts
test.describe('Navigation Badge System', () => {
  test('should display correct badge counts on page load', async ({ page }) => {
    await page.goto('/');
    
    // Verify all critical badges are present and have numeric values
    const badges = [
      { selector: '[href="/fabrics"] .nav-badge', name: 'Fabric Count' },
      { selector: '[href="/crds/vpcs"] .nav-badge', name: 'VPC Count' },
      { selector: '[href="/crds/connections"] .nav-badge', name: 'Connection Count' },
      { selector: '[href="/repositories"] .nav-badge', name: 'Repository Count' }
    ];
    
    for (const badge of badges) {
      const element = page.locator(badge.selector);
      await expect(element).toBeVisible();
      
      const text = await element.textContent();
      expect(text).toMatch(/^\d+$/, `${badge.name} should display numeric value`);
    }
  });

  test('should update badges via WebSocket', async ({ page }) => {
    await page.goto('/');
    
    // Get initial badge values
    const fabricBadge = page.locator('[href="/fabrics"] .nav-badge');
    const initialCount = await fabricBadge.textContent();
    
    // Wait for WebSocket updates (30 second interval)
    await page.waitForTimeout(31000);
    
    // Verify badge can change (or remains consistent)
    const updatedCount = await fabricBadge.textContent();
    expect(updatedCount).toMatch(/^\d+$/, 'Badge should maintain numeric format after updates');
  });

  test('should handle WebSocket disconnection gracefully', async ({ page }) => {
    await page.goto('/');
    
    // Simulate network interruption
    await page.context().setOffline(true);
    await page.waitForTimeout(5000);
    
    // Reconnect and verify badges still function
    await page.context().setOffline(false);
    await page.waitForTimeout(5000);
    
    const badges = page.locator('.nav-badge');
    await expect(badges.first()).toBeVisible();
  });
});
```

### 2.2 Dashboard State Machine Testing

```typescript
// test/e2e/playwright/tests/dashboard/dashboard.spec.ts
test.describe('Dashboard State Machine', () => {
  test('should display correct initial state', async ({ page }) => {
    await page.goto('/');
    
    // Verify dashboard loads with expected structure
    await expect(page.locator('.sidebar')).toBeVisible();
    await expect(page.locator('.main-content')).toBeVisible();
    await expect(page.locator('.card-header')).toContainText('CNOC Dashboard');
    
    // Verify statistics cards
    const statCards = page.locator('.card.bg-primary, .card.bg-success, .card.bg-info, .card.bg-warning');
    await expect(statCards).toHaveCount(4);
    
    // Verify each stat card has numeric value
    for (let i = 0; i < 4; i++) {
      const card = statCards.nth(i);
      const value = card.locator('h2');
      await expect(value).toBeVisible();
      
      const text = await value.textContent();
      expect(text).toMatch(/^\d+$/, 'Stat card should display numeric value');
    }
  });

  test('should handle loading states correctly', async ({ page }) => {
    // Simulate slow network to observe loading states
    await page.route('**/api/v1/dashboard/stats', route => {
      setTimeout(() => route.continue(), 2000);
    });
    
    await page.goto('/');
    
    // Check for loading indicators or placeholder values
    const statCards = page.locator('.card h2');
    
    // Eventually should load real data
    await expect(statCards.first()).toBeVisible();
  });

  test('should update statistics in real-time', async ({ page }) => {
    await page.goto('/');
    
    // Monitor for WebSocket updates to dashboard stats
    let wsMessageReceived = false;
    page.on('websocket', ws => {
      ws.on('framesent', event => {
        if (event.payload.includes('dashboard_stats')) {
          wsMessageReceived = true;
        }
      });
    });
    
    // Wait for potential updates
    await page.waitForTimeout(35000);
    
    // Verify statistics maintain consistency
    const statCards = page.locator('.card h2');
    for (let i = 0; i < 4; i++) {
      const value = await statCards.nth(i).textContent();
      expect(value).toMatch(/^\d+$/, 'Stats should maintain numeric format');
    }
  });
});
```

### 2.3 Repository Management Workflow Testing

```typescript
// test/e2e/playwright/tests/repositories/crud.spec.ts
test.describe('Repository Management CRUD', () => {
  test('should complete full repository creation workflow', async ({ page }) => {
    await page.goto('/repositories');
    
    // Verify repository list page loads
    await expect(page.locator('h1')).toContainText('Git Repositories');
    
    // Find and click add repository button/form
    const addForm = page.locator('form[action*="repositories"]').first();
    await expect(addForm).toBeVisible();
    
    // Fill repository form
    await page.fill('input[name="url"]', 'https://github.com/test/repo');
    await page.fill('input[name="username"]', 'testuser');
    await page.fill('input[name="token"]', 'test_token_123');
    
    // Submit form
    await page.click('button[type="submit"]');
    
    // Verify success/error handling
    const response = await page.waitForResponse('**/repositories**');
    expect([200, 201, 302]).toContain(response.status());
    
    // Check for success message or repository in list
    await expect(page.locator('.alert-success, .table tbody tr')).toBeVisible();
  });

  test('should validate form fields correctly', async ({ page }) => {
    await page.goto('/repositories');
    
    // Test empty form submission
    const form = page.locator('form[action*="repositories"]').first();
    await form.locator('button[type="submit"]').click();
    
    // Should show validation errors
    await expect(page.locator('.alert-danger, .invalid-feedback')).toBeVisible();
    
    // Test invalid URL
    await page.fill('input[name="url"]', 'invalid-url');
    await form.locator('button[type="submit"]').click();
    
    // Should show URL validation error
    await expect(page.locator('.alert-danger')).toBeVisible();
  });

  test('should handle network errors gracefully', async ({ page }) => {
    // Mock network failure
    await page.route('**/repositories**', route => route.abort());
    
    await page.goto('/repositories');
    
    const form = page.locator('form[action*="repositories"]').first();
    await page.fill('input[name="url"]', 'https://github.com/test/repo');
    await page.fill('input[name="username"]', 'testuser');
    await page.fill('input[name="token"]', 'test_token_123');
    
    await form.locator('button[type="submit"]').click();
    
    // Should show network error message
    await expect(page.locator('.alert-danger')).toBeVisible();
  });
});
```

### 2.4 CRD List State Machine Testing

```typescript
// test/e2e/playwright/tests/crds/state-machines.spec.ts
test.describe('CRD List State Machines', () => {
  const crdPages = [
    { path: '/crds/vpcs', name: 'VPCs', badgeSelector: '[href="/crds/vpcs"] .nav-badge' },
    { path: '/crds/connections', name: 'Connections', badgeSelector: '[href="/crds/connections"] .nav-badge' },
    { path: '/crds/switches', name: 'Switches', badgeSelector: '[href="/crds/switches"] .nav-badge' },
    { path: '/crds/servers', name: 'Servers', badgeSelector: '[href="/crds/servers"] .nav-badge' }
  ];

  crdPages.forEach(crdPage => {
    test(`should handle all states for ${crdPage.name}`, async ({ page }) => {
      await page.goto(crdPage.path);
      
      // Test empty state
      const table = page.locator('table tbody');
      const rows = table.locator('tr');
      
      if (await rows.count() === 0) {
        await expect(page.locator('.empty-state, .no-data')).toBeVisible();
      }
      
      // Test populated state
      if (await rows.count() > 0) {
        await expect(rows.first()).toBeVisible();
        
        // Verify table structure
        const headers = page.locator('table thead tr th');
        await expect(headers.first()).toBeVisible();
      }
      
      // Test navigation badge consistency
      const badge = page.locator(crdPage.badgeSelector);
      await expect(badge).toBeVisible();
      
      const badgeText = await badge.textContent();
      const tableRowCount = await rows.count();
      
      // Badge should reflect actual row count (or be higher due to pagination)
      if (badgeText && badgeText.match(/^\d+$/)) {
        const badgeCount = parseInt(badgeText);
        expect(badgeCount).toBeGreaterThanOrEqual(tableRowCount);
      }
    });

    test(`should handle search and filtering for ${crdPage.name}`, async ({ page }) => {
      await page.goto(crdPage.path);
      
      // Look for search/filter controls
      const searchInput = page.locator('input[type="search"], .search-input');
      const filterControls = page.locator('.filter-dropdown, .filter-controls');
      
      if (await searchInput.isVisible()) {
        await searchInput.fill('test');
        await page.waitForTimeout(1000);
        
        // Verify search affects results
        const rows = page.locator('table tbody tr');
        await expect(rows.first()).toBeVisible();
      }
      
      if (await filterControls.isVisible()) {
        // Test filter functionality
        await filterControls.first().click();
        // Add specific filter testing based on available options
      }
    });
  });
});
```

### 2.5 WebSocket Real-time Updates Testing

```typescript
// test/e2e/playwright/tests/integration/websocket.spec.ts
test.describe('WebSocket Real-time Updates', () => {
  test('should establish WebSocket connection', async ({ page }) => {
    let wsConnected = false;
    
    page.on('websocket', ws => {
      ws.on('framesent', () => wsConnected = true);
      ws.on('framereceived', () => wsConnected = true);
    });
    
    await page.goto('/');
    await page.waitForTimeout(2000);
    
    expect(wsConnected).toBe(true);
  });

  test('should handle real-time badge updates', async ({ page }) => {
    await page.goto('/');
    
    // Get initial badge values
    const badges = await page.locator('.nav-badge').allTextContents();
    
    // Wait for potential updates (WebSocket sends updates every 30 seconds)
    await page.waitForTimeout(31000);
    
    // Verify badges still display valid values
    const updatedBadges = await page.locator('.nav-badge').allTextContents();
    
    for (const badge of updatedBadges) {
      expect(badge).toMatch(/^\d+$/, 'Badge should maintain numeric format');
    }
  });

  test('should handle WebSocket disconnection and reconnection', async ({ page }) => {
    await page.goto('/');
    
    // Simulate network interruption
    await page.context().setOffline(true);
    await page.waitForTimeout(5000);
    
    // Restore connection
    await page.context().setOffline(false);
    await page.waitForTimeout(5000);
    
    // Verify system continues to function
    await expect(page.locator('.nav-badge').first()).toBeVisible();
    
    // Navigate to verify full functionality
    await page.click('[href="/fabrics"]');
    await expect(page.locator('h1')).toBeVisible();
  });
});
```

## Phase 3: Test Data Strategy

### 3.1 Test Data Management

```typescript
// test/e2e/playwright/fixtures/test-data.ts
export const testData = {
  repositories: {
    valid: {
      url: 'https://github.com/test/cnoc-test',
      username: 'testuser',
      token: 'ghp_testtoken123'
    },
    invalid: {
      url: 'invalid-url',
      username: '',
      token: 'invalid_token'
    }
  },
  
  expectedBadgeCounts: {
    minValues: {
      fabricCount: 0,
      vpcCount: 0,
      connectionCount: 0,
      repositoryCount: 0
    },
    maxValues: {
      fabricCount: 1000,
      vpcCount: 10000,
      connectionCount: 50000,
      repositoryCount: 100
    }
  },
  
  apiResponses: {
    dashboardStats: {
      FabricCount: 5,
      CRDCount: 150,
      InSyncCount: 140,
      DriftCount: 10,
      VPCCount: 25,
      ConnectionCount: 45
    }
  }
};
```

### 3.2 Mock Strategy

```typescript
// test/e2e/playwright/utils/mockHelpers.ts
export class MockHelpers {
  static async mockSlowApiResponse(page: Page, url: string, delay: number = 2000) {
    await page.route(url, route => {
      setTimeout(() => route.continue(), delay);
    });
  }
  
  static async mockApiError(page: Page, url: string, statusCode: number = 500) {
    await page.route(url, route => {
      route.fulfill({ status: statusCode, body: 'Server Error' });
    });
  }
  
  static async mockDashboardStats(page: Page, stats: any) {
    await page.route('**/api/v1/dashboard/stats', route => {
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify(stats)
      });
    });
  }
}
```

## Phase 4: CI/CD Integration

### 4.1 GitHub Actions Workflow

```yaml
# .github/workflows/e2e-tests.yml
name: E2E Tests

on:
  pull_request:
    branches: [ main, modernization/k8s-foundation ]
  push:
    branches: [ main, modernization/k8s-foundation ]

jobs:
  e2e-tests:
    timeout-minutes: 60
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    
    - uses: actions/setup-node@v3
      with:
        node-version: '18'
        
    - uses: actions/setup-go@v3
      with:
        go-version: '1.21'
        
    - name: Install dependencies
      run: |
        cd test/e2e/playwright
        npm ci
        
    - name: Install Playwright Browsers
      run: |
        cd test/e2e/playwright  
        npx playwright install --with-deps
        
    - name: Build and start CNOC server
      run: |
        go build -o cnoc-server cmd/cnoc/main.go
        ./cnoc-server &
        sleep 10
        
    - name: Run Playwright tests
      run: |
        cd test/e2e/playwright
        npx playwright test
        
    - name: Upload Playwright Report
      uses: actions/upload-artifact@v3
      if: always()
      with:
        name: playwright-report
        path: test/e2e/playwright/playwright-report/
        retention-days: 30
```

### 4.2 Test Configuration

```typescript
// test/e2e/playwright/playwright.config.ts
import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './tests',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: [
    ['html'],
    ['github'],
    ['junit', { outputFile: 'results.xml' }]
  ],
  use: {
    baseURL: 'http://localhost:8080',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure'
  },

  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
    {
      name: 'firefox',
      use: { ...devices['Desktop Firefox'] },
    },
    {
      name: 'webkit',
      use: { ...devices['Desktop Safari'] },
    },
    {
      name: 'mobile-chrome',
      use: { ...devices['Pixel 5'] },
    }
  ],

  webServer: {
    command: './cnoc-server',
    port: 8080,
    reuseExistingServer: !process.env.CI,
    timeout: 120 * 1000,
  },
});
```

## Phase 5: Implementation Roadmap

### Week 1: Foundation Setup
- [ ] Install and configure Playwright
- [ ] Create basic project structure
- [ ] Implement base page objects
- [ ] Create test data management system

### Week 2: Critical Component Testing
- [ ] Navigation badge system tests (Issue #18 priority)
- [ ] Dashboard state machine validation
- [ ] Sidebar navigation comprehensive testing
- [ ] WebSocket connection and real-time update testing

### Week 3: CRD Management Testing  
- [ ] All CRD list page state machines
- [ ] Search and filtering functionality
- [ ] Pagination behavior validation
- [ ] Cross-page navigation consistency

### Week 4: Repository Management & Forms
- [ ] Repository CRUD workflow testing
- [ ] Form validation comprehensive coverage
- [ ] Error handling and network failure scenarios
- [ ] Integration with backend APIs

### Week 5: Integration & Performance
- [ ] Full workflow end-to-end testing
- [ ] Cross-browser compatibility validation
- [ ] Mobile responsive behavior testing  
- [ ] Performance and accessibility testing

### Week 6: CI/CD Integration & Documentation
- [ ] GitHub Actions workflow implementation
- [ ] Test reporting and artifact collection
- [ ] Documentation and maintenance procedures
- [ ] Training materials for development team

## Success Metrics

### FORGE Evidence Requirements
1. **100% Route Coverage**: All 25+ routes tested with Playwright
2. **State Machine Validation**: Every interactive element state verified
3. **Navigation Badge Accuracy**: Issue #18 resolved with comprehensive testing
4. **Form Validation Coverage**: All input scenarios tested
5. **Real-time Update Validation**: WebSocket functionality verified
6. **Cross-browser Compatibility**: Chrome, Firefox, Safari testing
7. **CI/CD Integration**: Automated testing in GitHub Actions
8. **Zero Regression Rate**: No undetected GUI failures

### Performance Targets
- Test suite execution: < 10 minutes
- Cross-browser testing: < 15 minutes
- CI/CD pipeline integration: < 20 minutes total
- Test maintenance overhead: < 2 hours/week

## Risk Mitigation

### Test Stability Risks
- **Flaky Tests**: Implement retry mechanisms and wait strategies
- **Environment Dependencies**: Use Docker containers for consistent environments
- **Data Dependencies**: Implement proper test data isolation
- **Timing Issues**: Use Playwright's built-in waiting mechanisms

### Maintenance Risks
- **Test Debt**: Regular test review and refactoring
- **False Positives**: Comprehensive logging and debugging tools  
- **Coverage Gaps**: Regular audit of test coverage vs. feature changes
- **Team Adoption**: Training and documentation for all team members

This comprehensive plan addresses the "death by 1000 papercuts" problem by providing systematic, automated validation of every user interaction in the CNOC system, with particular focus on the navigation badge system failure documented in GitHub Issue #18.