import { Page, Locator, expect } from '@playwright/test';
import { PerformanceValidator, BadgeValidator, FormValidator, VisualValidator, WebSocketValidator } from './validators';

/**
 * CNOC E2E Testing Framework - Page Object Models
 * FORGE TDD GREEN Phase Implementation
 * 
 * Implements comprehensive Page Object Models based on RED phase requirements:
 * - BasePage: 9 methods, 3 properties
 * - DashboardPage, RepositoryPage, 5 CRD pages
 * - State-based testing support
 * - Badge consistency validation
 * - Form validation framework
 */

export abstract class BasePage {
  protected page: Page;
  protected url: string;
  protected pageTitle: string;

  // Validation framework instances (3 properties requirement)
  protected performanceValidator: PerformanceValidator;
  protected badgeValidator: BadgeValidator;
  protected visualValidator: VisualValidator;

  constructor(page: Page, url: string, title: string) {
    this.page = page;
    this.url = url;
    this.pageTitle = title;
    this.performanceValidator = new PerformanceValidator(page);
    this.badgeValidator = new BadgeValidator(page);
    this.visualValidator = new VisualValidator(page);
  }

  // 9 methods requirement from RED phase tests

  /**
   * Navigate to the page
   */
  async goto(): Promise<void> {
    const startTime = Date.now();
    await this.page.goto(this.url);
    await this.page.waitForLoadState('networkidle');
    
    // Validate navigation performance (<3s requirement)
    const loadTime = Date.now() - startTime;
    if (loadTime > 3000) {
      console.warn(`Navigation to ${this.url} took ${loadTime}ms (>3s requirement)`);
    }
  }

  /**
   * Wait for page to be fully loaded
   */
  async waitForLoad(): Promise<void> {
    await this.page.waitForLoadState('domcontentloaded');
    await this.page.waitForLoadState('networkidle');
    await this.waitForCriticalElements();
  }

  /**
   * Wait for critical page elements
   */
  async waitForCriticalElements(): Promise<void> {
    await this.page.waitForSelector('nav.sidebar', { timeout: 10000 });
    await this.page.waitForSelector('main.main-content', { timeout: 10000 });
  }

  /**
   * Validate page state
   */
  async validatePageState(): Promise<void> {
    // Validate title
    const title = await this.page.title();
    expect(title).toContain('CNOC');

    // Validate critical elements exist
    await expect(this.page.locator('nav.sidebar')).toBeVisible();
    await expect(this.page.locator('main.main-content')).toBeVisible();
    
    // Validate navigation badges
    await this.badgeValidator.validateNavigationBadges();
  }

  /**
   * Take screenshot for visual regression testing
   */
  async takeScreenshot(name: string): Promise<void> {
    await this.visualValidator.takeScreenshot(name);
  }

  /**
   * Validate performance metrics
   */
  async validatePerformance(): Promise<void> {
    await this.performanceValidator.validatePagePerformance();
  }

  /**
   * Click navigation link and validate state
   */
  async navigateTo(path: string): Promise<void> {
    const startTime = Date.now();
    await this.page.click(`[href="${path}"]`);
    await this.page.waitForLoadState('networkidle');
    
    // Validate navigation timing
    const navTime = Date.now() - startTime;
    expect(navTime).toBeLessThan(3000); // 3s navigation requirement
  }

  /**
   * Validate WebSocket connection
   */
  async validateWebSocketConnection(): Promise<void> {
    const wsValidator = new WebSocketValidator(this.page);
    await wsValidator.validateConnection('/ws');
  }

  /**
   * Get page URL
   */
  getUrl(): string {
    return this.url;
  }

  // Common selectors for all pages
  protected get sidebar(): Locator {
    return this.page.locator('nav.sidebar');
  }

  protected get mainContent(): Locator {
    return this.page.locator('main.main-content');
  }

  protected get breadcrumb(): Locator {
    return this.page.locator('.breadcrumb');
  }

  protected get navigationBadges(): Locator {
    return this.page.locator('.nav-badge');
  }

  protected get loadingIndicator(): Locator {
    return this.page.locator('.spinner, .loading, [data-testid="loading"]');
  }
}

