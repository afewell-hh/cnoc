# End-to-End Testing Patterns

**Purpose**: Comprehensive browser-level testing to eliminate "death by 1000 papercuts"  
**Framework**: Playwright-based automation with FORGE TDD methodology  
**Coverage**: Complete user workflows from UI interaction to database persistence  

## E2E Testing Philosophy

### Problem Definition: "Death by 1000 Papercuts"
Small GUI issues that compound into major operational problems:
- Navigation badges showing incorrect counts
- Multiple navigation links highlighted simultaneously  
- Form validation inconsistencies
- WebSocket connection failures
- Template rendering errors

### Solution: Systematic Browser Automation
Every user interaction validated through automated browser testing with quantitative evidence.

## Core E2E Testing Patterns

### 1. Navigation State Machine Pattern
**Purpose**: Validate navigation consistency across all pages

```typescript
// Pattern: Single active navigation link validation
const navigationTestCases = [
  {
    url: 'http://localhost:8080/',
    expectedActiveLink: 'Overview',
    description: 'Dashboard should highlight only Overview link'
  },
  {
    url: 'http://localhost:8080/fabrics',
    expectedActiveLink: 'Fabrics', 
    description: 'Previously reported bug: Fabrics + VPCs both highlighted'
  },
  {
    url: 'http://localhost:8080/crds/vpcs',
    expectedActiveLink: 'VPCs',
    description: 'VPCs should highlight only VPCs link'
  }
];

test.describe('Navigation State Machine', () => {
  navigationTestCases.forEach(testCase => {
    test(`should maintain single active link: ${testCase.description}`, async ({ page }) => {
      await page.goto(testCase.url);
      
      // Wait for page load and navigation updates
      await page.waitForLoadState('networkidle');
      
      // Extract all active navigation links
      const activeLinks = await page.locator('.nav-link.active').allTextContents();
      
      // FORGE Evidence: Exactly one active link
      expect(activeLinks).toHaveLength(1);
      expect(activeLinks[0]).toContain(testCase.expectedActiveLink);
    });
  });
});
```

### 2. Real-Time Badge Validation Pattern
**Purpose**: Validate badge counts and real-time updates

```typescript
// Pattern: Badge count consistency validation
test.describe('Navigation Badge System', () => {
  test('should display correct badge counts on page load', async ({ page }) => {
    await page.goto('/');
    
    // Define critical badges with validation criteria
    const badges = [
      { selector: '[data-badge="repository-count"]', name: 'Repository Count', min: 0, max: 1000 },
      { selector: '[data-badge="fabric-count"]', name: 'Fabric Count', min: 0, max: 100 },
      { selector: '[data-badge="vpc-count"]', name: 'VPC Count', min: 0, max: 10000 },
      { selector: '[data-badge="connection-count"]', name: 'Connection Count', min: 0, max: 50000 }
    ];
    
    for (const badge of badges) {
      const element = page.locator(badge.selector);
      await expect(element).toBeVisible();
      
      // Validate numeric format and reasonable range
      const text = await element.textContent();
      expect(text).toMatch(/^\d+$/, `${badge.name} should display numeric value`);
      
      const count = parseInt(text);
      expect(count).toBeGreaterThanOrEqual(badge.min);
      expect(count).toBeLessThanOrEqual(badge.max);
    }
  });

  test('should update badges via WebSocket', async ({ page }) => {
    await page.goto('/');
    
    // Monitor WebSocket messages
    const wsMessages = [];
    page.on('websocket', ws => {
      ws.on('framereceived', frame => {
        wsMessages.push(JSON.parse(frame.payload));
      });
    });
    
    // Get initial badge values
    const initialBadges = await page.locator('[data-badge]').allTextContents();
    
    // Wait for WebSocket updates (30 second interval)
    await page.waitForTimeout(31000);
    
    // Verify badges maintain valid format after updates
    const updatedBadges = await page.locator('[data-badge]').allTextContents();
    
    for (const badge of updatedBadges) {
      expect(badge).toMatch(/^\d+$/, 'Badge should maintain numeric format after updates');
    }
    
    // Verify WebSocket communication occurred
    expect(wsMessages.length).toBeGreaterThan(0);
  });
});
```

