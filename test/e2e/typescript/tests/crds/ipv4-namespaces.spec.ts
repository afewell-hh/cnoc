/**
 * IPv4 Namespaces Page Validation - Migrated from Go comprehensive_gui_audit_test.go
 * FORGE TDD GREEN PHASE: Playwright equivalent of IPv4 Namespaces test scenario
 * 
 * Original Go test path: /crds/ipv4-namespaces
 * Template: ipv4_namespaces_list
 * Expected title: IPv4 Namespaces - CNOC
 */

import { test, expect } from '@playwright/test';

test.describe('IPv4 Namespaces Page Validation', () => {
  
  test('IPv4 Namespaces page structure and content validation', async ({ page }) => {
    const startTime = Date.now();
    
    // Navigate to IPv4 Namespaces page with performance monitoring
    const response = await page.goto('/crds/ipv4-namespaces');
    
    // CRITICAL TEST 1: HTTP Status
    expect(response).toBeOK();
    
    // CRITICAL TEST 2: Complete HTML Structure
    await expect(page.locator('html')).toBeVisible();
    const content = await page.content();
    expect(content).toMatch(/^<!DOCTYPE html>/);
    expect(content.trimEnd()).toMatch(/<\/html>$/);
    
    // CRITICAL TEST 3: Required Elements Present
    await expect(page.locator('nav.sidebar')).toBeVisible();
    await expect(page.locator('main.main-content')).toBeVisible();
    await expect(page.locator('body')).toContainText('IPv4');
    await expect(page.locator('body')).toContainText('Namespace');
    
    // CRITICAL TEST 4: Forbidden Elements Absent
    expect(content).not.toContain('template:');
    expect(content).not.toContain('executing');
    expect(content).not.toContain('can\'t evaluate field');
    
    // CRITICAL TEST 5: Content Size
    expect(content.length).toBeGreaterThan(8000);
    
    // CRITICAL TEST 6: Title Check
    await expect(page).toHaveTitle('IPv4 Namespaces - CNOC');
    
    // CRITICAL TEST 7: Critical Fields Present
    await expect(page.locator('body')).toContainText('IPv4Namespaces');
    await expect(page.locator('body')).toContainText('Stats');
    
    // Performance validation
    const navigationTime = Date.now() - startTime;
    expect(navigationTime).toBeLessThan(3000);
  });
  
  test('IPv4 Namespaces page template field validation', async ({ page }) => {
    await page.goto('/crds/ipv4-namespaces');
    
    const content = await page.content();
    
    // Ensure no template evaluation errors
    expect(content).not.toMatch(/can't evaluate field.*IPv4/);
    expect(content).not.toMatch(/executing.*ipv4_namespaces_list/);
    
    // Validate proper page structure
    await expect(page.locator('nav.sidebar')).toBeVisible();
    await expect(page.locator('main.main-content')).toBeVisible();
  });
  
});