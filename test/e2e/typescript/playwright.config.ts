import { defineConfig, devices } from '@playwright/test';

/**
 * CNOC Comprehensive E2E Testing Configuration
 * FORGE TDD GREEN Phase Implementation
 * 
 * Supports all test requirements from RED phase:
 * - State-based testing with 4 prestaged repositories
 * - Badge consistency validation
 * - Visual regression testing
 * - Performance testing (<5s per test, <3s navigation)
 * - WebSocket real-time updates
 * - Cross-browser compatibility
 */

export default defineConfig({
  testDir: './tests',
  
  /* Output directory for test artifacts */
  outputDir: 'test-results/',
  
  /* Run tests in files in parallel */
  fullyParallel: true,
  
  /* Fail the build on CI if you accidentally left test.only in the source code */
  forbidOnly: !!process.env.CI,
  
  /* Retry on CI only */
  retries: process.env.CI ? 2 : 0,
  
  /* Opt out of parallel tests on CI */
  workers: process.env.CI ? 1 : undefined,
  
  /* Reporter to use */
  reporter: [
    ['html', { outputFolder: 'playwright-report' }],
    ['junit', { outputFile: 'test-results/junit.xml' }],
    ['json', { outputFile: 'test-results/results.json' }],
    ['list']
  ],
  
  /* Shared settings for all the projects below */
  use: {
    /* Base URL for CNOC server */
    baseURL: 'http://localhost:8080',
    
    /* Global test timeout - 5 seconds per test requirement */
    actionTimeout: 5 * 1000,
    navigationTimeout: 3 * 1000, // 3s navigation requirement
    
    /* Collect trace when retrying the failed test */
    trace: 'on-first-retry',
    
    /* Take screenshot on failure */
    screenshot: 'only-on-failure',
    
    /* Record video on failure */
    video: 'retain-on-failure',
    
    /* Ignore HTTPS errors for local development */
    ignoreHTTPSErrors: true,
    
    /* Extra HTTP headers */
    extraHTTPHeaders: {
      'Accept': 'text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8',
      'Accept-Language': 'en-US,en;q=0.5'
    }
  },
  
  /* Configure projects for major browsers */
  projects: [
    {
      name: 'chromium',
      use: { 
        ...devices['Desktop Chrome'],
        viewport: { width: 1920, height: 1080 }
      },
    },
    
    {
      name: 'firefox',
      use: { 
        ...devices['Desktop Firefox'],
        viewport: { width: 1920, height: 1080 }
      },
    },
    
    {
      name: 'webkit',
      use: { 
        ...devices['Desktop Safari'],
        viewport: { width: 1920, height: 1080 }
      },
    },
    
    /* Mobile testing */
    {
      name: 'Mobile Chrome',
      use: { ...devices['Pixel 5'] },
    },
    
    {
      name: 'Mobile Safari',
      use: { ...devices['iPhone 12'] },
    },
    
    /* Microsoft Edge */
    {
      name: 'Microsoft Edge',
      use: { 
        ...devices['Desktop Edge'], 
        channel: 'msedge' 
      },
    },
  ],
  
  /* Global setup for test environment */
  globalSetup: './fixtures/global-setup.ts',
  globalTeardown: './fixtures/global-teardown.ts',
  
  /* Run your local dev server before starting the tests */
  webServer: {
    command: 'cd ../../../ && ./cnoc-server',
    url: 'http://localhost:8080',
    reuseExistingServer: !process.env.CI,
    timeout: 30 * 1000,
  },
  
  /* Global timeout for entire test suite */
  globalTimeout: 30 * 60 * 1000, // 30 minutes
  
  /* Test timeout per test */
  timeout: 60 * 1000, // 60 seconds maximum
  
  /* Expect timeout for assertions */
  expect: {
    timeout: 10 * 1000, // 10 seconds for assertions
    
    /* Visual comparison settings */
    toHaveScreenshot: {
      threshold: 0.2,
      mode: 'pixel'
    },
    toMatchSnapshot: {
      threshold: 0.2
    }
  },
  
  /* Test metadata */
  metadata: {
    framework: 'CNOC E2E Testing Framework',
    version: '1.0.0',
    methodology: 'FORGE TDD GREEN Phase Implementation',
    coverage: 'comprehensive state-based testing'
  }
});