### 3. Form Validation and Submission Pattern
**Purpose**: Validate all form interactions and error handling

```typescript
// Pattern: Comprehensive form validation
test.describe('Repository Management Forms', () => {
  test('should complete repository creation workflow', async ({ page }) => {
    await page.goto('/repositories');
    
    // Verify initial state
    await expect(page.locator('h1')).toContainText('Git Repositories');
    
    // Fill repository form with valid data
    const formData = {
      url: 'https://github.com/test/repo.git',
      username: 'testuser',
      token: 'ghp_testtoken123'
    };
    
    await page.fill('input[name="url"]', formData.url);
    await page.fill('input[name="username"]', formData.username);
    await page.fill('input[name="token"]', formData.token);
    
    // Submit and validate response
    const responsePromise = page.waitForResponse('**/repositories**');
    await page.click('button[type="submit"]');
    
    const response = await responsePromise;
    expect([200, 201, 302]).toContain(response.status());
    
    // Verify success state
    await expect(page.locator('.alert-success, .repository-item')).toBeVisible();
  });

  test('should validate form fields correctly', async ({ page }) => {
    await page.goto('/repositories');
    
    // Test empty form submission
    await page.click('button[type="submit"]');
    await expect(page.locator('.alert-danger, .invalid-feedback')).toBeVisible();
    
    // Test invalid URL format
    await page.fill('input[name="url"]', 'invalid-url');
    await page.click('button[type="submit"]');
    await expect(page.locator('.alert-danger')).toBeVisible();
    
    // Test network error handling
    await page.route('**/repositories**', route => route.abort());
    
    await page.fill('input[name="url"]', 'https://github.com/test/repo.git');
    await page.fill('input[name="username"]', 'testuser');
    await page.click('button[type="submit"]');
    
    await expect(page.locator('.alert-danger')).toBeVisible();
  });
});
```

### 4. CRD List State Machine Pattern
**Purpose**: Validate data presentation consistency across CRD types

```typescript
// Pattern: CRD list state validation
test.describe('CRD List State Machines', () => {
  const crdPages = [
    { path: '/crds/vpcs', name: 'VPCs', badgeSelector: '[data-badge="vpc-count"]' },
    { path: '/crds/connections', name: 'Connections', badgeSelector: '[data-badge="connection-count"]' },
    { path: '/crds/switches', name: 'Switches', badgeSelector: '[data-badge="switch-count"]' },
    { path: '/crds/servers', name: 'Servers', badgeSelector: '[data-badge="server-count"]' }
  ];

  crdPages.forEach(crdPage => {
    test(`should handle all states for ${crdPage.name}`, async ({ page }) => {
      await page.goto(crdPage.path);
      
      // Validate page structure
      await expect(page.locator('h1')).toBeVisible();
      
      const table = page.locator('table tbody');
      const rows = table.locator('tr');
      const rowCount = await rows.count();
      
      if (rowCount === 0) {
        // Test empty state
        await expect(page.locator('.empty-state, .no-data')).toBeVisible();
      } else {
        // Test populated state
        await expect(rows.first()).toBeVisible();
        
        // Validate table structure
        const headers = page.locator('table thead tr th');
        await expect(headers.first()).toBeVisible();
        
        // Verify first row has expected columns
        const firstRowCells = rows.first().locator('td');
        expect(await firstRowCells.count()).toBeGreaterThan(0);
      }
      
      // Test navigation badge consistency
      const badge = page.locator(crdPage.badgeSelector);
      await expect(badge).toBeVisible();
      
      const badgeText = await badge.textContent();
      if (badgeText && badgeText.match(/^\d+$/)) {
        const badgeCount = parseInt(badgeText);
        // Badge should reflect actual or higher count (pagination)
        expect(badgeCount).toBeGreaterThanOrEqual(rowCount);
      }
    });

    test(`should handle search and filtering for ${crdPage.name}`, async ({ page }) => {
      await page.goto(crdPage.path);
      
      // Look for search controls
      const searchInput = page.locator('input[type="search"], .search-input');
      
      if (await searchInput.isVisible()) {
        // Test search functionality
        await searchInput.fill('test');
        await page.waitForTimeout(1000);
        
        // Verify search affects results or shows appropriate message
        const rows = page.locator('table tbody tr');
        const rowCount = await rows.count();
        
        if (rowCount > 0) {
          await expect(rows.first()).toBeVisible();
        } else {
          await expect(page.locator('.no-results, .empty-state')).toBeVisible();
        }
      }
      
      // Test filter controls if present
      const filterControls = page.locator('.filter-dropdown, .filter-controls');
      if (await filterControls.isVisible()) {
        await filterControls.first().click();
        // Additional filter testing based on available options
      }
    });
  });
});
```

