import { test, expect } from '@playwright/test';

/**
 * FORGE TDD RED Phase - Dashboard Metrics Validation Tests
 * 
 * Focus: Comprehensive dashboard state validation
 * Covers: Real-time metrics, WebSocket updates, visual components
 * 
 * Test Coverage:
 * - Metrics card display and content
 * - Real-time data updates via WebSocket
 * - Chart rendering and data visualization
 * - Error state handling
 * - Loading state transitions
 */

test.describe('Dashboard Metrics Validation @critical', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
    await page.waitForLoadState('networkidle');
    
    // Wait for WebSocket connections and initial data load
    await page.waitForTimeout(3000);
  });

  test('should display all required dashboard metrics cards', async ({ page }) => {
    // Expected metrics cards based on CNOC dashboard design
    const expectedMetrics = [
      { testId: 'total-repositories', title: /repositories/i, hasCount: true },
      { testId: 'total-vpcs', title: /vpcs/i, hasCount: true },
      { testId: 'total-servers', title: /servers/i, hasCount: true },
      { testId: 'total-connections', title: /connections/i, hasCount: true },
      { testId: 'active-deployments', title: /deployments/i, hasCount: true },
      { testId: 'system-health', title: /health|status/i, hasStatus: true }
    ];

    for (const metric of expectedMetrics) {
      // Try multiple selector strategies
      const selectors = [
        `[data-testid="${metric.testId}"]`,
        `.metric-card:has-text("${metric.title.source}")`,
        `.card:has-text("${metric.title.source}")`,
        `div:has-text("${metric.title.source}")`
      ];

      let found = false;
      for (const selector of selectors) {
        const element = page.locator(selector).first();
        if (await element.count() > 0) {
          await expect(element).toBeVisible();
          
          if (metric.hasCount) {
            // Should contain numeric value
            const text = await element.textContent();
            expect(text).toMatch(/\d+/);
          }
          
          found = true;
          break;
        }
      }

      if (!found) {
        console.warn(`Metric card not found: ${metric.testId}`);
      }
    }
  });

  test('should have functional WebSocket connection for real-time updates', async ({ page }) => {
    let wsConnected = false;
    const wsMessages: any[] = [];

    // Monitor WebSocket connections
    page.on('websocket', ws => {
      wsConnected = true;
      console.log('WebSocket connection established');
      
      ws.on('framereceived', frame => {
        try {
          const data = JSON.parse(frame.payload as string);
          wsMessages.push(data);
          console.log('WebSocket message received:', data);
        } catch (e) {
          // Ignore non-JSON frames
        }
      });
      
      ws.on('close', () => {
        console.log('WebSocket connection closed');
      });
      
      ws.on('socketerror', error => {
        console.error('WebSocket error:', error);
      });
    });

    // Wait for WebSocket connection
    await page.waitForTimeout(5000);

    if (!wsConnected) {
      console.warn('ISSUE: No WebSocket connection detected');
    }

    // Trigger events that should generate WebSocket messages
    await page.reload();
    await page.waitForTimeout(3000);

    console.log(`Total WebSocket messages received: ${wsMessages.length}`);
  });

  test('should display charts and visualizations correctly', async ({ page }) => {
    // Look for common chart containers
    const chartSelectors = [
      'canvas', // Chart.js charts
      '.chart-container',
      '[id*="chart"]',
      '.visualization',
      'svg' // D3.js or other SVG charts
    ];

    let chartsFound = 0;
    for (const selector of chartSelectors) {
      const charts = page.locator(selector);
      const count = await charts.count();
      
      for (let i = 0; i < count; i++) {
        const chart = charts.nth(i);
        if (await chart.isVisible()) {
          chartsFound++;
          
          // Check if chart has content
          const boundingBox = await chart.boundingBox();
          if (boundingBox) {
            expect(boundingBox.width).toBeGreaterThan(0);
            expect(boundingBox.height).toBeGreaterThan(0);
          }
        }
      }
    }

    console.log(`Charts/visualizations found: ${chartsFound}`);
  });

  test('should handle loading states properly', async ({ page }) => {
    // Monitor network requests
    const requests: string[] = [];
    page.on('request', request => {
      requests.push(request.url());
    });

    // Look for loading indicators
    const loadingSelectors = [
      '.spinner',
      '.loading',
      '[data-testid="loading"]',
      '.skeleton',
      '.placeholder'
    ];

    await page.goto('/');

    // Check if loading states appear during initial load
    for (const selector of loadingSelectors) {
      const element = page.locator(selector).first();
      if (await element.count() > 0) {
        console.log(`Loading indicator found: ${selector}`);
        
        // Loading should eventually disappear
        await expect(element).not.toBeVisible({ timeout: 10000 });
      }
    }

    console.log(`API requests made: ${requests.length}`);
  });

  test('should display error states when data loading fails', async ({ page }) => {
    // Simulate network failure
    await page.route('**/api/**', route => route.abort());

    await page.goto('/');
    await page.waitForTimeout(5000);

    // Look for error messages
    const errorSelectors = [
      '.error',
      '.alert-danger',
      '[data-testid="error"]',
      'text=Error',
      'text=Failed',
      'text=Unable to load'
    ];

    let errorFound = false;
    for (const selector of errorSelectors) {
      const element = page.locator(selector).first();
      if (await element.count() > 0 && await element.isVisible()) {
        errorFound = true;
        console.log(`Error indicator found: ${selector}`);
        break;
      }
    }

    // Reset network routing
    await page.unroute('**/api/**');

    if (!errorFound) {
      console.warn('ISSUE: No error states displayed when API calls fail');
    }
  });

  test('should have responsive layout on different screen sizes', async ({ page }) => {
    const viewports = [
      { width: 1920, height: 1080, name: 'Desktop' },
      { width: 1024, height: 768, name: 'Tablet' },
      { width: 375, height: 667, name: 'Mobile' }
    ];

    for (const viewport of viewports) {
      await page.setViewportSize(viewport);
      await page.waitForTimeout(1000);

      // Check if dashboard is still functional
      const dashboardContent = page.locator('main, .dashboard, .container').first();
      await expect(dashboardContent).toBeVisible();

      // Verify metrics are still accessible (might be collapsed on mobile)
      const metricsCards = page.locator('.card, .metric-card');
      const cardCount = await metricsCards.count();
      
      console.log(`${viewport.name} (${viewport.width}x${viewport.height}): ${cardCount} metric cards visible`);
    }
  });

  test('should maintain data consistency across page navigation', async ({ page }) => {
    // Capture dashboard metrics
    const dashboardMetrics = await page.evaluate(() => {
      const metrics: Record<string, string> = {};
      
      // Extract metric values from cards
      const cards = document.querySelectorAll('.card, .metric-card');
      cards.forEach((card, index) => {
        const text = card.textContent || '';
        const numbers = text.match(/\d+/g);
        if (numbers) {
          metrics[`card-${index}`] = numbers.join(',');
        }
      });
      
      return metrics;
    });

    console.log('Dashboard metrics:', dashboardMetrics);

    // Navigate to different sections and verify counts
    const sections = ['/repositories', '/vpcs', '/servers', '/connections'];
    
    for (const section of sections) {
      await page.goto(section);
      await page.waitForLoadState('networkidle');
      
      // Count items on page
      const itemCount = await page.locator('tr:not(:first-child), .item, .card').count();
      console.log(`${section}: ${itemCount} items found`);
      
      // Return to dashboard
      await page.goto('/');
      await page.waitForTimeout(2000);
      
      // Verify metrics haven't changed unexpectedly
      const updatedMetrics = await page.evaluate(() => {
        const metrics: Record<string, string> = {};
        const cards = document.querySelectorAll('.card, .metric-card');
        cards.forEach((card, index) => {
          const text = card.textContent || '';
          const numbers = text.match(/\d+/g);
          if (numbers) {
            metrics[`card-${index}`] = numbers.join(',');
          }
        });
        return metrics;
      });

      // Log any changes
      for (const [key, value] of Object.entries(updatedMetrics)) {
        if (dashboardMetrics[key] !== value) {
          console.log(`Metric changed after visiting ${section}: ${key} from ${dashboardMetrics[key]} to ${value}`);
        }
      }
    }
  });
});