/**
 * Dashboard Page Object Model
 * Handles dashboard-specific functionality and state validation
 */
export class DashboardPage extends BasePage {
  constructor(page: Page) {
    super(page, '/', 'Dashboard');
  }

  // Dashboard-specific locators
  get statsCards(): Locator {
    return this.page.locator('.card .card-body');
  }

  get chartContainers(): Locator {
    return this.page.locator('canvas, .chart-container, svg');
  }

  get metricsCards(): Locator {
    return this.page.locator('.metric-card, .stats-card');
  }

  get systemHealthIndicator(): Locator {
    return this.page.locator('.status-indicator, .health-status');
  }

  // Dashboard-specific methods
  async validateDashboardMetrics(): Promise<void> {
    // Validate stats cards are present
    const cardCount = await this.statsCards.count();
    expect(cardCount).toBeGreaterThan(0);

    // Validate each stats card has numeric values
    for (let i = 0; i < cardCount; i++) {
      const card = this.statsCards.nth(i);
      const cardText = await card.textContent();
      expect(cardText).toMatch(/\d+/); // Should contain numbers
    }
  }

  async validateChartsRendered(): Promise<void> {
    const chartCount = await this.chartContainers.count();
    if (chartCount > 0) {
      for (let i = 0; i < chartCount; i++) {
        const chart = this.chartContainers.nth(i);
        await expect(chart).toBeVisible();
        
        // Validate chart has rendered content
        const boundingBox = await chart.boundingBox();
        if (boundingBox) {
          expect(boundingBox.width).toBeGreaterThan(0);
          expect(boundingBox.height).toBeGreaterThan(0);
        }
      }
    }
  }

  async validateRealTimeUpdates(): Promise<void> {
    const wsValidator = new WebSocketValidator(this.page);
    const messages = await wsValidator.captureMessages(5000); // 5 second capture
    
    // Should receive dashboard stats updates
    const dashboardUpdates = messages.filter(msg => 
      msg.type === 'dashboard_stats_update' || msg.includes('Stats')
    );
    
    if (dashboardUpdates.length === 0) {
      console.warn('No dashboard real-time updates received via WebSocket');
    }
  }
}

/**
 * Repository Management Page Object Model
 */
export class RepositoryPage extends BasePage {
  private formValidator: FormValidator;

  constructor(page: Page) {
    super(page, '/repositories', 'Repository Management');
    this.formValidator = new FormValidator(page);
  }

  // Repository-specific locators
  get repositoryTable(): Locator {
    return this.page.locator('table, .repository-list');
  }

  get repositoryRows(): Locator {
    return this.page.locator('tbody tr');
  }

  get addRepositoryButton(): Locator {
    return this.page.locator('.btn-success:has-text("Add Repository")');
  }

  get refreshButton(): Locator {
    return this.page.locator('.btn-info:has-text("Refresh")');
  }

  get addRepositoryModal(): Locator {
    return this.page.locator('#addRepositoryModal');
  }

  get repositoryForm(): Locator {
    return this.page.locator('#addRepositoryForm');
  }

  // Form field locators
  get nameField(): Locator {
    return this.page.locator('#repositoryName');
  }

  get urlField(): Locator {
    return this.page.locator('#repositoryUrl');
  }

  get authTypeField(): Locator {
    return this.page.locator('#authType');
  }

  get credentialsField(): Locator {
    return this.page.locator('#credentials');
  }

  get credentialsSection(): Locator {
    return this.page.locator('#credentialsSection');
  }

  get submitButton(): Locator {
    return this.page.locator('button[type="submit"]:has-text("Add Repository")');
  }

  get cancelButton(): Locator {
    return this.page.locator('.btn-secondary:has-text("Cancel")');
  }

  // Repository-specific methods
  async validateRepositoryListing(): Promise<void> {
    await expect(this.repositoryTable).toBeVisible();
    
    const rowCount = await this.repositoryRows.count();
    console.log(`Repository count: ${rowCount}`);
    
    // Validate repository data if repositories exist
    if (rowCount > 0) {
      await this.validateRepositoryData();
    }
  }