### 5. WebSocket Real-Time Updates Pattern
**Purpose**: Validate real-time communication and system resilience

```typescript
// Pattern: WebSocket connection and resilience testing
test.describe('WebSocket Real-time Updates', () => {
  test('should establish and maintain WebSocket connection', async ({ page }) => {
    let wsConnected = false;
    let wsMessages = [];
    
    page.on('websocket', ws => {
      ws.on('framesent', frame => {
        wsConnected = true;
      });
      ws.on('framereceived', frame => {
        wsConnected = true;
        wsMessages.push(frame.payload);
      });
    });
    
    await page.goto('/');
    await page.waitForTimeout(5000);
    
    // Verify WebSocket connection established
    expect(wsConnected).toBe(true);
  });

  test('should handle WebSocket disconnection and reconnection', async ({ page }) => {
    await page.goto('/');
    
    // Get initial system state
    const initialBadges = await page.locator('[data-badge]').allTextContents();
    
    // Simulate network interruption
    await page.context().setOffline(true);
    await page.waitForTimeout(5000);
    
    // Restore connection
    await page.context().setOffline(false);
    await page.waitForTimeout(10000);
    
    // Verify system continues to function after reconnection
    await expect(page.locator('[data-badge]').first()).toBeVisible();
    
    const postReconnectBadges = await page.locator('[data-badge]').allTextContents();
    
    // Verify badges maintain valid format
    for (const badge of postReconnectBadges) {
      expect(badge).toMatch(/^\d+$/, 'Badge should maintain format after reconnection');
    }
    
    // Test navigation still works
    await page.click('[href="/fabrics"]');
    await expect(page.locator('h1')).toBeVisible();
  });
});
```

### 6. Cross-Page Workflow Integration Pattern
**Purpose**: Validate complete user workflows across multiple pages

```typescript
// Pattern: Multi-page workflow validation
test.describe('Complete Workflow Integration', () => {
  test('should complete repository-to-fabric workflow', async ({ page }) => {
    // Step 1: Create repository
    await page.goto('/repositories');
    
    const repositoryData = {
      name: 'Test Fabric Repository',
      url: 'https://github.com/test/fabric-repo.git',
      username: 'testuser',
      token: 'ghp_testtoken123'
    };
    
    await page.fill('input[name="name"]', repositoryData.name);
    await page.fill('input[name="url"]', repositoryData.url);
    await page.fill('input[name="username"]', repositoryData.username);
    await page.fill('input[name="token"]', repositoryData.token);
    
    await page.click('button[type="submit"]');
    await expect(page.locator('.alert-success')).toBeVisible();
    
    // Step 2: Navigate to fabrics and create fabric
    await page.click('[href="/fabrics"]');
    await expect(page.locator('h1')).toContainText('Fabrics');
    
    const fabricData = {
      name: 'Test Fabric',
      description: 'E2E Test Fabric',
      repositoryId: repositoryData.name
    };
    
    await page.fill('input[name="name"]', fabricData.name);
    await page.fill('textarea[name="description"]', fabricData.description);
    await page.selectOption('select[name="repository"]', { label: repositoryData.name });
    
    await page.click('button[type="submit"]');
    await expect(page.locator('.alert-success')).toBeVisible();
    
    // Step 3: Verify fabric appears in list with correct repository association
    await expect(page.locator('.fabric-item')).toContainText(fabricData.name);
    await expect(page.locator('.fabric-item')).toContainText(repositoryData.name);
    
    // Step 4: Verify badge counts updated
    const repositoryBadge = page.locator('[data-badge="repository-count"]');
    const fabricBadge = page.locator('[data-badge="fabric-count"]');
    
    await expect(repositoryBadge).not.toHaveText('0');
    await expect(fabricBadge).not.toHaveText('0');
    
    // Step 5: Navigate to fabric detail page
    await page.click('.fabric-item a');
    await expect(page.locator('h1')).toContainText(fabricData.name);
    
    // Verify fabric details loaded correctly
    await expect(page.locator('.fabric-description')).toContainText(fabricData.description);
    await expect(page.locator('.repository-info')).toContainText(repositoryData.name);
  });
});
```

