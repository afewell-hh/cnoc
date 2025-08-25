# Playwright Test Writing Guide

## 🎯 Overview
Comprehensive guide for writing effective Playwright tests following FORGE TDD methodology and CNOC project standards.

**Methodology**: FORGE Red-Green-Refactor cycle  
**Standards**: TypeScript, data-testid selectors, evidence-based validation  
**Integration**: Bootstrap 5.3 UI components, WebSocket events, API validation  

## 🏗️ FORGE TDD Test Structure

### RED Phase - Write Failing Tests First
```typescript
import { test, expect } from '@playwright/test';

/**
 * FORGE TDD RED Phase - [Feature Name] Tests
 * 
 * GitHub Issue #XX: [Issue Description]
 * Priority: P0/P1/P2
 * 
 * Test Coverage:
 * - [Specific behavior 1]
 * - [Specific behavior 2] 
 * - [Specific behavior 3]
 */

test.describe('Feature Name @critical', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to starting state
    await page.goto('/');
    await page.waitForLoadState('networkidle');
    
    // Wait for WebSocket connections (if applicable)
    await page.waitForTimeout(2000);
  });

  test('should exhibit expected behavior - FAILING TEST', async ({ page }) => {
    // Arrange - Set up test conditions
    const element = page.locator('[data-testid="target-element"]');
    
    // Act - Perform user action
    await element.click();
    
    // Assert - Verify expected outcome (should fail initially)
    await expect(element).toHaveText('Expected Text');
    
    // Evidence collection
    console.log('Current state:', await element.textContent());
  });
});
```

### GREEN Phase - Implement Fix
After RED phase tests fail, implement the minimal code to make tests pass.

### REFACTOR Phase - Optimize
Once tests pass, refactor for maintainability without breaking tests.

## 📋 Test Writing Patterns

### Navigation Badge Testing
```typescript
test('should display correct badge counts', async ({ page }) => {
  // Test badges in sidebar navigation
  const badges = [
    { selector: '[data-testid="repositories-badge"]', name: 'Repositories' },
    { selector: '[data-testid="fabrics-badge"]', name: 'Fabrics' },
    { selector: '[data-testid="connections-badge"]', name: 'Connections' }
  ];

  for (const badge of badges) {
    const element = page.locator(badge.selector);
    
    if (await element.count() > 0) {
      await expect(element).toBeVisible();
      
      const badgeText = await element.textContent();
      console.log(`${badge.name} badge shows: "${badgeText}"`);
      
      // Validate badge count is numeric and reasonable
      const count = parseInt(badgeText || '0');
      expect(count).toBeGreaterThanOrEqual(0);
      expect(count).toBeLessThan(1000); // Sanity check
    }
  }
});
```

### Form Interaction Testing
```typescript
test('should handle repository form submission', async ({ page }) => {
  // Navigate to repository form
  await page.goto('/repositories');
  await page.click('button:has-text("Add Repository")');
  
  // Fill form fields
  await page.fill('input[name="name"]', 'Test Repository');
  await page.fill('input[name="url"]', 'https://github.com/test/repo.git');
  await page.selectOption('select[name="authType"]', 'none');
  
  // Submit form
  await page.click('button[type="submit"]');
  
  // Verify success
  await expect(page.locator('.alert-success')).toBeVisible();
  await expect(page.locator('.alert-success')).toContainText('Repository added successfully');
  
  // Verify in table
  await expect(page.locator('td:has-text("Test Repository")')).toBeVisible();
});
```

### WebSocket Event Testing
```typescript
test('should receive real-time updates via WebSocket', async ({ page }) => {
  // Monitor WebSocket messages
  const wsMessages: any[] = [];
  page.on('websocket', ws => {
    ws.on('framereceived', frame => {
      try {
        const data = JSON.parse(frame.payload as string);
        wsMessages.push(data);
        console.log('WebSocket message received:', data);
      } catch (e) {
        // Ignore non-JSON frames
      }
    });
  });

  // Perform action that should trigger WebSocket update
  await page.goto('/repositories');
  await page.click('button:has-text("Refresh")');
  
  // Wait for WebSocket messages
  await page.waitForTimeout(3000);
  
  // Verify WebSocket communication
  expect(wsMessages.length).toBeGreaterThan(0);
  
  // Verify message structure
  const updateMessage = wsMessages.find(msg => msg.type === 'repository_update');
  expect(updateMessage).toBeDefined();
});
```