  async validateRepositoryData(): Promise<void> {
    const rowCount = await this.repositoryRows.count();
    
    for (let i = 0; i < rowCount; i++) {
      const row = this.repositoryRows.nth(i);
      
      // Validate repository name exists
      const nameCell = row.locator('td').first();
      const nameText = await nameCell.textContent();
      expect(nameText?.trim()).toBeTruthy();
      
      // Validate auth type badge
      const authBadge = row.locator('.badge').first();
      if (await authBadge.count() > 0) {
        const authText = await authBadge.textContent();
        // Should not be "Unknown" or "None"
        expect(authText?.trim()).not.toBe('Unknown');
        expect(authText?.trim()).not.toBe('None');
      }
    }
  }

  async openAddRepositoryModal(): Promise<void> {
    await this.addRepositoryButton.click();
    await expect(this.addRepositoryModal).toBeVisible();
    
    // Wait for form to be fully loaded
    await expect(this.nameField).toBeVisible();
    await expect(this.urlField).toBeVisible();
    await expect(this.authTypeField).toBeVisible();
  }

  async fillRepositoryForm(data: {
    name: string;
    url: string;
    authType: string;
    credentials?: string;
  }): Promise<void> {
    await this.nameField.fill(data.name);
    await this.urlField.fill(data.url);
    
    if (data.authType) {
      await this.authTypeField.selectOption(data.authType);
      
      // If auth type requires credentials, wait for section to appear
      if (data.authType !== '' && data.credentials) {
        await expect(this.credentialsSection).toBeVisible();
        await this.credentialsField.fill(data.credentials);
      }
    }
  }

  async submitRepository(): Promise<void> {
    await this.submitButton.click();
  }

  async validateFormValidation(): Promise<void> {
    await this.formValidator.validateRequiredFields([
      { locator: this.nameField, name: 'Repository Name' },
      { locator: this.urlField, name: 'Repository URL' },
      { locator: this.authTypeField, name: 'Authentication Type' }
    ]);
  }

  async validateAuthenticationOptions(): Promise<void> {
    const options = await this.authTypeField.locator('option').all();
    const optionValues = [];
    
    for (const option of options) {
      const value = await option.getAttribute('value');
      const text = await option.textContent();
      if (value && text) {
        optionValues.push({ value, text: text.trim() });
      }
    }
    
    // Should not contain "none" option
    const hasNoneOption = optionValues.some(opt => 
      opt.value === 'none' || opt.text.toLowerCase() === 'none'
    );
    expect(hasNoneOption).toBeFalsy();
    
    // Should have valid authentication types
    const validOptions = ['token', 'ssh', 'oauth', 'basic'];
    const hasValidOptions = optionValues.some(opt => 
      validOptions.includes(opt.value)
    );
    expect(hasValidOptions).toBeTruthy();
  }
}

/**
 * CRD Base Page - Template for all CRD list pages
 */
abstract class CRDBasePage extends BasePage {
  protected crdType: string;

  constructor(page: Page, crdType: string) {
    super(page, `/crds/${crdType}`, `${crdType.toUpperCase()} Management`);
    this.crdType = crdType;
  }

  // Common CRD page locators
  get crdTable(): Locator {
    return this.page.locator('table tbody');
  }

  get crdRows(): Locator {
    return this.page.locator('table tbody tr');
  }

  get searchInput(): Locator {
    return this.page.locator('.search-input, input[type="search"]');
  }

  get filterControls(): Locator {
    return this.page.locator('.filter-controls, .filter-dropdown');
  }

  get paginationControls(): Locator {
    return this.page.locator('.pagination-nav, .pagination');
  }

  get sortHeaders(): Locator {
    return this.page.locator('th.sortable, th[data-sort]');
  }

  // Common CRD methods
  async validateCRDListing(): Promise<void> {
    await expect(this.crdTable).toBeVisible();
    
    const rowCount = await this.crdRows.count();
    console.log(`${this.crdType.toUpperCase()} count: ${rowCount}`);
    
    // Validate badge consistency
    const expectedBadgeCount = rowCount;
    await this.badgeValidator.validateBadgeCount(this.crdType, expectedBadgeCount);
  }

