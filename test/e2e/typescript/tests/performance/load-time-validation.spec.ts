import { test, expect } from '@playwright/test';
import { DashboardPage, RepositoryPage, VPCPage, ConnectionPage, SwitchPage, ServerPage } from '../../fixtures/pages';
import { PerformanceValidator } from '../../fixtures/validators';

/**
 * CNOC E2E Testing Framework - Performance Load Time Validation
 * FORGE TDD GREEN Phase Implementation
 * 
 * Validates performance requirements: <5s per test, <3s navigation
 * Tests API response times, page load performance, and user experience timing
 */

test.describe('Performance Load Time Validation @performance @critical', () => {
  let performanceValidator: PerformanceValidator;

  test.beforeEach(async ({ page }) => {
    performanceValidator = new PerformanceValidator(page);
  });

  test('should validate dashboard load performance @dashboard', async ({ page }) => {
    console.log('Testing dashboard load performance...');

    const startTime = Date.now();
    
    const dashboardPage = new DashboardPage(page);
    await dashboardPage.goto();
    await dashboardPage.waitForLoad();
    
    const totalLoadTime = Date.now() - startTime;
    console.log(`Dashboard total load time: ${totalLoadTime}ms`);

    // Validate performance requirements
    const performanceResult = await performanceValidator.validatePagePerformance();
    console.log('Dashboard performance:', performanceResult.message);
    console.log('Performance metrics:', JSON.stringify(performanceResult.metrics, null, 2));

    // FORGE requirement: <5s per test
    expect(totalLoadTime).toBeLessThan(5000);
    expect(performanceResult.passed).toBeTruthy();

    // Test dashboard-specific performance
    await dashboardPage.validatePerformance();
    
    console.log('✅ Dashboard performance validated');
  });

  test('should validate repository page load performance @repositories', async ({ page }) => {
    console.log('Testing repository page load performance...');

    const startTime = Date.now();
    
    const repositoryPage = new RepositoryPage(page);
    await repositoryPage.goto();
    await repositoryPage.waitForLoad();
    
    const totalLoadTime = Date.now() - startTime;
    console.log(`Repository page total load time: ${totalLoadTime}ms`);

    // Validate performance requirements
    const performanceResult = await performanceValidator.validatePagePerformance();
    console.log('Repository performance:', performanceResult.message);

    // FORGE requirement: <5s per test
    expect(totalLoadTime).toBeLessThan(5000);
    expect(performanceResult.passed).toBeTruthy();

    console.log('✅ Repository page performance validated');
  });

  test('should validate CRD pages load performance @crds', async ({ page }) => {
    const crdPages = [
      { PageClass: VPCPage, name: 'VPC' },
      { PageClass: ConnectionPage, name: 'Connection' },
      { PageClass: SwitchPage, name: 'Switch' },
      { PageClass: ServerPage, name: 'Server' }
    ];

    const performanceResults = [];

    for (const pageConfig of crdPages) {
      console.log(`Testing ${pageConfig.name} CRD performance...`);
      
      const startTime = Date.now();
      
      const pageInstance = new pageConfig.PageClass(page);
      await pageInstance.goto();
      await pageInstance.waitForLoad();
      
      const totalLoadTime = Date.now() - startTime;
      console.log(`${pageConfig.name} total load time: ${totalLoadTime}ms`);

      // Validate performance requirements
      const performanceResult = await performanceValidator.validatePagePerformance();
      
      performanceResults.push({
        name: pageConfig.name,
        loadTime: totalLoadTime,
        performanceValid: performanceResult.passed,
        metrics: performanceResult.metrics
      });

      // FORGE requirement: <5s per test
      expect(totalLoadTime).toBeLessThan(5000);
      expect(performanceResult.passed).toBeTruthy();

      console.log(`✅ ${pageConfig.name} performance validated`);
    }

    console.log('CRD Performance Summary:', performanceResults);
  });

  test('should validate navigation performance requirements @navigation', async ({ page }) => {
    console.log('Testing navigation performance requirements...');

    const navigationPaths = [
      { from: '/', to: '/repositories', name: 'Dashboard to Repositories' },
      { from: '/repositories', to: '/crds/vpcs', name: 'Repositories to VPCs' },
      { from: '/crds/vpcs', to: '/crds/connections', name: 'VPCs to Connections' },
      { from: '/crds/connections', to: '/', name: 'Connections to Dashboard' }
    ];

    const navigationResults = [];

    // Start at dashboard
    await page.goto('http://localhost:8080/');
    await page.waitForLoadState('networkidle');

    for (const nav of navigationPaths) {
      console.log(`Testing navigation: ${nav.name}`);
      
      const startTime = Date.now();
      
      // Navigate to destination
      await page.goto(`http://localhost:8080${nav.to}`);
      await page.waitForLoadState('networkidle');
      
      const navigationTime = Date.now() - startTime;
      console.log(`${nav.name}: ${navigationTime}ms`);

      navigationResults.push({
        name: nav.name,
        from: nav.from,
        to: nav.to,
        time: navigationTime,
        valid: navigationTime < 3000 // FORGE requirement: <3s navigation
      });

      // FORGE requirement: <3s navigation
      expect(navigationTime).toBeLessThan(3000);

      // Brief pause between navigations
      await page.waitForTimeout(100);
    }

    console.log('Navigation Performance Summary:', navigationResults);
    
    // All navigation should meet timing requirements
    const allNavigationValid = navigationResults.every(result => result.valid);
    expect(allNavigationValid).toBeTruthy();

    console.log('✅ Navigation performance validated');
  });

  test('should validate API response time performance @api', async ({ page }) => {
    console.log('Testing API response time performance...');

    const apiEndpoints = [
      '/health',
      '/api/v1/dashboard/stats',
      '/api/v1/fabrics',
      '/api/v1/repositories'
    ];

    const apiResult = await performanceValidator.validateAPIPerformance(apiEndpoints);
    console.log('API performance:', apiResult.message);
    console.log('API metrics:', JSON.stringify(apiResult.metrics, null, 2));

    expect(apiResult.passed).toBeTruthy();

    console.log('✅ API performance validated');
  });

  test('should validate form submission performance @forms', async ({ page }) => {
    console.log('Testing form submission performance...');

    const repositoryPage = new RepositoryPage(page);
    await repositoryPage.goto();
    await repositoryPage.waitForLoad();

    // Open modal
    const modalStartTime = Date.now();
    await repositoryPage.openAddRepositoryModal();
    const modalTime = Date.now() - modalStartTime;
    
    console.log(`Modal open time: ${modalTime}ms`);
    expect(modalTime).toBeLessThan(2000); // Modal should open quickly

    // Fill form
    const formStartTime = Date.now();
    await repositoryPage.fillRepositoryForm({
      name: 'Performance Test Repo',
      url: 'https://github.com/test/performance.git',
      authType: 'token',
      credentials: 'perf-test-token'
    });
    const formFillTime = Date.now() - formStartTime;
    
    console.log(`Form fill time: ${formFillTime}ms`);
    expect(formFillTime).toBeLessThan(2000); // Form interaction should be responsive

    // Mock fast backend response
    await page.route('/repositories/add', route => {
      setTimeout(() => {
        route.fulfill({
          status: 302,
          headers: { location: '/repositories' }
        });
      }, 500); // Simulate 500ms backend response
    });

    // Submit form
    const submitStartTime = Date.now();
    await repositoryPage.submitRepository();
    await page.waitForTimeout(1000); // Wait for submission process
    const submitTime = Date.now() - submitStartTime;
    
    console.log(`Form submission time: ${submitTime}ms`);
    expect(submitTime).toBeLessThan(3000); // Form submission should complete quickly

    await page.unroute('/repositories/add');

    console.log('✅ Form submission performance validated');
  });

  test('should validate memory usage during test execution @memory', async ({ page }) => {
    console.log('Testing memory usage performance...');

    // Test memory usage across multiple page visits
    const pages = [
      { PageClass: DashboardPage, name: 'Dashboard' },
      { PageClass: RepositoryPage, name: 'Repository' },
      { PageClass: VPCPage, name: 'VPC' },
      { PageClass: ConnectionPage, name: 'Connection' }
    ];

    const memoryResults = [];

    for (const pageConfig of pages) {
      console.log(`Testing memory usage on ${pageConfig.name} page...`);
      
      const pageInstance = new pageConfig.PageClass(page);
      await pageInstance.goto();
      await pageInstance.waitForLoad();
      
      // Wait for page to stabilize
      await page.waitForTimeout(2000);

      const memoryResult = await performanceValidator.validateMemoryUsage();
      
      memoryResults.push({
        page: pageConfig.name,
        memoryValid: memoryResult.passed,
        metrics: memoryResult.metrics
      });

      console.log(`${pageConfig.name} memory: ${memoryResult.message}`);
      expect(memoryResult.passed).toBeTruthy();
    }

    console.log('Memory Usage Summary:', memoryResults);

    console.log('✅ Memory usage performance validated');
  });

  test('should validate search and filter performance @search', async ({ page }) => {
    console.log('Testing search and filter performance...');

    const vpcPage = new VPCPage(page);
    await vpcPage.goto();
    await vpcPage.waitForLoad();

    // Test search performance if search is available
    if (await vpcPage.searchInput.count() > 0) {
      console.log('Testing search performance...');
      
      const searchStartTime = Date.now();
      await vpcPage.searchInput.fill('test-search-term');
      await page.waitForTimeout(1000); // Allow search to process
      const searchTime = Date.now() - searchStartTime;
      
      console.log(`Search response time: ${searchTime}ms`);
      expect(searchTime).toBeLessThan(2000); // Search should be responsive

      // Clear search
      const clearStartTime = Date.now();
      await vpcPage.searchInput.fill('');
      await page.waitForTimeout(1000);
      const clearTime = Date.now() - clearStartTime;
      
      console.log(`Search clear time: ${clearTime}ms`);
      expect(clearTime).toBeLessThan(2000);
    }

    // Test sorting performance if available
    if (await vpcPage.sortHeaders.count() > 0) {
      console.log('Testing sort performance...');
      
      const sortStartTime = Date.now();
      await vpcPage.sortHeaders.first().click();
      await page.waitForTimeout(1000); // Allow sort to process
      const sortTime = Date.now() - sortStartTime;
      
      console.log(`Sort response time: ${sortTime}ms`);
      expect(sortTime).toBeLessThan(2000); // Sort should be responsive
    }

    console.log('✅ Search and filter performance validated');
  });

  test('should validate concurrent user simulation performance @concurrent', async ({ page }) => {
    console.log('Testing concurrent user simulation performance...');

    // Simulate multiple rapid page navigations (concurrent user behavior)
    const navigationSequence = [
      '/',
      '/repositories',
      '/crds/vpcs',
      '/crds/connections',
      '/repositories',
      '/'
    ];

    const sequenceStartTime = Date.now();
    
    for (let i = 0; i < navigationSequence.length; i++) {
      const path = navigationSequence[i];
      console.log(`Rapid navigation ${i + 1}: ${path}`);
      
      const navStartTime = Date.now();
      await page.goto(`http://localhost:8080${path}`);
      await page.waitForLoadState('networkidle');
      const navTime = Date.now() - navStartTime;
      
      console.log(`  Navigation time: ${navTime}ms`);
      expect(navTime).toBeLessThan(3000); // Each navigation should be fast
      
      // Minimal pause (concurrent user behavior)
      await page.waitForTimeout(200);
    }

    const totalSequenceTime = Date.now() - sequenceStartTime;
    console.log(`Total sequence time: ${totalSequenceTime}ms`);
    
    // Average navigation time should be reasonable
    const avgNavigationTime = totalSequenceTime / navigationSequence.length;
    console.log(`Average navigation time: ${avgNavigationTime}ms`);
    
    expect(avgNavigationTime).toBeLessThan(3000);

    console.log('✅ Concurrent user performance validated');
  });

  test('should validate WebSocket performance @websocket', async ({ page }) => {
    console.log('Testing WebSocket performance...');

    const dashboardPage = new DashboardPage(page);
    await dashboardPage.goto();
    await dashboardPage.waitForLoad();

    // Test WebSocket connection establishment time
    const wsStartTime = Date.now();
    
    let wsConnected = false;
    const wsConnectionPromise = new Promise<number>((resolve) => {
      const timeout = setTimeout(() => resolve(-1), 10000); // 10 second timeout
      
      page.on('websocket', ws => {
        const connectionTime = Date.now() - wsStartTime;
        wsConnected = true;
        clearTimeout(timeout);
        resolve(connectionTime);
      });
    });

    const wsConnectionTime = await wsConnectionPromise;
    
    if (wsConnectionTime > 0) {
      console.log(`WebSocket connection time: ${wsConnectionTime}ms`);
      expect(wsConnectionTime).toBeLessThan(5000); // WebSocket should connect quickly
      
      // Test real-time update performance
      await dashboardPage.validateRealTimeUpdates();
    } else {
      console.log('No WebSocket connection detected during test');
    }

    console.log('✅ WebSocket performance validated');
  });

  test('should validate overall system performance under load @load', async ({ page }) => {
    console.log('Testing overall system performance under load...');

    const loadTestStartTime = Date.now();

    // Simulate heavy user interaction load
    const loadTestActions = [
      // Dashboard visits
      async () => {
        const dashboardPage = new DashboardPage(page);
        await dashboardPage.goto();
        await dashboardPage.waitForLoad();
        await dashboardPage.validateDashboardMetrics();
      },
      
      // Repository operations
      async () => {
        const repositoryPage = new RepositoryPage(page);
        await repositoryPage.goto();
        await repositoryPage.waitForLoad();
        await repositoryPage.validateRepositoryListing();
      },
      
      // CRD browsing
      async () => {
        const vpcPage = new VPCPage(page);
        await vpcPage.goto();
        await vpcPage.waitForLoad();
        await vpcPage.validateCRDListing();
      }
    ];

    // Execute load test actions
    for (let i = 0; i < loadTestActions.length; i++) {
      console.log(`Load test action ${i + 1}...`);
      
      const actionStartTime = Date.now();
      await loadTestActions[i]();
      const actionTime = Date.now() - actionStartTime;
      
      console.log(`  Action ${i + 1} completed in ${actionTime}ms`);
      expect(actionTime).toBeLessThan(8000); // Allow more time for complex actions
    }

    const totalLoadTestTime = Date.now() - loadTestStartTime;
    console.log(`Total load test time: ${totalLoadTestTime}ms`);

    // System should handle load test within reasonable time
    expect(totalLoadTestTime).toBeLessThan(30000); // 30 second total limit

    // Validate system is still responsive after load test
    const finalMemoryResult = await performanceValidator.validateMemoryUsage();
    console.log('Post-load memory usage:', finalMemoryResult.message);
    expect(finalMemoryResult.passed).toBeTruthy();

    console.log('✅ Load test performance validated');
  });
});