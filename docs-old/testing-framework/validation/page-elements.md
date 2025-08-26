# Page Element Validation

## 🎯 Overview
Comprehensive validation specifications for UI components, tables, forms, and interactive elements across all system states.

**Test Coverage**: Multiple Playwright test suites  
**Framework**: Bootstrap 5.3 + vanilla JavaScript  
**Validation Method**: Element presence, functionality, and state consistency  

## 📋 Core Element Categories

### Navigation Elements
- **Sidebar Navigation**: Always visible, links functional
- **Active State Indicators**: Current page properly highlighted  
- **Badge Elements**: Real-time count updates (see [navigation-badges.md](navigation-badges.md))
- **Mobile Responsive**: Collapsible navigation on small screens

### Table Elements
- **Data Tables**: Repository, fabric, connection, server listings
- **Empty States**: Proper messaging when no data available
- **Loading States**: Spinners during data fetching
- **Pagination**: When applicable for large datasets
- **Sorting**: Column headers with sort functionality

### Form Elements
- **Input Validation**: Real-time form validation
- **Submit Buttons**: Proper enabled/disabled states
- **Error Messages**: Clear validation feedback
- **Success Indicators**: Confirmation of successful operations

### Status Indicators
- **Health Icons**: Green/yellow/red status representations
- **Loading Spinners**: During async operations
- **Progress Bars**: For long-running operations
- **Badges**: Count and status information

## 🔄 State-Specific Element Validation

### Unconfigured State
- **Dashboard**: Welcome message and "Get Started" guidance
- **Empty Tables**: "No [resource] configured" messaging
- **Forms**: All input forms accessible and functional
- **Navigation**: All links work but lead to empty states

### Repository-Only State  
- **Repository Table**: Populated with 3+ entries
- **Status Columns**: Repository connection status visible
- **Action Buttons**: Edit, delete, refresh functionality
- **Form States**: Add repository form fully functional

### Fabric-Added State
- **Fabric Table**: CRD listings with installation status
- **Status Indicators**: CRD health and deployment state
- **Namespace Display**: Fabric namespace organization
- **Resource Counts**: Connection and server count increases

### K8s-Cluster State
- **Cluster Overview**: Complete infrastructure visualization
- **Resource Status**: All components in "running" state
- **Topology View**: Network and server relationship mapping
- **Performance Metrics**: Resource utilization displays

## ✅ Element Validation Matrix

### Table Validation
| Element | Selector | Validation Criteria |
|---------|----------|-------------------|
| Repository Table | `table.repositories tbody tr` | Row count matches API data |
| Fabric Table | `table.fabrics tbody tr` | CRD status indicators correct |
| Connection Table | `table.connections tbody tr` | Connection type and status |
| Server Table | `table.servers tbody tr` | Server role and health status |

### Form Validation
| Element | Selector | Validation Criteria |
|---------|----------|-------------------|
| Repository Form | `form#add-repository` | All fields validate correctly |
| Authentication Fields | `select[name="authType"]` | Options match backend support |
| URL Input | `input[name="url"]` | Git URL format validation |
| Submit Button | `button[type="submit"]` | Enabled only when form valid |

### Status Element Validation
| Element | Selector | Validation Criteria |
|---------|----------|-------------------|
| Health Icons | `.status-icon` | Color matches actual health state |
| Loading Spinners | `.spinner, .loading` | Appear during async operations |
| Success Alerts | `.alert-success` | Show after successful operations |
| Error Messages | `.alert-danger, .error` | Display validation/operation errors |

## 📊 Responsive Design Validation

### Breakpoint Testing
- **Mobile (320px-767px)**: Navigation collapses, tables scroll horizontally
- **Tablet (768px-1023px)**: Optimized layout for touch interaction
- **Desktop (1024px+)**: Full feature visibility and functionality

### Element Behavior
- **Navigation**: Hamburger menu on mobile, full sidebar on desktop
- **Tables**: Horizontal scroll on mobile, full width on desktop
- **Forms**: Stack vertically on mobile, inline on desktop
- **Modals**: Full-screen on mobile, overlay on desktop

## 🖼️ Visual Element Requirements

### Styling Consistency
- **Bootstrap Classes**: Proper use of Bootstrap 5.3 component classes
- **Color Scheme**: Consistent color palette across all elements
- **Typography**: Readable font sizes and weights
- **Spacing**: Consistent margins and padding

### Interactive States
- **Hover Effects**: Visual feedback for clickable elements
- **Focus States**: Keyboard navigation accessibility
- **Active States**: Clear indication of selected elements
- **Disabled States**: Proper visual indication of unavailable actions

## 🔧 Element Testing Patterns

### Presence Testing
```typescript
// Verify element exists and is visible
await expect(page.locator('[data-testid="repository-table"]')).toBeVisible();

// Check element count matches expected data
const rowCount = await page.locator('tbody tr').count();
expect(rowCount).toBe(expectedRepositoryCount);
```

### Functionality Testing
```typescript
// Test form submission
await page.fill('input[name="repository-name"]', 'Test Repo');
await page.click('button[type="submit"]');
await expect(page.locator('.alert-success')).toBeVisible();

// Test interactive elements
await page.hover('.repository-row');
await expect(page.locator('.action-buttons')).toBeVisible();
```

### State Consistency Testing
```typescript
// Verify element state matches data state
const apiResponse = await page.request.get('/api/v1/repositories');
const tableRows = await page.locator('tbody tr').count();
expect(tableRows).toBe(apiResponse.data.length);
```

## 🚨 Common Element Issues

### Empty State Problems
- **Missing Messages**: Empty tables without explanatory text
- **Broken Layouts**: UI elements not handling empty states properly
- **Action Availability**: Forms/buttons available when they shouldn't be

### Loading State Issues
- **Missing Spinners**: No indication of loading operations
- **Stuck Loading**: Spinners that don't disappear after completion
- **Inconsistent States**: Mixed loading and loaded content

### Responsive Failures
- **Mobile Navigation**: Navigation not accessible on small screens
- **Table Overflow**: Tables breaking layout on mobile devices
- **Form Usability**: Forms difficult to use on touch devices

## 📏 Performance Requirements

### Rendering Performance
- **Initial Paint**: <800ms for page elements to appear
- **Interactive Ready**: <1200ms for all elements functional
- **Table Rendering**: <500ms for data table population
- **Form Responsiveness**: <100ms for input feedback

### Memory Usage
- **DOM Overhead**: Minimal memory footprint for element management
- **Event Listeners**: Proper cleanup to prevent memory leaks
- **Dynamic Content**: Efficient creation/destruction of dynamic elements

## 🔍 Accessibility Validation

### WCAG Compliance
- **Alt Text**: Images have descriptive alt attributes
- **Keyboard Navigation**: All interactive elements keyboard accessible
- **Color Contrast**: Text meets minimum contrast requirements
- **Screen Reader**: Proper ARIA labels and roles

### Usability Testing
- **Tab Order**: Logical keyboard navigation sequence
- **Focus Indicators**: Clear visual focus indicators
- **Error Communication**: Screen reader accessible error messages
- **Form Labels**: Proper label association with form inputs

---
*Auto-generated from test evidence*  
*Last Updated: 2025-08-25*  
*Bootstrap Version: 5.3 + vanilla JavaScript*