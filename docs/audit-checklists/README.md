# CNOC GUI Audit Checklists

Comprehensive page-by-page testing checklists for systematic GUI validation in Cloud NetOps Command (CNOC).

## Purpose

This documentation addresses **GitHub Issue #6: GUI Audit Documentation** by providing systematic checklists that ensure thorough, methodical testing coverage for every page in CNOC. These checklists eliminate guesswork and missed issues by defining exactly what needs to be validated and what the correct state should be.

## Problem Statement Addressed

- **Multiple audit attempts have missed obvious issues** → Systematic checklists prevent oversight
- **No systematic checklist defining validation requirements** → Every page now has comprehensive checklist  
- **Unclear correct state definitions** → Expected state clearly defined for each element
- **Unknown test coverage mapping** → Each element mapped to specific test files

## Structure

Each page has a dedicated audit checklist following this standardized format:

```
docs/audit-checklists/
├── README.md                           # This overview and usage guide
├── audit_coverage_summary.md           # Overall coverage analysis
├── dashboard_audit_checklist.md        # Dashboard (/) validation
├── vpcs_audit_checklist.md            # VPCs page validation
├── connections_audit_checklist.md     # Connections page validation
├── servers_audit_checklist.md         # Servers page validation
├── switches_audit_checklist.md        # Switches page validation
├── external_systems_audit_checklist.md # External Systems validation
├── switch_groups_audit_checklist.md   # Switch Groups validation
├── vlan_namespaces_audit_checklist.md # VLAN Namespaces validation
├── vpc_peerings_audit_checklist.md    # VPC Peerings validation
├── vpc_attachments_audit_checklist.md # VPC Attachments validation
├── external_attachments_audit_checklist.md # External Attachments validation
├── external_peerings_audit_checklist.md    # External Peerings validation
├── ipv4_namespaces_audit_checklist.md      # IPv4 Namespaces validation
├── all_crds_audit_checklist.md             # All CRDs overview validation
└── fabrics_audit_checklist.md              # Fabrics page validation
```

## Audit Checklist Format

Each checklist follows this comprehensive structure:

### 1. Page Overview
- URL and route information
- Primary purpose and functionality
- Key user workflows

### 2. Navigation Elements
- Sidebar navigation state and badges
- Breadcrumb navigation
- Page title and headers
- Active page indicators

### 3. Data Display Elements
- Statistics cards and metrics
- Data tables and lists
- Status indicators and badges
- Charts and visualizations

### 4. Interactive Elements
- Buttons and their actions
- Forms and input validation
- Filters and search functionality
- Modals and dialogs

### 5. Visual Design Elements
- Bootstrap styling consistency
- Responsive design behavior
- Icon usage and theming
- Color scheme adherence

### 6. Performance Requirements
- Page load time expectations
- Data accuracy requirements
- Real-time update behavior

### 7. Error States
- Empty data handling
- 404 and error page behavior
- Validation error display
- Network failure handling

### 8. Test Coverage Mapping
- Specific test files covering each element
- Function names and line numbers
- Coverage gaps requiring new tests

### 9. Element Inventory
Comprehensive table format:

| Element | Location | Expected State | Current Test Coverage | Gap Analysis |
|---------|----------|----------------|---------------------|--------------|
| Create Button | Header area | Visible, clickable, opens modal | test/web/buttons_test.go:45 | ✅ Covered |
| Filter Dropdown | Filters section | Shows options, filters data | ❌ No coverage | 🔴 Gap: Need filter test |

### 10. Coverage Gap Analysis
- Missing test coverage identification
- Recommended new test creation
- Priority levels for gap resolution

## Usage Instructions

### For Manual Testing
1. Open the relevant page checklist
2. Navigate to the page URL
3. Go through each section systematically
4. Check off each validation item
5. Document any failures or discrepancies

### For Automated Testing
1. Review test coverage mapping
2. Identify gaps in automated coverage
3. Create new tests for uncovered elements
4. Update checklist with new test references

### For Continuous Integration
- Reference checklists in PR reviews
- Ensure new features update relevant checklists
- Use gap analysis to prioritize test development

## Quality Standards

### Completeness Requirements
- ✅ 100% element coverage for each page
- ✅ Clear pass/fail criteria for every validation item
- ✅ Specific test file references with line numbers
- ✅ Actionable gap identification for missing coverage
- ✅ Consistent format across all documents

### Validation Criteria
Each checklist item must specify:
- **Element**: What UI component is being tested
- **Expected State**: The correct appearance/behavior
- **Test Coverage**: Which automated tests validate this
- **Gap Status**: Whether coverage is complete or missing

## Integration with FORGE Symphony

These audit checklists integrate with the existing **Issue #5 Comprehensive GUI Testing Framework** by:

- Providing systematic input for test generation
- Mapping manual validation to automated coverage
- Identifying test development priorities
- Ensuring comprehensive validation coverage

## Test-Driven Documentation Approach

Following **FORGE Test-Driven Development** methodology:

1. **RED PHASE**: Tests validate documentation exists and is complete
2. **GREEN PHASE**: Create comprehensive audit checklists  
3. **REFACTOR PHASE**: Organize for maximum usability
4. **EVIDENCE PHASE**: Quantitative validation of coverage completeness

## Continuous Improvement

This documentation is living and should be updated when:
- New pages are added to CNOC
- UI elements are modified or added
- New test coverage is implemented
- Gaps are identified during audits

## Related Issues

- **GitHub Issue #5**: Comprehensive GUI Testing Framework
- **GitHub Issue #6**: GUI Audit Documentation (this deliverable)
- **Navigation audit reports**: Previous audit attempts and lessons learned

---

*This documentation enables systematic, thorough GUI audits and eliminates the guesswork that has led to missed issues in previous audit attempts.*