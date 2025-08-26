# Playwright Testing Setup Guide

## 🎯 Overview
Complete setup guide for the CNOC Playwright E2E testing framework, including environment configuration, dependencies, and best practices.

**Framework Location**: `/home/ubuntu/cc/cnoc/test/e2e/playwright/`  
**Test Count**: 456 active tests  
**Coverage**: Navigation, forms, state transitions, API validation  

## 🏗️ Environment Setup

### Prerequisites
```bash
# Ensure CNOC server is running
./cnoc-server

# Navigate to Playwright directory
cd /home/ubuntu/cc/cnoc/test/e2e/playwright

# Verify Node.js version (16+ required)
node --version
```

### Initial Installation
```bash
# Install npm dependencies
npm install

# Install Playwright browsers with system dependencies
npx playwright install --with-deps

# Verify installation
npx playwright --version
```

### Browser Installation
```bash
# Install all browsers (Chromium, Firefox, Safari WebKit)
npx playwright install

# Install only Chrome/Chromium (most commonly used)
npx playwright install chromium

# Install with system dependencies for Linux
npx playwright install --with-deps chromium
```

## 📁 Directory Structure
```
/home/ubuntu/cc/cnoc/test/e2e/playwright/
├── README.md                    # Quick reference guide
├── package.json                 # NPM dependencies and scripts
├── package-lock.json           # Dependency lock file
├── playwright.config.ts         # Playwright configuration
├── tests/                       # Test suites by feature
│   ├── navigation/             
│   │   └── badges.spec.ts      # Navigation badge tests
│   ├── dashboard/
│   │   └── metrics.spec.ts     # Dashboard validation tests
│   └── repositories/
│       └── management.spec.ts  # Repository CRUD tests
├── test-results/               # Test execution output
│   ├── junit.xml              # JUnit format for CI
│   └── results.json           # JSON results
├── playwright-report/          # HTML test reports
└── node_modules/              # NPM dependencies
```

## ⚙️ Configuration

### Playwright Configuration (`playwright.config.ts`)
```typescript
import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './tests',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: [
    ['html'],
    ['junit', { outputFile: 'test-results/junit.xml' }],
    ['json', { outputFile: 'test-results/results.json' }]
  ],
  use: {
    baseURL: 'http://localhost:8080',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure'
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] }
    },
    {
      name: 'firefox',
      use: { ...devices['Desktop Firefox'] }
    }
  ],
  webServer: {
    command: './cnoc-server',
    url: 'http://localhost:8080',
    reuseExistingServer: !process.env.CI
  }
});
```

### NPM Scripts (`package.json`)
```json
{
  "scripts": {
    "test:e2e": "npx playwright test",
    "test:e2e:headed": "npx playwright test --headed",
    "test:e2e:debug": "npx playwright test --debug",
    "test:e2e:report": "npx playwright show-report",
    "test:e2e:badges": "npx playwright test tests/navigation/badges.spec.ts",
    "test:e2e:dashboard": "npx playwright test tests/dashboard/",
    "test:e2e:repository": "npx playwright test tests/repositories/"
  }
}
```

## 🚀 Running Tests

### Basic Execution
```bash
# Run all tests
npm run test:e2e

# Run specific test suite
npm run test:e2e:badges

# Run with visible browser (debugging)
npm run test:e2e:headed

# Debug mode with Playwright Inspector
npm run test:e2e:debug
```

### Advanced Options
```bash
# Run tests matching pattern
npx playwright test --grep "Navigation Badge"

# Run specific browser
npx playwright test --project=chromium

# Run with custom reporter
npx playwright test --reporter=dot

# Run with maximum workers
npx playwright test --workers=4
```

### CI/CD Integration
```bash
# CI-optimized test run
CI=true npx playwright test

# Generate reports for CI
npx playwright test --reporter=junit,html

# Headless with retries
npx playwright test --retries=2
```

## 📊 Test Execution Options

### Local Development
```bash
# Quick feedback loop
npm run test:e2e:badges      # Fast navigation tests
npm run test:e2e:headed      # Visual debugging
npm run test:e2e:debug       # Step-by-step debugging
```

### Full Test Suite
```bash
# Complete validation
npm run test:e2e             # All 456 tests
npm run test:e2e:report      # View HTML results
```

### Performance Testing
```bash
# Parallel execution (fastest)
npx playwright test --workers=max

# Sequential execution (debugging)  
npx playwright test --workers=1

# With performance tracing
npx playwright test --trace=on
```

## 🔧 Environment Configuration

### Server Requirements
- **CNOC Server**: Must be running on `http://localhost:8080`
- **Database**: PostgreSQL with test data
- **WebSocket**: Real-time update capability
- **API Endpoints**: All REST APIs functional

### Test Data Setup
```bash
# Reset to clean state
./scripts/reset-test-data.sh

# Load standard test data
./scripts/load-test-repositories.sh

# Verify server health
curl http://localhost:8080/api/v1/health
```

### Network Configuration
- **Localhost Access**: Tests run against localhost:8080
- **Firewall**: Ensure port 8080 accessible
- **DNS Resolution**: localhost must resolve correctly
- **SSL/TLS**: HTTP (not HTTPS) for test environment

## 🐛 Troubleshooting

### Common Setup Issues

#### Browser Installation Failures
```bash
# Install system dependencies manually
sudo apt-get install -y \
  libnss3 libatk-bridge2.0-0 libdrm2 libxkbcommon0 \
  libxcomposite1 libxdamage1 libxrandr2 libgbm1 \
  libxss1 libasound2

# Retry browser installation
npx playwright install --with-deps
```

#### Server Connection Issues
```bash
# Verify server running
ps aux | grep cnoc-server

# Check port availability
netstat -tlnp | grep 8080

# Test API accessibility  
curl -f http://localhost:8080/api/v1/dashboard/stats
```

#### Test Execution Problems
```bash
# Clear test artifacts
rm -rf test-results/ playwright-report/

# Reset npm dependencies
rm -rf node_modules/ package-lock.json
npm install

# Verify Playwright installation
npx playwright --version
npx playwright install --dry-run
```

### Performance Issues
- **Slow Tests**: Reduce workers or run specific suites
- **Memory Usage**: Close unnecessary applications during testing
- **Network Latency**: Ensure stable localhost connection
- **Disk Space**: Clear old test-results and reports

### Browser-Specific Issues
- **Chromium**: Most reliable for development testing
- **Firefox**: May have different timing behavior
- **Safari**: Only available on macOS systems
- **Edge**: May fail if not installed (non-critical)

## 📈 Best Practices

### Test Organization
- **Group by Feature**: Tests organized in feature directories
- **Consistent Naming**: Use `.spec.ts` extension
- **Test Tags**: Use `@critical`, `@regression` for test prioritization
- **Documentation**: Comment complex test scenarios

### Performance Optimization
- **Parallel Execution**: Use `fullyParallel: true` in config
- **Selective Testing**: Run specific suites during development
- **Artifact Cleanup**: Regular cleanup of test results
- **Resource Management**: Monitor memory and disk usage

### Debugging Strategies
- **Visual Mode**: Use `--headed` for visual debugging
- **Inspector**: Use `--debug` for step-by-step execution
- **Screenshots**: Automatic on failure, manual for verification
- **Traces**: Enable tracing for complex debugging scenarios

---
*Framework Version: Playwright ^1.40.0*  
*Last Updated: 2025-08-25*  
*Test Coverage: 456 active E2E tests*