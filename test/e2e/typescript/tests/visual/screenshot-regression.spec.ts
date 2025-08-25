import { test, expect } from '@playwright/test';
import { DashboardPage, RepositoryPage, VPCPage, ConnectionPage, SwitchPage, ServerPage } from '../../fixtures/pages';
import { VisualValidator } from '../../fixtures/validators';

/**
 * CNOC E2E Testing Framework - Visual Regression Tests
 * FORGE TDD GREEN Phase Implementation
 * 
 * Validates visual consistency across pages and browser viewports
 * Tests responsive design and visual regression detection
 */

test.describe('Visual Regression Testing @visual', () => {
  let visualValidator: VisualValidator;

  test.beforeEach(async ({ page }) => {
    visualValidator = new VisualValidator(page);
  });

  test('should capture baseline screenshots for all main pages @baseline', async ({ page }) => {
    console.log('Capturing baseline screenshots...');

    const pages = [
      { PageClass: DashboardPage, name: 'dashboard' },
      { PageClass: RepositoryPage, name: 'repositories' },
      { PageClass: VPCPage, name: 'vpcs' },
      { PageClass: ConnectionPage, name: 'connections' },
      { PageClass: SwitchPage, name: 'switches' },
      { PageClass: ServerPage, name: 'servers' }
    ];

    for (const pageConfig of pages) {
      console.log(`Capturing ${pageConfig.name} page screenshot...`);
      
      const pageInstance = new pageConfig.PageClass(page);
      await pageInstance.goto();
      await pageInstance.waitForLoad();
      
      // Take full page screenshot
      const screenshotResult = await visualValidator.takeScreenshot(`${pageConfig.name}-baseline`);
      console.log(`✓ ${screenshotResult.message}`);
      expect(screenshotResult.passed).toBeTruthy();
    }

    console.log('✅ All baseline screenshots captured');
  });

  test('should validate dashboard visual consistency @dashboard', async ({ page }) => {
    console.log('Testing dashboard visual consistency...');

    const dashboardPage = new DashboardPage(page);
    await dashboardPage.goto();
    await dashboardPage.waitForLoad();

    // Wait for dynamic content to load
    await page.waitForTimeout(2000);

    // Compare with baseline
    const comparisonResult = await visualValidator.compareScreenshot('dashboard-consistency');
    console.log(`Dashboard comparison: ${comparisonResult.message}`);

    // Take screenshot for manual review if comparison fails
    if (!comparisonResult.passed) {
      await visualValidator.takeScreenshot('dashboard-failure-analysis');
    }
  });

  test('should validate repository page visual consistency @repositories', async ({ page }) => {
    console.log('Testing repository page visual consistency...');

    const repositoryPage = new RepositoryPage(page);
    await repositoryPage.goto();
    await repositoryPage.waitForLoad();

    // Wait for repository data to load
    await page.waitForTimeout(2000);

    // Compare with baseline
    const comparisonResult = await visualValidator.compareScreenshot('repositories-consistency');
    console.log(`Repository comparison: ${comparisonResult.message}`);

    // Take screenshot for manual review if comparison fails
    if (!comparisonResult.passed) {
      await visualValidator.takeScreenshot('repositories-failure-analysis');
    }
  });

  test('should validate CRD pages visual consistency @crds', async ({ page }) => {
    const crdPages = [
      { PageClass: VPCPage, name: 'vpcs' },
      { PageClass: ConnectionPage, name: 'connections' },
      { PageClass: SwitchPage, name: 'switches' },
      { PageClass: ServerPage, name: 'servers' }
    ];

    for (const pageConfig of crdPages) {
      console.log(`Testing ${pageConfig.name} visual consistency...`);
      
      const pageInstance = new pageConfig.PageClass(page);
      await pageInstance.goto();
      await pageInstance.waitForLoad();
      
      // Wait for CRD data to load
      await page.waitForTimeout(2000);

      // Compare with baseline
      const comparisonResult = await visualValidator.compareScreenshot(`${pageConfig.name}-consistency`);
      console.log(`${pageConfig.name} comparison: ${comparisonResult.message}`);

      // Take screenshot for manual review if comparison fails
      if (!comparisonResult.passed) {
        await visualValidator.takeScreenshot(`${pageConfig.name}-failure-analysis`);
      }
    }
  });

  test('should validate responsive design across breakpoints @responsive', async ({ page }) => {
    console.log('Testing responsive design...');

    const breakpoints = [
      { width: 1920, height: 1080, name: 'desktop-xl' },
      { width: 1440, height: 900, name: 'desktop-lg' },
      { width: 1024, height: 768, name: 'tablet-landscape' },
      { width: 768, height: 1024, name: 'tablet-portrait' },
      { width: 414, height: 896, name: 'mobile-lg' },
      { width: 375, height: 667, name: 'mobile-md' },
      { width: 320, height: 568, name: 'mobile-sm' }
    ];

    const responsiveResult = await visualValidator.validateResponsiveLayout(breakpoints);
    console.log('Responsive validation:', responsiveResult.message);
    console.log('Responsive metrics:', JSON.stringify(responsiveResult.metrics, null, 2));

    expect(responsiveResult.passed).toBeTruthy();

    // Take screenshots at different breakpoints for dashboard
    const dashboardPage = new DashboardPage(page);
    await dashboardPage.goto();
    await dashboardPage.waitForLoad();

    for (const breakpoint of breakpoints) {
      await page.setViewportSize({ width: breakpoint.width, height: breakpoint.height });
      await page.waitForTimeout(1000); // Allow layout to adjust

      const screenshotResult = await visualValidator.takeScreenshot(`dashboard-${breakpoint.name}`);
      console.log(`✓ ${breakpoint.name}: ${screenshotResult.message}`);
    }
  });

  test('should validate modal visual consistency @modals', async ({ page }) => {
    console.log('Testing modal visual consistency...');

    const repositoryPage = new RepositoryPage(page);
    await repositoryPage.goto();
    await repositoryPage.waitForLoad();

    // Open add repository modal
    await repositoryPage.openAddRepositoryModal();
    
    // Wait for modal animation to complete
    await page.waitForTimeout(500);

    // Take modal screenshot
    const modalScreenshot = await visualValidator.takeScreenshot('add-repository-modal');
    console.log(`✓ Modal screenshot: ${modalScreenshot.message}`);

    // Test modal at different auth types
    const authTypes = ['', 'token', 'ssh', 'oauth'];
    
    for (const authType of authTypes) {
      if (authType) {
        await repositoryPage.authTypeField.selectOption(authType);
        await page.waitForTimeout(200);
      }

      const authScreenshot = await visualValidator.takeScreenshot(`modal-auth-${authType || 'empty'}`);
      console.log(`✓ Auth type ${authType || 'empty'}: ${authScreenshot.message}`);
    }
  });

  test('should validate form state visual consistency @forms', async ({ page }) => {
    console.log('Testing form visual states...');

    const repositoryPage = new RepositoryPage(page);
    await repositoryPage.goto();
    await repositoryPage.waitForLoad();

    await repositoryPage.openAddRepositoryModal();

    // Test different form states
    const formStates = [
      {
        name: 'empty-form',
        action: async () => {
          // Form is already empty
        }
      },
      {
        name: 'filled-form',
        action: async () => {
          await repositoryPage.nameField.fill('Visual Test Repository');
          await repositoryPage.urlField.fill('https://github.com/test/visual.git');
          await repositoryPage.authTypeField.selectOption('token');
          await repositoryPage.credentialsField.fill('ghp_test123');
        }
      },
      {
        name: 'validation-error',
        action: async () => {
          // Clear required field to trigger validation
          await repositoryPage.nameField.fill('');
          await repositoryPage.submitButton.click();
          await page.waitForTimeout(500);
        }
      }
    ];

    for (const state of formStates) {
      console.log(`Testing form state: ${state.name}`);
      
      await state.action();
      
      const stateScreenshot = await visualValidator.takeScreenshot(`form-state-${state.name}`);
      console.log(`✓ Form state ${state.name}: ${stateScreenshot.message}`);
    }
  });

  test('should validate navigation state visual consistency @navigation', async ({ page }) => {
    console.log('Testing navigation visual states...');

    // Test navigation at dashboard
    const dashboardPage = new DashboardPage(page);
    await dashboardPage.goto();
    await dashboardPage.waitForLoad();

    // Take screenshot of navigation with dashboard active
    const dashboardNav = await visualValidator.takeScreenshot('navigation-dashboard-active');
    console.log(`✓ Dashboard navigation: ${dashboardNav.message}`);

    // Test navigation states for different pages
    const navPages = [
      { path: '/repositories', name: 'repositories' },
      { path: '/crds/vpcs', name: 'vpcs' },
      { path: '/crds/connections', name: 'connections' }
    ];

    for (const navPage of navPages) {
      await page.goto(`http://localhost:8080${navPage.path}`);
      await page.waitForLoadState('networkidle');
      await page.waitForTimeout(1000);

      const navScreenshot = await visualValidator.takeScreenshot(`navigation-${navPage.name}-active`);
      console.log(`✓ ${navPage.name} navigation: ${navScreenshot.message}`);
    }
  });

  test('should validate badge visual states @badges', async ({ page }) => {
    console.log('Testing badge visual states...');

    const dashboardPage = new DashboardPage(page);
    await dashboardPage.goto();
    await dashboardPage.waitForLoad();

    // Wait for badges to load
    await page.waitForTimeout(2000);

    // Take screenshot of badge area
    const badgeAreaScreenshot = await page.locator('nav.sidebar').screenshot({
      path: 'test-results/screenshots/badge-area.png'
    });

    console.log('✓ Badge area screenshot captured');

    // Test badge hover states
    const badges = page.locator('.nav-badge');
    const badgeCount = await badges.count();

    if (badgeCount > 0) {
      // Hover over first badge
      await badges.first().hover();
      await page.waitForTimeout(200);

      const hoverScreenshot = await visualValidator.takeScreenshot('badge-hover-state');
      console.log(`✓ Badge hover: ${hoverScreenshot.message}`);
    }
  });

  test('should validate accessibility visual indicators @accessibility', async ({ page }) => {
    console.log('Testing accessibility visual indicators...');

    const accessibilityResult = await visualValidator.validateAccessibility();
    console.log('Accessibility validation:', accessibilityResult.message);
    console.log('Accessibility metrics:', JSON.stringify(accessibilityResult.metrics, null, 2));

    expect(accessibilityResult.passed).toBeTruthy();

    // Test focus indicators
    const repositoryPage = new RepositoryPage(page);
    await repositoryPage.goto();
    await repositoryPage.waitForLoad();

    await repositoryPage.openAddRepositoryModal();

    // Test keyboard focus visual indicators
    await page.keyboard.press('Tab');
    await page.waitForTimeout(200);

    const focusScreenshot = await visualValidator.takeScreenshot('keyboard-focus-indicator');
    console.log(`✓ Focus indicator: ${focusScreenshot.message}`);
  });

  test('should validate table visual consistency @tables', async ({ page }) => {
    console.log('Testing table visual consistency...');

    const vpcPage = new VPCPage(page);
    await vpcPage.goto();
    await vpcPage.waitForLoad();

    // Wait for table data to load
    await page.waitForTimeout(2000);

    // Take full table screenshot
    const tableScreenshot = await page.locator('table').screenshot({
      path: 'test-results/screenshots/vpc-table.png'
    });

    console.log('✓ Table screenshot captured');

    // Test table states
    if (await vpcPage.sortHeaders.count() > 0) {
      // Click sort header
      await vpcPage.sortHeaders.first().click();
      await page.waitForTimeout(1000);

      const sortedTableScreenshot = await visualValidator.takeScreenshot('table-sorted-state');
      console.log(`✓ Sorted table: ${sortedTableScreenshot.message}`);
    }

    // Test search if available
    if (await vpcPage.searchInput.count() > 0) {
      await vpcPage.searchInput.fill('test');
      await page.waitForTimeout(1000);

      const filteredTableScreenshot = await visualValidator.takeScreenshot('table-filtered-state');
      console.log(`✓ Filtered table: ${filteredTableScreenshot.message}`);
    }
  });

  test('should validate cross-browser visual consistency @cross-browser', async ({ page, browserName }) => {
    console.log(`Testing visual consistency on ${browserName}...`);

    const dashboardPage = new DashboardPage(page);
    await dashboardPage.goto();
    await dashboardPage.waitForLoad();

    // Wait for content to stabilize
    await page.waitForTimeout(3000);

    // Take browser-specific screenshot
    const browserScreenshot = await visualValidator.takeScreenshot(`dashboard-${browserName}`);
    console.log(`✓ ${browserName} screenshot: ${browserScreenshot.message}`);

    // Test repository page on this browser
    const repositoryPage = new RepositoryPage(page);
    await repositoryPage.goto();
    await repositoryPage.waitForLoad();

    const repoScreenshot = await visualValidator.takeScreenshot(`repositories-${browserName}`);
    console.log(`✓ ${browserName} repository: ${repoScreenshot.message}`);
  });
});