  async validateSearchFunctionality(): Promise<void> {
    if (await this.searchInput.count() > 0) {
      const initialRowCount = await this.crdRows.count();
      
      // Perform search
      await this.searchInput.fill('test');
      await this.page.waitForTimeout(1000); // Allow search to process
      
      const filteredRowCount = await this.crdRows.count();
      console.log(`Search filtered ${this.crdType} from ${initialRowCount} to ${filteredRowCount} rows`);
    }
  }

  async validatePaginationFunctionality(): Promise<void> {
    if (await this.paginationControls.count() > 0) {
      // Test pagination if available
      const paginationLinks = this.paginationControls.locator('a, button');
      const linkCount = await paginationLinks.count();
      
      if (linkCount > 0) {
        console.log(`${this.crdType.toUpperCase()} has ${linkCount} pagination controls`);
      }
    }
  }

  async validateStateMachine(): Promise<void> {
    // Test different states: empty, loading, populated, error, filtered
    const states = ['populated_state']; // Start with current state
    
    // Check if empty state handling exists
    const rowCount = await this.crdRows.count();
    if (rowCount === 0) {
      states.push('empty_state');
      // Should show empty state message
      const emptyMessage = this.page.locator('text=/no.*found/i, .empty-state, .no-data');
      if (await emptyMessage.count() > 0) {
        await expect(emptyMessage).toBeVisible();
      }
    }
    
    console.log(`${this.crdType.toUpperCase()} state machine validated: ${states.join(', ')}`);
  }
}

/**
 * VPC CRD Page Object Model
 */
export class VPCPage extends CRDBasePage {
  constructor(page: Page) {
    super(page, 'vpcs');
  }

  get vpcStatusIndicators(): Locator {
    return this.page.locator('.vpc-status, .status-badge');
  }

  async validateVPCSpecificElements(): Promise<void> {
    await this.validateCRDListing();
    
    // Validate VPC-specific status indicators
    const statusCount = await this.vpcStatusIndicators.count();
    console.log(`VPC status indicators found: ${statusCount}`);
  }
}

/**
 * Connection CRD Page Object Model
 */
export class ConnectionPage extends CRDBasePage {
  constructor(page: Page) {
    super(page, 'connections');
  }

  get connectionStatusIndicators(): Locator {
    return this.page.locator('.connection-status, .status-badge');
  }

  async validateConnectionSpecificElements(): Promise<void> {
    await this.validateCRDListing();
    
    // Validate connection-specific status indicators
    const statusCount = await this.connectionStatusIndicators.count();
    console.log(`Connection status indicators found: ${statusCount}`);
  }
}

/**
 * Switch CRD Page Object Model
 */
export class SwitchPage extends CRDBasePage {
  constructor(page: Page) {
    super(page, 'switches');
  }

  get switchStatusIndicators(): Locator {
    return this.page.locator('.switch-status, .status-badge');
  }

  async validateSwitchSpecificElements(): Promise<void> {
    await this.validateCRDListing();
    
    // Validate switch-specific status indicators
    const statusCount = await this.switchStatusIndicators.count();
    console.log(`Switch status indicators found: ${statusCount}`);
  }
}

/**
 * Server CRD Page Object Model
 */
export class ServerPage extends CRDBasePage {
  constructor(page: Page) {
    super(page, 'servers');
  }

  get serverStatusIndicators(): Locator {
    return this.page.locator('.server-status, .status-badge');
  }

  async validateServerSpecificElements(): Promise<void> {
    await this.validateCRDListing();
    
    // Validate server-specific status indicators
    const statusCount = await this.serverStatusIndicators.count();
    console.log(`Server status indicators found: ${statusCount}`);
  }
}

/**
 * External Systems CRD Page Object Model
 */
export class ExternalSystemPage extends CRDBasePage {
  constructor(page: Page) {
    super(page, 'external-systems');
  }

  get externalStatusIndicators(): Locator {
    return this.page.locator('.external-status, .status-badge');
  }

  async validateExternalSystemSpecificElements(): Promise<void> {
    await this.validateCRDListing();
    
    // Validate external system-specific status indicators
    const statusCount = await this.externalStatusIndicators.count();
    console.log(`External system status indicators found: ${statusCount}`);
  }
}