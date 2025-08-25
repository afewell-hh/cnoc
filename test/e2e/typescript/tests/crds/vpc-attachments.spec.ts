/**
 * VPC Attachments Page Validation - Migrated from Go comprehensive_gui_audit_test.go
 * FORGE TDD GREEN PHASE: Playwright equivalent of VPC Attachments test scenario
 * 
 * Original Go test path: /crds/vpc-attachments
 * Template: vpc_attachments_list
 * Expected title: VPC Attachments - CNOC
 */

import { test, expect } from '@playwright/test';

test.describe('VPC Attachments Page Validation', () => {
  
  test('VPC Attachments page structure and content validation', async ({ page }) => {
    const startTime = Date.now();
    
    // Navigate to VPC Attachments page with performance monitoring
    const response = await page.goto('/crds/vpc-attachments');
    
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
    await expect(page.locator('body')).toContainText('VPC');
    await expect(page.locator('body')).toContainText('Attachment');
    
    // CRITICAL TEST 4: Forbidden Elements Absent
    expect(content).not.toContain('template:');
    expect(content).not.toContain('executing');
    expect(content).not.toContain('can\'t evaluate field');
    
    // CRITICAL TEST 5: Content Size
    expect(content.length).toBeGreaterThan(8000);
    
    // CRITICAL TEST 6: Title Check
    await expect(page).toHaveTitle('VPC Attachments - CNOC');
    
    // CRITICAL TEST 7: Critical Fields Present
    await expect(page.locator('body')).toContainText('VPCAttachments');
    await expect(page.locator('body')).toContainText('Stats');
    
    // Performance validation
    const navigationTime = Date.now() - startTime;
    expect(navigationTime).toBeLessThan(3000);
  });
  
  test('VPC Attachments page template field validation', async ({ page }) => {
    await page.goto('/crds/vpc-attachments');
    
    const content = await page.content();
    
    // Ensure no template evaluation errors
    expect(content).not.toMatch(/can't evaluate field.*VPC/);
    expect(content).not.toMatch(/executing.*vpc_attachments_list/);
    
    // Validate proper page structure
    await expect(page.locator('nav.sidebar')).toBeVisible();
    await expect(page.locator('main.main-content')).toBeVisible();
  });
  
});