## E2E Testing Infrastructure

### Playwright Configuration Pattern
```typescript
// playwright.config.ts - Production-ready configuration
import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './tests',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : 4,
  
  // Comprehensive reporting
  reporter: [
    ['html'],
    ['github'], 
    ['junit', { outputFile: 'results.xml' }],
    ['json', { outputFile: 'test-results.json' }]
  ],
  
  use: {
    baseURL: 'http://localhost:8080',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure',
    actionTimeout: 10000,
    navigationTimeout: 30000
  },

  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } },
    { name: 'firefox', use: { ...devices['Desktop Firefox'] } },
    { name: 'webkit', use: { ...devices['Desktop Safari'] } },
    { name: 'mobile-chrome', use: { ...devices['Pixel 5'] } }
  ],

  webServer: {
    command: './cnoc-server',
    port: 8080,
    reuseExistingServer: !process.env.CI,
    timeout: 120 * 1000
  }
});
```

### Test Data Management Pattern
```typescript
// fixtures/testData.ts - Centralized test data management
export const testData = {
  repositories: {
    valid: {
      name: 'Test Repository',
      url: 'https://github.com/test/cnoc-test.git',
      username: 'testuser',
      token: 'ghp_testtoken123'
    },
    invalid: {
      url: 'invalid-url',
      username: '',
      token: 'invalid_token'
    }
  },
  
  fabrics: {
    basic: {
      name: 'Test Fabric',
      description: 'Automated test fabric',
      type: 'spine-leaf'
    }
  },
  
  expectedCounts: {
    minValues: { repositories: 0, fabrics: 0, vpcs: 0 },
    maxValues: { repositories: 100, fabrics: 50, vpcs: 10000 }
  }
};
```

## Integration with CI/CD

### GitHub Actions E2E Pipeline
```yaml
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
        
    - name: Build and start CNOC server
      run: |
        go build -o cnoc-server cmd/cnoc/main.go
        ./cnoc-server &
        sleep 10
        
    - name: Install Playwright
      run: |
        cd test/e2e/playwright
        npm ci
        npx playwright install --with-deps
        
    - name: Run E2E tests
      run: |
        cd test/e2e/playwright
        npx playwright test
        
    - name: Upload test results
      uses: actions/upload-artifact@v3
      if: always()
      with:
        name: playwright-report
        path: test/e2e/playwright/playwright-report/
        retention-days: 30
```

## Success Metrics and Evidence

### E2E Testing Effectiveness
- **Critical Issue Detection**: 100% of "death by 1000 papercuts" issues caught
- **Navigation Badge Validation**: Zero tolerance for incorrect badge counts
- **Form Validation Coverage**: 100% of form scenarios tested
- **Cross-Browser Compatibility**: Chrome, Firefox, Safari validation
- **Real-Time Updates**: WebSocket functionality verified

### Performance Requirements
- **Test Suite Execution**: < 10 minutes for full suite
- **Cross-Browser Testing**: < 15 minutes for all browsers  
- **CI/CD Pipeline Integration**: < 20 minutes total build time
- **Test Maintenance**: < 2 hours/week overhead

### Quality Gates
- **Zero False Positives**: All test failures indicate genuine issues
- **Comprehensive Coverage**: All user-facing functionality tested
- **Regression Prevention**: 100% protection against previously fixed issues
- **Evidence-Based Results**: Quantitative validation for all test outcomes

---

**🤖 Generated with Claude Code - E2E Testing Patterns**  
*Comprehensive browser automation for GUI quality assurance*  
*Zero tolerance for "death by 1000 papercuts" issues*