### API Integration Testing
```typescript
test('should validate API consistency', async ({ page }) => {
  // Get API data
  const apiResponse = await page.request.get('/api/v1/dashboard/stats');
  expect(apiResponse.status()).toBe(200);
  
  const apiData = await apiResponse.json();
  console.log('API stats:', apiData);
  
  // Navigate to UI
  await page.goto('/dashboard');
  
  // Verify UI matches API data
  const repositoryCount = await page.locator('[data-testid="repository-count"]').textContent();
  expect(parseInt(repositoryCount || '0')).toBe(apiData.RepositoryCount);
  
  const fabricCount = await page.locator('[data-testid="fabric-count"]').textContent();
  expect(parseInt(fabricCount || '0')).toBe(apiData.FabricCount);
});
```

### State Transition Testing
```typescript
test('should transition from unconfigured to repository-only state', async ({ page }) => {
  // Verify initial unconfigured state
  await page.goto('/');
  await expect(page.locator('[data-testid="repositories-badge"]')).toHaveText('0');
  
  // Trigger state transition
  await page.goto('/repositories');
  await page.click('button:has-text("Add Repository")');
  
  // Fill and submit repository form
  await page.fill('input[name="name"]', 'First Repository');
  await page.fill('input[name="url"]', 'https://github.com/example/repo.git');
  await page.selectOption('select[name="authType"]', 'none');
  await page.click('button[type="submit"]');
  
  // Wait for transition to complete
  await page.waitForTimeout(5000);
  
  // Verify new repository-only state
  await page.goto('/');
  await expect(page.locator('[data-testid="repositories-badge"]')).toHaveText('1');
  
  // Verify repository appears in table
  await page.goto('/repositories');
  await expect(page.locator('td:has-text("First Repository")')).toBeVisible();
});
```

## 🔍 Selector Best Practices

### Preferred Selectors (Most Stable)
```typescript
// Data test attributes - most stable
page.locator('[data-testid="submit-button"]')
page.locator('[data-badge="repository-count"]')
page.locator('[data-table="repositories"]')

// Semantic HTML with text - good for user-facing elements
page.locator('button:has-text("Submit")')
page.locator('h1:has-text("Dashboard")')
page.locator('td:has-text("Test Repository")')
```

### Acceptable Selectors (Use When Needed)
```typescript
// Form elements with name attributes
page.locator('input[name="repository-name"]')
page.locator('select[name="auth-type"]')

// Bootstrap component classes (stable)
page.locator('.alert-success')
page.locator('.badge')
page.locator('.table')
```

### Avoid These Selectors (Brittle)
```typescript
// Avoid: CSS classes that may change
page.locator('.btn-primary.mt-3')

// Avoid: Generated IDs
page.locator('#dynamic-id-123')

// Avoid: Deep CSS selectors
page.locator('div > div > span.text-sm')
```

## 📊 Evidence Collection Patterns

### Screenshot Evidence
```typescript
test('should capture visual evidence', async ({ page }) => {
  // Before action
  await page.screenshot({ path: 'evidence/before-action.png' });
  
  // Perform action
  await page.click('[data-testid="submit-button"]');
  
  // After action
  await page.screenshot({ path: 'evidence/after-action.png' });
  
  // Specific element screenshot
  await page.locator('[data-testid="result-table"]').screenshot({ 
    path: 'evidence/result-table.png' 
  });
});
```

