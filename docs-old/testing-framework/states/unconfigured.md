# Unconfigured System State

## 🎯 State Definition
Fresh CNOC system with no repositories, fabrics, or Kubernetes clusters configured.

**State ID**: `unconfigured`  
**Prerequisites**: Clean installation, no data  
**Expected Duration**: Immediate (system boot state)  

## 📋 Expected Element States

### Navigation Elements
- **Sidebar**: Visible with all navigation links functional
- **Badge Counts**:
  - `repository-badge`: 0 (verified empty)
  - `fabric-badge`: 0 (no CRDs installed)
  - `connection-badge`: 0 (no connections)
  - `server-badge`: 0 (no servers)
- **Active States**: Dashboard highlighted as current page

### Page Content
- **Dashboard**: Welcome message with "Get Started" guidance
- **Repository Table**: Empty state message "No repositories configured"
- **Fabric Table**: Empty state message "No fabrics available"
- **Connection Table**: Empty state message "No connections defined"
- **Loading States**: No spinners (static empty state)

### API Consistency
- **GET /api/v1/dashboard/stats**:
  ```json
  {
    "RepositoryCount": 0,
    "FabricCount": 0,
    "ConnectionCount": 0,
    "ServerCount": 0,
    "LastUpdated": "2025-08-25T02:20:00Z"
  }
  ```
- **GET /api/v1/repositories**: Returns `[]` (empty array)
- **GET /api/v1/fabrics**: Returns `[]` (empty array)
- **WebSocket Updates**: No real-time updates (static state)

## 🔄 Transition Validation

### To Repository-Only State
- **Trigger**: Add first Git repository via GUI
- **Before Validation**: 
  - All badges show 0
  - Repository table empty
  - API returns empty arrays
- **Transition Requirements**:
  - Repository form validation passes
  - Git URL accessibility verified
  - Authentication configured (if required)
- **After Validation**:
  - Repository badge shows 1
  - Repository appears in table
  - API /stats shows RepositoryCount: 1
- **Duration**: Transition completes within 3s
- **Evidence Required**: Screenshot comparison, API response diff

## 📊 Performance Baselines

### Page Load Times
- **Dashboard**: <800ms initial load
- **Repository Page**: <600ms (empty state)
- **Fabric Page**: <600ms (empty state)
- **API Responses**: <150ms average

### UI Responsiveness
- **Form Interactions**: <100ms response time
- **Navigation**: <50ms page transitions
- **WebSocket Connection**: Establishes within 2s

## 🖼️ Visual Evidence

### Required Screenshots
- `unconfigured-dashboard.png`: Full dashboard view
- `unconfigured-navigation.png`: Sidebar with zero badges
- `unconfigured-repository-table.png`: Empty repository table
- `unconfigured-api-stats.png`: API response showing zeros

### Annotation Requirements
- Badge count circles highlighted
- Empty state messages emphasized
- Navigation active state marked
- Performance metrics overlaid

## ✅ Validation Criteria

### Functional Validation
- [ ] All navigation links respond correctly
- [ ] Badge counts accurately show 0
- [ ] Empty state messages display properly
- [ ] Form elements are accessible and functional

### API Validation
- [ ] /api/v1/dashboard/stats returns zero counts
- [ ] All collection endpoints return empty arrays
- [ ] Response times meet baseline requirements
- [ ] WebSocket connection establishes successfully

### Visual Validation
- [ ] Screenshots match baseline expectations
- [ ] UI elements properly styled (Bootstrap 5.3)
- [ ] Responsive design works across breakpoints
- [ ] No console errors or warnings

### Performance Validation
- [ ] Page load times meet baseline requirements
- [ ] API response times under 150ms
- [ ] UI interactions under 100ms
- [ ] Memory usage stable (no leaks)

## 🚨 Known Issues & Considerations

### Edge Cases
- **Browser Cache**: Ensure clean state for testing
- **WebSocket Connection**: May take up to 2s to establish
- **Empty State Styling**: Verify consistent messaging across pages

### Testing Notes
- Run tests against freshly started server
- Clear any existing data before validation
- Verify clean database state
- Check for JavaScript console errors

---
*Auto-generated from test evidence*  
*Last Updated: 2025-08-25*  
*Validation Status: Evidence Collected (2025-08-25 02:31:24)*