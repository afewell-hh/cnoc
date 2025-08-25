# Playwright Troubleshooting Guide

## 🎯 Overview
Comprehensive troubleshooting guide for common Playwright testing issues in the CNOC project, with specific solutions for our Go backend + Bootstrap frontend architecture.

**Test Framework**: 456 Playwright tests  
**Common Issues**: Browser installation, timing, selectors, server connectivity  
**Debug Tools**: Playwright Inspector, trace viewer, screenshots  

## 🚨 Common Issues & Solutions

### Browser Installation Problems

#### Issue: Browser installation fails
```
Error: Failed to install browsers
```
**Solution**:
```bash
# Install system dependencies first
sudo apt-get update
sudo apt-get install -y \
  libnss3 libatk-bridge2.0-0 libdrm2 libxkbcommon0 \
  libxcomposite1 libxdamage1 libxrandr2 libgbm1 \
  libxss1 libasound2

# Clear existing installation and retry
rm -rf ~/.cache/ms-playwright/
npx playwright install --with-deps
```

#### Issue: Permission denied during installation
```
EACCES: permission denied, mkdir '/home/user/.cache/ms-playwright'
```
**Solution**:
```bash
# Fix permissions
sudo chown -R $USER:$USER ~/.cache/
mkdir -p ~/.cache/ms-playwright/

# Reinstall with correct permissions
npx playwright install
```

### Server Connection Issues

#### Issue: Tests fail with "Connection refused"
```
Error: connect ECONNREFUSED 127.0.0.1:8080
```
**Solutions**:
```bash
# 1. Verify CNOC server is running
ps aux | grep cnoc-server
./cnoc-server &

# 2. Check port availability
netstat -tlnp | grep 8080
sudo lsof -i :8080

# 3. Test direct connectivity
curl -f http://localhost:8080/api/v1/health

# 4. Update playwright config if needed
# baseURL: 'http://localhost:8080'
```

#### Issue: WebServer startup timeout
```
Error: Timed out waiting for 'http://localhost:8080' to become available
```
**Solution**:
```typescript
// In playwright.config.ts
export default defineConfig({
  webServer: {
    command: './cnoc-server',
    url: 'http://localhost:8080',
    timeout: 120 * 1000, // Increase timeout to 2 minutes
    reuseExistingServer: !process.env.CI
  }
});
```

### Test Timing Issues

#### Issue: Tests fail with timeout errors
```
Test timeout of 30000ms exceeded
```
**Solutions**:
```typescript
// 1. Increase specific test timeout
test('slow test', async ({ page }) => {
  test.setTimeout(60000); // 60 seconds
  // test code...
});

// 2. Wait for specific conditions instead of arbitrary timeouts
await page.waitForSelector('[data-testid="loaded-content"]');
await page.waitForResponse('/api/v1/dashboard/stats');
await page.waitForFunction(() => document.querySelector('.badge').textContent !== '0');

// 3. Use better waiting strategies
await page.waitForLoadState('networkidle');
await page.waitForLoadState('domcontentloaded');
```

#### Issue: Flaky tests due to race conditions
```
Element not found or timing issues
```
**Solutions**:
```typescript
// Wait for WebSocket connections
test.beforeEach(async ({ page }) => {
  await page.goto('/');
  await page.waitForLoadState('networkidle');
  
  // Wait for WebSocket to establish
  await page.waitForTimeout(2000);
  
  // Or wait for specific WebSocket indication
  await page.waitForFunction(() => 
    (window as any).websocketConnected === true
  );
});

// Use retry-friendly assertions
await expect(async () => {
  const badgeText = await page.locator('[data-testid="repo-badge"]').textContent();
  expect(parseInt(badgeText || '0')).toBeGreaterThan(0);
}).toPass({ timeout: 10000 });
```

### Selector Issues

#### Issue: Elements not found
```
Error: Locator not found: '[data-testid="submit-button"]'
```
**Solutions**:
```typescript
// 1. Check if element exists before interacting
const element = page.locator('[data-testid="submit-button"]');
if (await element.count() > 0) {
  await element.click();
}

// 2. Use more flexible selectors
// Instead of exact data-testid
page.locator('[data-testid="submit-button"]')
// Try partial match or text content
page.locator('button:has-text("Submit")')
page.locator('button[type="submit"]')

// 3. Debug selector issues
console.log('Available elements:', await page.locator('button').count());
console.log('Button texts:', await page.locator('button').allTextContents());
```

#### Issue: Stale or dynamic elements
```
Element is not attached to the DOM
```
**Solutions**:
```typescript
// Re-locate elements instead of storing references
// BAD:
const button = page.locator('button');
// ... other operations ...
await button.click(); // May be stale

// GOOD:
// ... other operations ...
await page.locator('button').click(); // Fresh location

// For dynamic content, wait for stability
await page.waitForFunction(() => {
  const table = document.querySelector('[data-table="repositories"]');
  return table && table.querySelectorAll('tr').length > 1;
});
```

### Form and Interaction Issues

#### Issue: Form submission fails
```
Form not submitted or validation errors not handled
```
**Solutions**:
```typescript
// Wait for form to be ready
await page.waitForSelector('form[data-form="add-repository"]');

// Fill fields individually with validation
await page.fill('input[name="name"]', 'Test Repo');
await page.waitForTimeout(100); // Allow validation

await page.fill('input[name="url"]', 'https://github.com/test/repo.git');
await page.waitForTimeout(100);

// Verify form state before submission
const submitButton = page.locator('button[type="submit"]');
await expect(submitButton).toBeEnabled();

// Submit and wait for response
await submitButton.click();
await page.waitForResponse('/api/v1/repositories');
```

