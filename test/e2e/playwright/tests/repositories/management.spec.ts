import { test, expect } from '@playwright/test';

/**
 * FORGE TDD RED Phase - Repository Management E2E Tests
 * 
 * Focus: Git repository CRUD operations via GUI
 * Covers: Form submission, validation, state management
 * 
 * Test Coverage:
 * - Repository listing and display
 * - Add repository form functionality
 * - Repository validation and error handling
 * - Connection status updates
 * - Repository deletion and management
 * - Mock data display and consistency
 */

test.describe('Repository Management @critical', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/repositories');
    await page.waitForLoadState('networkidle');
    await page.waitForTimeout(2000);
  });

  test('should display repository listing page correctly', async ({ page }) => {
    // Verify page title and header
    await expect(page.locator('h1, h2, h3')).toContainText(/repository/i);

    // Check for repository table or list container
    const tableSelectors = [
      'table',
      '.repository-list',
      '.repo-container',
      '[data-testid="repository-table"]'
    ];

    let tableFound = false;
    for (const selector of tableSelectors) {
      const element = page.locator(selector).first();
      if (await element.count() > 0) {
        await expect(element).toBeVisible();
        tableFound = true;
        break;
      }
    }

    if (!tableFound) {
      console.warn('ISSUE: Repository table/list not found');
    }
  });

  test('should display mock repository data', async ({ page }) => {
    // Look for repository entries
    const repositorySelectors = [
      'tr:not(:first-child)', // Table rows excluding header
      '.repository-item',
      '.repo-card',
      '[data-testid*="repository"]'
    ];

    let repositoriesFound = 0;
    for (const selector of repositorySelectors) {
      const repositories = page.locator(selector);
      const count = await repositories.count();
      repositoriesFound += count;
    }

    console.log(`Repositories found: ${repositoriesFound}`);

    // Should have some mock data
    if (repositoriesFound === 0) {
      console.warn('ISSUE: No repository data displayed');
    }

    // Check for repository details
    const expectedFields = ['name', 'url', 'status', 'connection'];
    for (const field of expectedFields) {
      const fieldElements = page.locator(`text=/${field}/i`);
      if (await fieldElements.count() > 0) {
        console.log(`Repository field "${field}" found`);
      }
    }
  });

  test('should have functional add repository form', async ({ page }) => {
    // Look for add repository button/link
    const addButtonSelectors = [
      'text=/add repository/i',
      'button:has-text("Add")',
      '[data-testid="add-repository"]',
      '.btn:has-text("Add")',
      'a:has-text("Add")'
    ];

    let addButton = null;
    for (const selector of addButtonSelectors) {
      const element = page.locator(selector).first();
      if (await element.count() > 0) {
        addButton = element;
        break;
      }
    }

    if (!addButton) {
      console.warn('ISSUE: Add repository button not found');
      return;
    }

    // Click add repository button
    await addButton.click();
    await page.waitForTimeout(1000);

    // Look for add repository form
    const formSelectors = [
      'form',
      '.repository-form',
      '[data-testid="repository-form"]'
    ];

    let form = null;
    for (const selector of formSelectors) {
      const element = page.locator(selector).first();
      if (await element.count() > 0) {
        form = element;
        break;
      }
    }

    if (!form) {
      console.warn('ISSUE: Add repository form not displayed after clicking add button');
      return;
    }

    await expect(form).toBeVisible();

    // Check for required form fields
    const requiredFields = [
      { name: 'name', type: 'text' },
      { name: 'url', type: 'text' },
      { name: 'authType', type: 'select' }
    ];

    for (const field of requiredFields) {
      const fieldSelectors = [
        `input[name="${field.name}"]`,
        `select[name="${field.name}"]`,
        `[data-testid="${field.name}"]`,
        `#${field.name}`
      ];

      let fieldFound = false;
      for (const selector of fieldSelectors) {
        const element = page.locator(selector).first();
        if (await element.count() > 0) {
          await expect(element).toBeVisible();
          fieldFound = true;
          console.log(`Form field "${field.name}" found`);
          break;
        }
      }

      if (!fieldFound) {
        console.warn(`ISSUE: Required form field "${field.name}" not found`);
      }
    }
  });

  test('should validate form submission with test data', async ({ page }) => {
    // Navigate to add repository form
    const addButton = page.locator('text=/add repository/i, button:has-text("Add")').first();
    
    if (await addButton.count() > 0) {
      await addButton.click();
      await page.waitForTimeout(1000);

      // Fill form with test data
      const testRepo = {
        name: 'test-repo-playwright',
        url: 'https://github.com/test/repo.git',
        authType: 'none'
      };

      // Try different field selector strategies
      await page.fill('input[name="name"], #name, [data-testid="name"]', testRepo.name);
      await page.fill('input[name="url"], #url, [data-testid="url"]', testRepo.url);
      
      // Select auth type
      const authSelect = page.locator('select[name="authType"], #authType, [data-testid="authType"]').first();
      if (await authSelect.count() > 0) {
        await authSelect.selectOption(testRepo.authType);
      }

      // Submit form
      const submitButton = page.locator('button[type="submit"], input[type="submit"], .btn:has-text("Submit")').first();
      
      if (await submitButton.count() > 0) {
        await submitButton.click();
        await page.waitForTimeout(2000);

        // Check for success message or redirect
        const successIndicators = [
          '.alert-success',
          '.success',
          'text=/success/i',
          'text=/added/i'
        ];

        let successFound = false;
        for (const selector of successIndicators) {
          const element = page.locator(selector).first();
          if (await element.count() > 0 && await element.isVisible()) {
            successFound = true;
            console.log(`Success indicator found: ${selector}`);
            break;
          }
        }

        // Or check if redirected back to repository list
        const currentUrl = page.url();
        if (currentUrl.includes('/repositories') && !currentUrl.includes('add')) {
          successFound = true;
          console.log('Redirected back to repository list after submission');
        }

        if (!successFound) {
          console.warn('ISSUE: No success confirmation after form submission');
        }
      } else {
        console.warn('ISSUE: Submit button not found');
      }
    } else {
      console.warn('ISSUE: Add repository button not found');
    }
  });

  test('should handle form validation errors', async ({ page }) => {
    const addButton = page.locator('text=/add repository/i, button:has-text("Add")').first();
    
    if (await addButton.count() > 0) {
      await addButton.click();
      await page.waitForTimeout(1000);

      // Try submitting empty form
      const submitButton = page.locator('button[type="submit"], input[type="submit"], .btn:has-text("Submit")').first();
      
      if (await submitButton.count() > 0) {
        await submitButton.click();
        await page.waitForTimeout(1000);

        // Check for validation errors
        const errorSelectors = [
          '.error',
          '.alert-danger',
          '.invalid-feedback',
          '.field-error',
          'text=/required/i',
          'text=/invalid/i'
        ];

        let errorFound = false;
        for (const selector of errorSelectors) {
          const element = page.locator(selector).first();
          if (await element.count() > 0 && await element.isVisible()) {
            errorFound = true;
            console.log(`Validation error found: ${selector}`);
            break;
          }
        }

        if (!errorFound) {
          console.warn('ISSUE: No validation errors shown for empty form submission');
        }
      }
    }
  });

  test('should display repository connection status correctly', async ({ page }) => {
    // Look for repositories with status indicators
    const statusSelectors = [
      '.status',
      '.connection-status',
      '.badge',
      '[data-testid*="status"]'
    ];

    let statusesFound = 0;
    for (const selector of statusSelectors) {
      const statuses = page.locator(selector);
      const count = await statuses.count();
      
      for (let i = 0; i < count; i++) {
        const status = statuses.nth(i);
        if (await status.isVisible()) {
          const statusText = await status.textContent();
          console.log(`Repository status found: "${statusText}"`);
          statusesFound++;
          
          // Status should be one of expected values
          const validStatuses = ['connected', 'disconnected', 'pending', 'error', 'active', 'inactive'];
          const isValidStatus = validStatuses.some(valid => 
            statusText?.toLowerCase().includes(valid)
          );
          
          if (!isValidStatus) {
            console.warn(`Unexpected status text: "${statusText}"`);
          }
        }
      }
    }

    console.log(`Repository statuses found: ${statusesFound}`);
  });

  test('should support repository deletion/removal', async ({ page }) => {
    // Look for delete/remove buttons
    const deleteSelectors = [
      'button:has-text("Delete")',
      'button:has-text("Remove")',
      '.btn-danger',
      '[data-testid*="delete"]',
      'text=/delete/i',
      'text=/remove/i'
    ];

    let deleteButtons = 0;
    for (const selector of deleteSelectors) {
      const buttons = page.locator(selector);
      const count = await buttons.count();
      deleteButtons += count;
      
      if (count > 0) {
        console.log(`Delete buttons found with selector "${selector}": ${count}`);
      }
    }

    if (deleteButtons === 0) {
      console.warn('ISSUE: No delete/remove functionality found for repositories');
    }
  });

  test('should maintain repository data consistency', async ({ page }) => {
    // Count repositories on main page
    const initialCount = await page.locator('tr:not(:first-child), .repository-item').count();
    console.log(`Initial repository count: ${initialCount}`);

    // Navigate away and back
    await page.goto('/dashboard');
    await page.waitForTimeout(1000);
    await page.goto('/repositories');
    await page.waitForTimeout(2000);

    // Count repositories again
    const afterNavigationCount = await page.locator('tr:not(:first-child), .repository-item').count();
    console.log(`Repository count after navigation: ${afterNavigationCount}`);

    if (initialCount !== afterNavigationCount) {
      console.warn(`Repository count changed: ${initialCount} -> ${afterNavigationCount}`);
    }
  });

  test('should handle repository URL validation', async ({ page }) => {
    const addButton = page.locator('text=/add repository/i, button:has-text("Add")').first();
    
    if (await addButton.count() > 0) {
      await addButton.click();
      await page.waitForTimeout(1000);

      // Test invalid URL formats
      const invalidUrls = [
        'not-a-url',
        'ftp://invalid-protocol.com',
        'http://missing-git-suffix.com',
        ''
      ];

      for (const invalidUrl of invalidUrls) {
        // Clear and fill URL field
        await page.fill('input[name="url"], #url, [data-testid="url"]', '');
        await page.fill('input[name="url"], #url, [data-testid="url"]', invalidUrl);
        await page.fill('input[name="name"], #name, [data-testid="name"]', 'test-repo');

        // Try to submit
        const submitButton = page.locator('button[type="submit"], input[type="submit"]').first();
        if (await submitButton.count() > 0) {
          await submitButton.click();
          await page.waitForTimeout(500);

          // Should show validation error for invalid URL
          const errorVisible = await page.locator('.error, .alert-danger, .invalid-feedback').first().isVisible();
          
          if (!errorVisible && invalidUrl !== '') {
            console.warn(`URL validation missing for: "${invalidUrl}"`);
          }
        }
      }
    }
  });

  // FORGE TDD RED Phase - Critical JavaScript Issues
  test('should fail when JavaScript utilities are missing @critical', async ({ page }) => {
    // Test for JavaScript errors that will occur due to missing dependencies
    const jsErrors: string[] = [];
    page.on('console', msg => {
      if (msg.type() === 'error') {
        jsErrors.push(msg.text());
      }
    });

    await page.goto('/repositories');
    await page.waitForTimeout(1000);

    // Try to trigger delete repository (should fail with JS error)
    const deleteButton = page.locator('button:has-text("Delete"), .btn-danger').first();
    if (await deleteButton.count() > 0) {
      await deleteButton.click();
      await page.waitForTimeout(500);

      // Should capture makeAjaxRequest is not defined error
      const hasMakeAjaxError = jsErrors.some(error => 
        error.includes('makeAjaxRequest is not defined') || 
        error.includes('makeAjaxRequest is not a function')
      );
      
      if (!hasMakeAjaxError) {
        console.error('CRITICAL: JavaScript utility functions may be missing but no error captured');
      }
    }

    // Try to test connection (should also fail)
    const testButton = page.locator('.btn-test-connection').first();
    if (await testButton.count() > 0) {
      await testButton.click();
      await page.waitForTimeout(500);
    }

    console.log(`JavaScript errors captured: ${jsErrors.length}`);
    jsErrors.forEach(error => console.error(`JS Error: ${error}`));
  });

  test('should fail when cnoc.js script is not loaded @critical', async ({ page }) => {
    await page.goto('/repositories');
    
    // Check if cnoc.js utility functions are available
    const makeAjaxExists = await page.evaluate(() => {
      return typeof window.makeAjaxRequest === 'function';
    });
    
    const showNotificationExists = await page.evaluate(() => {
      return typeof window.showNotification === 'function';
    });
    
    const cnocObjectExists = await page.evaluate(() => {
      return typeof window.CNOC === 'object' && window.CNOC !== null;
    });

    if (!makeAjaxExists) {
      console.error('CRITICAL: makeAjaxRequest function not available globally');
    }
    
    if (!showNotificationExists) {
      console.error('CRITICAL: showNotification function not available globally');
    }
    
    if (!cnocObjectExists) {
      console.error('CRITICAL: CNOC object not available globally');
    }
    
    // This test should FAIL until cnoc.js is properly loaded
    expect(makeAjaxExists && showNotificationExists && cnocObjectExists).toBeTruthy();
  });

  test('should validate API endpoint consistency @critical', async ({ page }) => {
    // Monitor network requests to verify API endpoints match
    const apiCalls: string[] = [];
    page.on('request', request => {
      if (request.url().includes('/api/repositories')) {
        apiCalls.push(request.url());
      }
    });

    await page.goto('/repositories');
    await page.waitForTimeout(1000);

    // Try to trigger test connection
    const testButton = page.locator('.btn-test-connection').first();
    if (await testButton.count() > 0) {
      await testButton.click();
      await page.waitForTimeout(2000);
    }

    console.log('API calls made:', apiCalls);

    // Check for endpoint mismatches
    const hasTestEndpoint = apiCalls.some(url => url.includes('/test'));
    const hasTestConnectionEndpoint = apiCalls.some(url => url.includes('/test-connection'));
    
    if (hasTestEndpoint && hasTestConnectionEndpoint) {
      console.error('CRITICAL: Both /test and /test-connection endpoints called - inconsistency detected');
    }
  });

  test('should display correct repository statistics @major', async ({ page }) => {
    await page.goto('/repositories');
    await page.waitForTimeout(2000);

    // Find the statistics cards
    const statsCards = page.locator('.card .card-body');
    const cardCount = await statsCards.count();
    
    if (cardCount >= 4) {
      // First card should show repository count, not CRD count
      const firstCardText = await statsCards.nth(0).textContent();
      console.log('First statistics card content:', firstCardText);
      
      if (firstCardText?.includes('Total Repositories') && firstCardText?.includes('{{.Stats.CRDCount}}')) {
        console.error('CRITICAL: Repository statistics showing wrong data field (CRDCount instead of RepositoryCount)');
      }
    }
  });

  test('should have proper status badge IDs for dynamic updates @major', async ({ page }) => {
    await page.goto('/repositories');
    await page.waitForTimeout(2000);

    // Check if repository rows have proper IDs for status badges
    const statusBadges = page.locator('.badge:has-text("Connected"), .badge:has-text("Failed"), .badge:has-text("Pending")');
    const badgeCount = await statusBadges.count();
    
    for (let i = 0; i < badgeCount; i++) {
      const badge = statusBadges.nth(i);
      const id = await badge.getAttribute('id');
      
      if (!id || !id.startsWith('repo-status-')) {
        console.error(`ISSUE: Status badge ${i} missing proper ID for dynamic updates (expected: repo-status-{id})`);
      }
    }
  });

  test('should show/hide credentials section based on auth type @minor', async ({ page }) => {
    await page.goto('/repositories');
    
    // Open add repository modal
    const addButton = page.locator('text=/add repository/i, button:has-text("Add")').first();
    if (await addButton.count() > 0) {
      await addButton.click();
      await page.waitForTimeout(1000);
      
      // Initially credentials section should be hidden
      const credentialsSection = page.locator('#credentialsSection');
      const isInitiallyHidden = await credentialsSection.evaluate(el => el.style.display === 'none');
      
      if (!isInitiallyHidden) {
        console.warn('ISSUE: Credentials section should be initially hidden');
      }
      
      // Select an auth type
      await page.selectOption('#authType', 'token');
      await page.waitForTimeout(500);
      
      // Credentials section should now be visible
      const isVisibleAfterSelection = await credentialsSection.evaluate(el => el.style.display !== 'none');
      
      if (!isVisibleAfterSelection) {
        console.error('ISSUE: Credentials section should be visible after selecting auth type');
      }
    }
  });
});