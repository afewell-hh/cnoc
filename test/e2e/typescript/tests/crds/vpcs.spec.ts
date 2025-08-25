/**
 * VPC List Page Validation - Migrated from Go comprehensive_gui_audit_test.go
 * FORGE TDD GREEN PHASE: Playwright equivalent of VPC test scenario
 * 
 * Original Go test path: /crds/vpcs
 * Template: vpc_list
 * Expected title: VPCs - CNOC
 */

import { test, expect } from '@playwright/test';

test.describe('VPC List Page Validation', () => {
  
  test('VPC page structure and content validation', async ({ page }) => {
    const startTime = Date.now();
    
    // Navigate to VPC page with performance monitoring
    const response = await page.goto('/crds/vpcs');
    
    // CRITICAL TEST 1: HTTP Status (Go equivalent: resp.StatusCode != http.StatusOK)
    expect(response).toBeOK();
    
    // CRITICAL TEST 2: Complete HTML Structure (Go equivalent: hasCompleteHTML check)
    await expect(page.locator('html')).toBeVisible();
    const content = await page.content();
    expect(content).toMatch(/^<!DOCTYPE html>/);
    expect(content.trimEnd()).toMatch(/<\/html>$/);
    
    // CRITICAL TEST 3: Required Elements Present
    await expect(page.locator('nav.sidebar')).toBeVisible();
    await expect(page.locator('main.main-content')).toBeVisible();
    await expect(page.locator('body')).toContainText('VPC');
    await expect(page.locator('body')).toContainText('Virtual Private Cloud');
    
    // CRITICAL TEST 4: Forbidden Elements Absent (Go equivalent: template error detection)
    expect(content).not.toContain('template:');
    expect(content).not.toContain('executing');
    expect(content).not.toContain('can\'t evaluate field');
    expect(content).not.toContain('navbar-expand-lg');
    
    // CRITICAL TEST 5: Content Size (Go equivalent: len(bodyBytes) < minContentSize)
    expect(content.length).toBeGreaterThan(8000);
    
    // CRITICAL TEST 6: Title Check (Go equivalent: expectedTitle validation)
    await expect(page).toHaveTitle('VPCs - CNOC');
    
    // CRITICAL TEST 7: Critical Fields Present
    await expect(page.locator('body')).toContainText('VPCs');
    await expect(page.locator('body')).toContainText('Stats');
    
    // Performance validation (FORGE requirement: <5s per test, <3s navigation)
    const navigationTime = Date.now() - startTime;
    expect(navigationTime).toBeLessThan(3000);
  });
  
  test('VPC page template field validation', async ({ page }) => {
    // Navigate and validate no template errors
    await page.goto('/crds/vpcs');
    
    const content = await page.content();
    
    // Ensure no template evaluation errors are present
    expect(content).not.toMatch(/can't evaluate field.*VPC/);
    expect(content).not.toMatch(/executing.*vpc_list/);
    
    // Validate proper page structure exists
    await expect(page.locator('nav.sidebar')).toBeVisible();
    await expect(page.locator('main.main-content')).toBeVisible();
  });
  
  test('VPC page accessibility and navigation state', async ({ page }) => {
    await page.goto('/crds/vpcs');
    
    // Validate navigation state (active link highlighting)
    const vpcNavLink = page.locator('nav a[href*="/crds/vpcs"]').first();
    if (await vpcNavLink.count() > 0) {
      await expect(vpcNavLink).toBeVisible();
    }
    
    // Validate sidebar accessibility
    await expect(page.locator('nav.sidebar')).toBeVisible();
    
    // Validate main content accessibility  
    await expect(page.locator('main.main-content')).toBeVisible();
  });
  
});