#### Issue: Bootstrap modals not responding
```
Modal not opening or closing properly
```
**Solutions**:
```typescript
// Wait for modal to fully open
await page.click('button[data-bs-toggle="modal"]');
await page.waitForSelector('.modal.show', { state: 'visible' });

// Interact with modal content
await page.fill('.modal input[name="repository-name"]', 'Test');
await page.click('.modal button[type="submit"]');

// Wait for modal to close
await page.waitForSelector('.modal.show', { state: 'hidden' });
```

### WebSocket and Real-Time Issues

#### Issue: WebSocket events not captured
```
Real-time updates not working in tests
```
**Solutions**:
```typescript
// Properly set up WebSocket monitoring
test('should receive WebSocket updates', async ({ page }) => {
  const wsMessages: any[] = [];
  
  // Capture WebSocket frames
  page.on('websocket', ws => {
    console.log('WebSocket connection opened');
    
    ws.on('framereceived', frame => {
      try {
        const data = JSON.parse(frame.payload as string);
        wsMessages.push(data);
        console.log('WebSocket received:', data);
      } catch (e) {
        console.log('Non-JSON WebSocket frame:', frame.payload);
      }
    });
    
    ws.on('framesent', frame => {
      console.log('WebSocket sent:', frame.payload);
    });
  });
  
  // Perform actions that should trigger WebSocket
  await page.goto('/dashboard');
  await page.waitForTimeout(3000); // Allow WebSocket messages
  
  // Verify messages received
  expect(wsMessages.length).toBeGreaterThan(0);
});
```

### API Integration Issues

#### Issue: API mocking not working
```
Mocked responses not being used
```
**Solutions**:
```typescript
// Proper API mocking setup
test('should handle API errors', async ({ page }) => {
  // Mock before navigation
  await page.route('/api/v1/repositories', route => {
    route.fulfill({
      status: 500,
      contentType: 'application/json',
      body: JSON.stringify({ error: 'Internal Server Error' })
    });
  });
  
  await page.goto('/repositories');
  
  // Verify error handling
  await expect(page.locator('.alert-danger')).toBeVisible();
});

// Mock multiple endpoints
await page.route(/\/api\/v1\/.*/, route => {
  if (route.request().url().includes('/stats')) {
    route.fulfill({
      status: 200,
      body: JSON.stringify({ RepositoryCount: 0, FabricCount: 0 })
    });
  } else {
    route.continue();
  }
});
```

## 🔧 Debug Tools & Techniques

### Playwright Inspector
```bash
# Debug specific test
npx playwright test --debug tests/navigation/badges.spec.ts

# Debug with headed browser
npx playwright test --headed --slowMo=1000

# Debug from specific line
npx playwright test --debug-line=42
```

### Screenshots and Videos
```typescript
// Take screenshots at any point
await page.screenshot({ path: 'debug-screenshot.png' });

// Screenshot specific element
await page.locator('[data-testid="problem-element"]').screenshot({ 
  path: 'element-debug.png' 
});

// Configure automatic screenshots
// In playwright.config.ts
use: {
  screenshot: 'on-failure', // or 'on' for all tests
  video: 'retain-on-failure'
}
```

### Trace Debugging
```typescript
// Enable tracing in config
use: {
  trace: 'on-first-retry' // or 'on' for all tests
}

// View trace after test
npx playwright show-trace trace.zip
```

### Console Debugging
```typescript
// Log page console messages
page.on('console', msg => console.log('PAGE LOG:', msg.text()));

// Log page errors
page.on('pageerror', err => console.log('PAGE ERROR:', err.message));

// Evaluate JavaScript in page context
const pageState = await page.evaluate(() => {
  return {
    url: window.location.href,
    title: document.title,
    badgeCount: document.querySelector('[data-testid="repo-badge"]')?.textContent,
    wsConnected: (window as any).websocketConnected
  };
});
console.log('Page state:', pageState);
```

## 📊 Performance Debugging

### Slow Test Identification
```bash
# Run with slowMo to see timing
npx playwright test --slowMo=1000

# Profile test execution
npx playwright test --reporter=json > test-results.json
# Analyze JSON for slow tests
```

### Memory Issues
```typescript
// Monitor memory usage
test('memory-intensive test', async ({ page }) => {
  const initialMemory = await page.evaluate(() => {
    return (performance as any).memory?.usedJSHeapSize;
  });
  
  // Perform test operations
  
  const finalMemory = await page.evaluate(() => {
    return (performance as any).memory?.usedJSHeapSize;
  });
  
  console.log(`Memory usage: ${finalMemory - initialMemory} bytes`);
});
```

## 🚨 Emergency Debugging Checklist

When tests are completely broken:

1. **Server Status**:
   ```bash
   ./cnoc-server
   curl http://localhost:8080/api/v1/health
   ```

2. **Playwright Installation**:
   ```bash
   npx playwright install --force-reinstall
   npx playwright --version
   ```

3. **Test Environment**:
   ```bash
   rm -rf test-results/ playwright-report/
   npm ci
   ```

4. **Network Connectivity**:
   ```bash
   netstat -tlnp | grep 8080
   curl -v http://localhost:8080/
   ```

5. **Browser Processes**:
   ```bash
   pkill -f playwright
   pkill -f chromium
   ```

6. **Minimal Test**:
   ```typescript
   test('basic connectivity', async ({ page }) => {
     const response = await page.goto('/');
     expect(response?.status()).toBe(200);
   });
   ```

---
*Debug Tools: Playwright Inspector, Chrome DevTools, VS Code Integration*  
*Last Updated: 2025-08-25*  
*Server Stack: Go backend + Bootstrap 5.3 frontend*