### Performance Evidence
```typescript
test('should collect performance metrics', async ({ page }) => {
  // Start timing
  const startTime = Date.now();
  
  // Perform action
  await page.goto('/dashboard');
  await page.waitForLoadState('networkidle');
  
  // Calculate timing
  const loadTime = Date.now() - startTime;
  console.log(`Dashboard load time: ${loadTime}ms`);
  
  // Validate performance baseline
  expect(loadTime).toBeLessThan(2000); // 2s baseline
  
  // Collect performance metrics
  const metrics = await page.evaluate(() => {
    return {
      loadTime: performance.now(),
      domContentLoaded: performance.timing.domContentLoadedEventEnd - performance.timing.navigationStart,
      firstPaint: performance.getEntriesByType('paint')[0]?.startTime
    };
  });
  
  console.log('Performance metrics:', metrics);
});
```

### API Response Evidence
```typescript
test('should collect API evidence', async ({ page }) => {
  // Intercept and log API calls
  page.on('response', response => {
    if (response.url().includes('/api/v1/')) {
      console.log(`API ${response.request().method()} ${response.url()}: ${response.status()}`);
    }
  });
  
  // Perform action that triggers API calls
  await page.goto('/dashboard');
  
  // Direct API validation
  const response = await page.request.get('/api/v1/dashboard/stats');
  const responseData = await response.json();
  
  console.log('API Response Evidence:', {
    status: response.status(),
    data: responseData,
    responseTime: response.timing()
  });
});
```

## 🚨 Error Handling Patterns

### Form Validation Testing
```typescript
test('should handle form validation errors', async ({ page }) => {
  await page.goto('/repositories');
  await page.click('button:has-text("Add Repository")');
  
  // Submit empty form to trigger validation
  await page.click('button[type="submit"]');
  
  // Verify validation errors appear
  await expect(page.locator('.field-error')).toBeVisible();
  await expect(page.locator('.field-error')).toContainText('Repository name is required');
  
  // Verify form not submitted
  await expect(page.locator('.alert-success')).not.toBeVisible();
});
```

### Network Error Testing
```typescript
test('should handle API failures gracefully', async ({ page }) => {
  // Mock API failure
  await page.route('/api/v1/repositories', route => {
    route.fulfill({ status: 500, body: 'Internal Server Error' });
  });
  
  await page.goto('/repositories');
  
  // Verify error message displayed
  await expect(page.locator('.alert-danger')).toBeVisible();
  await expect(page.locator('.alert-danger')).toContainText('Failed to load repositories');
  
  // Verify retry mechanism available
  await expect(page.locator('button:has-text("Retry")')).toBeVisible();
});
```

## 📏 Test Organization

### File Structure
```
tests/
├── navigation/
│   ├── badges.spec.ts         # Navigation badge tests
│   └── routing.spec.ts        # Page routing tests
├── dashboard/
│   ├── metrics.spec.ts        # Dashboard statistics
│   └── widgets.spec.ts        # Dashboard components
├── repositories/
│   ├── management.spec.ts     # CRUD operations
│   └── validation.spec.ts     # Form validation
└── integration/
    ├── api-consistency.spec.ts # API-UI consistency
    └── state-transitions.spec.ts # State changes
```

### Test Naming Conventions
- **Files**: `feature-name.spec.ts`
- **Describe blocks**: `Feature Name @critical`
- **Test names**: `should [expected behavior]`
- **Tags**: `@critical` (P0), `@regression` (P1), `@enhancement` (P2)

### Setup and Teardown
```typescript
test.describe('Repository Management', () => {
  test.beforeEach(async ({ page }) => {
    // Reset to clean state
    await page.goto('/repositories');
    await page.waitForLoadState('networkidle');
  });
  
  test.afterEach(async ({ page }) => {
    // Clean up test data (if needed)
    // Note: Generally avoid cleanup in favor of isolated test data
  });
});
```

---
*Test Framework: Playwright ^1.40.0 with TypeScript*  
*Last Updated: 2025-08-25*  
*Methodology: FORGE TDD with evidence-based validation*