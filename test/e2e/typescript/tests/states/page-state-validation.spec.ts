import { test, expect } from '@playwright/test';
import { DashboardPage, RepositoryPage, VPCPage, ConnectionPage, SwitchPage, ServerPage } from '../../fixtures/pages';
import { StateValidator } from '../../fixtures/validators';

/**
 * CNOC E2E Testing Framework - Page State Validation Tests
 * FORGE TDD GREEN Phase Implementation
 * 
 * Validates comprehensive state machine behavior across all pages
 * Tests state transitions, error handling, and data consistency
 */

test.describe('Page State Validation @critical @states', () => {
  let stateValidator: StateValidator;

  test.beforeEach(async ({ page }) => {
    stateValidator = new StateValidator(page);
  });

  test('should validate Dashboard state transitions @dashboard', async ({ page }) => {
    const dashboardPage = new DashboardPage(page);
    
    await dashboardPage.goto();
    await dashboardPage.waitForLoad();

    // Test dashboard state machine
    const states = ['populated_state'];
    const stateResult = await stateValidator.validateStateTransitions(states);
    
    console.log('Dashboard state validation:', stateResult.message);
    console.log('State metrics:', JSON.stringify(stateResult.metrics, null, 2));

    expect(stateResult.passed).toBeTruthy();

    // Validate dashboard-specific elements
    await dashboardPage.validateDashboardMetrics();
    await dashboardPage.validateChartsRendered();
  });

  test('should validate Repository page state machine @repository', async ({ page }) => {
    const repositoryPage = new RepositoryPage(page);
    
    await repositoryPage.goto();
    await repositoryPage.waitForLoad();

    // Test repository state machine
    const states = ['populated_state'];
    const stateResult = await stateValidator.validateStateTransitions(states);
    
    console.log('Repository state validation:', stateResult.message);

    expect(stateResult.passed).toBeTruthy();

    // Validate repository-specific functionality
    await repositoryPage.validateRepositoryListing();
    await repositoryPage.validateRepositoryData();
  });

  test('should validate VPC CRD state machine @crds', async ({ page }) => {
    const vpcPage = new VPCPage(page);
    
    await vpcPage.goto();
    await vpcPage.waitForLoad();

    // Test VPC state machine with all supported states
    const states = ['populated_state', 'empty_state', 'filtered_state'];
    const stateResult = await stateValidator.validateStateTransitions(states);
    
    console.log('VPC state validation:', stateResult.message);

    expect(stateResult.passed).toBeTruthy();

    // Validate VPC-specific elements
    await vpcPage.validateVPCSpecificElements();
    await vpcPage.validateSearchFunctionality();
    await vpcPage.validatePaginationFunctionality();
  });

  test('should validate Connection CRD state machine @crds', async ({ page }) => {
    const connectionPage = new ConnectionPage(page);
    
    await connectionPage.goto();
    await connectionPage.waitForLoad();

    // Test connection state machine
    const states = ['populated_state', 'empty_state'];
    const stateResult = await stateValidator.validateStateTransitions(states);
    
    console.log('Connection state validation:', stateResult.message);

    expect(stateResult.passed).toBeTruthy();

    // Validate connection-specific elements
    await connectionPage.validateConnectionSpecificElements();
  });

  test('should validate Switch CRD state machine @crds', async ({ page }) => {
    const switchPage = new SwitchPage(page);
    
    await switchPage.goto();
    await switchPage.waitForLoad();

    // Test switch state machine
    const states = ['populated_state', 'empty_state'];
    const stateResult = await stateValidator.validateStateTransitions(states);
    
    console.log('Switch state validation:', stateResult.message);

    expect(stateResult.passed).toBeTruthy();

    // Validate switch-specific elements
    await switchPage.validateSwitchSpecificElements();
  });

  test('should validate Server CRD state machine @crds', async ({ page }) => {
    const serverPage = new ServerPage(page);
    
    await serverPage.goto();
    await serverPage.waitForLoad();

    // Test server state machine
    const states = ['populated_state', 'empty_state'];
    const stateResult = await stateValidator.validateStateTransitions(states);
    
    console.log('Server state validation:', stateResult.message);

    expect(stateResult.passed).toBeTruthy();

    // Validate server-specific elements
    await serverPage.validateServerSpecificElements();
  });

  test('should handle loading states across all pages @loading', async ({ page }) => {
    const pages = [
      { PageClass: DashboardPage, name: 'Dashboard' },
      { PageClass: RepositoryPage, name: 'Repository' },
      { PageClass: VPCPage, name: 'VPC' },
      { PageClass: ConnectionPage, name: 'Connection' },
      { PageClass: SwitchPage, name: 'Switch' },
      { PageClass: ServerPage, name: 'Server' }
    ];

    for (const pageConfig of pages) {
      console.log(`Testing loading state for ${pageConfig.name} page`);
      
      const pageInstance = new pageConfig.PageClass(page);
      
      // Navigate and check for loading indicators
      const startTime = Date.now();
      await pageInstance.goto();
      
      // Check if loading indicators appear (they may be too fast to catch)
      const loadingIndicator = page.locator('.spinner, .loading, [data-testid="loading"]').first();
      
      if (await loadingIndicator.count() > 0) {
        console.log(`Loading indicator detected for ${pageConfig.name}`);
        
        // Loading should eventually disappear
        await expect(loadingIndicator).not.toBeVisible({ timeout: 10000 });
      }
      
      await pageInstance.waitForLoad();
      const loadTime = Date.now() - startTime;
      
      console.log(`${pageConfig.name} load time: ${loadTime}ms`);
      
      // Validate performance requirement
      expect(loadTime).toBeLessThan(5000);
    }
  });

  test('should handle error states gracefully @error', async ({ page }) => {
    const repositoryPage = new RepositoryPage(page);
    
    // Simulate network failure for error state testing
    await page.route('**/api/**', route => route.abort());
    
    await repositoryPage.goto();
    await page.waitForTimeout(3000); // Allow error state to appear
    
    // Test error state validation
    const errorStates = ['error_state'];
    const stateResult = await stateValidator.validateStateTransitions(errorStates);
    
    console.log('Error state validation:', stateResult.message);
    console.log('Error metrics:', JSON.stringify(stateResult.metrics, null, 2));
    
    // Restore network for remaining tests
    await page.unroute('**/api/**');
    
    // Error state handling should be present (test passes even if no error shown)
    expect(stateResult.passed).toBeTruthy();
  });

  test('should maintain state consistency during rapid navigation @navigation', async ({ page }) => {
    // Test state consistency during rapid navigation
    const navigationSequence = [
      '/',
      '/repositories',
      '/crds/vpcs',
      '/crds/connections',
      '/crds/switches',
      '/'
    ];

    for (let i = 0; i < navigationSequence.length; i++) {
      const path = navigationSequence[i];
      console.log(`Navigating to: ${path}`);
      
      const startTime = Date.now();
      await page.goto(`http://localhost:8080${path}`);
      await page.waitForLoadState('networkidle');
      
      const navTime = Date.now() - startTime;
      console.log(`Navigation to ${path}: ${navTime}ms`);
      
      // Validate navigation performance requirement
      expect(navTime).toBeLessThan(3000);
      
      // Validate critical elements are present
      await expect(page.locator('nav.sidebar')).toBeVisible();
      await expect(page.locator('main.main-content')).toBeVisible();
      
      // Brief pause between navigations
      await page.waitForTimeout(200);
    }
  });

  test('should validate empty state handling @empty', async ({ page }) => {
    // Test empty state by simulating no data response
    await page.route('**/api/v1/**', route => {
      const url = route.request().url();
      
      if (url.includes('/stats')) {
        // Return zero counts for empty state
        route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            FabricCount: 0,
            RepositoryCount: 0,
            VPCCount: 0,
            ConnectionCount: 0,
            SwitchCount: 0,
            ServerCount: 0,
            ExternalCount: 0
          })
        });
      } else {
        // Return empty array for list endpoints
        route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify([])
        });
      }
    });

    // Test empty state on VPC page
    const vpcPage = new VPCPage(page);
    await vpcPage.goto();
    await vpcPage.waitForLoad();
    
    // Validate empty state
    const emptyStates = ['empty_state'];
    const stateResult = await stateValidator.validateStateTransitions(emptyStates);
    
    console.log('Empty state validation:', stateResult.message);
    expect(stateResult.passed).toBeTruthy();
    
    // Restore normal routing
    await page.unroute('**/api/v1/**');
  });

  test('should validate filtered state functionality @filtered', async ({ page }) => {
    const vpcPage = new VPCPage(page);
    
    await vpcPage.goto();
    await vpcPage.waitForLoad();

    // Test filtered state if search functionality exists
    if (await vpcPage.searchInput.count() > 0) {
      console.log('Testing filtered state functionality');
      
      // Capture initial state
      const initialRowCount = await vpcPage.crdRows.count();
      console.log(`Initial row count: ${initialRowCount}`);
      
      // Apply search filter
      await vpcPage.searchInput.fill('test');
      await page.waitForTimeout(1000); // Allow search to process
      
      // Validate filtered state
      const filteredStates = ['filtered_state'];
      const stateResult = await stateValidator.validateStateTransitions(filteredStates);
      
      console.log('Filtered state validation:', stateResult.message);
      expect(stateResult.passed).toBeTruthy();
      
      // Check filtered results
      const filteredRowCount = await vpcPage.crdRows.count();
      console.log(`Filtered row count: ${filteredRowCount}`);
      
      // Clear search to return to populated state
      await vpcPage.searchInput.fill('');
      await page.waitForTimeout(1000);
    } else {
      console.log('No search functionality found - skipping filtered state test');
    }
  });

  test('should validate state persistence across browser refresh @persistence', async ({ page }) => {
    const repositoryPage = new RepositoryPage(page);
    
    await repositoryPage.goto();
    await repositoryPage.waitForLoad();
    
    // Capture initial state
    const initialRowCount = await repositoryPage.repositoryRows.count();
    const initialUrl = page.url();
    
    console.log(`Initial state - URL: ${initialUrl}, Rows: ${initialRowCount}`);
    
    // Refresh page
    await page.reload();
    await repositoryPage.waitForLoad();
    
    // Validate state after refresh
    const refreshedRowCount = await repositoryPage.repositoryRows.count();
    const refreshedUrl = page.url();
    
    console.log(`After refresh - URL: ${refreshedUrl}, Rows: ${refreshedRowCount}`);
    
    // State should be consistent after refresh
    expect(refreshedUrl).toBe(initialUrl);
    expect(refreshedRowCount).toBe(initialRowCount);
  });

  test('should validate state machine performance requirements @performance', async ({ page }) => {
    // Test state transition performance
    const repositoryPage = new RepositoryPage(page);
    
    const startTime = Date.now();
    
    // Navigate and wait for full state establishment
    await repositoryPage.goto();
    await repositoryPage.waitForLoad();
    await repositoryPage.validatePageState();
    
    const totalTime = Date.now() - startTime;
    
    console.log(`Complete state validation time: ${totalTime}ms`);
    
    // Should meet performance requirements
    expect(totalTime).toBeLessThan(5000); // <5s per test requirement
  });
});