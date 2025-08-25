# CNOC Documentation Framework

**Status**: Production-Ready Documentation Architecture  
**Methodology**: Living Documentation + Behavior-Driven Development (BDD) + Specification by Example (SbE)  
**Last Updated**: 2025-08-25  

## Navigation

### 📋 [00-overview/](./00-overview/) - Project Overview
**Start here for project introduction and quickstart**
- Project mission and architecture overview
- Installation and quick-start guides
- System capabilities and feature summary
- Developer onboarding checklist

### 📐 [01-specifications/](./01-specifications/) - Canonical System Specifications  
**Single source of truth for system behavior**
- [domain-models/](./01-specifications/domain-models/) - Domain-Driven Design specifications
- [api-contracts/](./01-specifications/api-contracts/) - API contracts and interface specifications
- [state-machines/](./01-specifications/state-machines/) - System state transition specifications

### 🏗️ [02-architecture/](./02-architecture/) - Technical Architecture
**Architectural decisions and system design**
- [decisions/](./02-architecture/decisions/) - Architecture Decision Records (ADRs)
- [diagrams/](./02-architecture/diagrams/) - System architecture diagrams and models

### ⚙️ [03-operations/](./03-operations/) - Operational Procedures
**Production operations and deployment**
- [runbooks/](./03-operations/runbooks/) - Operational runbooks and procedures
- [deployment/](./03-operations/deployment/) - Deployment procedures and GitOps workflows

### 🧪 [04-testing/](./04-testing/) - Testing Framework
**Comprehensive testing and validation documentation**
- [e2e-scenarios/](./04-testing/e2e-scenarios/) - End-to-end test scenario definitions
- [validation-suites/](./04-testing/validation-suites/) - System validation test suites

### 📊 [05-evidence/](./05-evidence/) - Implementation Evidence
**FORGE methodology evidence and validation reports**
- [implementation/](./05-evidence/implementation/) - Implementation completion evidence
- [validation/](./05-evidence/validation/) - System validation reports  
- [audit/](./05-evidence/audit/) - System audit reports and findings

## Documentation Principles

### Living Documentation
- **Always Current**: Documentation updated with every change
- **Executable**: Specifications drive tests and behavior
- **Single Source**: No duplication, canonical references only
- **Self-Validating**: Documentation validates against live system

### Behavior-Driven Development (BDD)
- **Specification by Example**: Concrete examples drive understanding
- **Acceptance Criteria**: Clear, testable success conditions
- **Stakeholder Language**: Business terminology throughout
- **Executable Specifications**: Features become automated tests

### Information Architecture
- **Hierarchical Organization**: Logical progression from overview to detail
- **Cross-Reference Navigation**: Clear links between related concepts
- **Version Control Integration**: Git-based change tracking
- **Search Optimization**: Structured for easy information discovery

## Related Structures

### Testing Framework: [../tests-new/](../tests-new/)
**Executable test suites aligned with documentation**
- [e2e/scenarios/](../tests-new/e2e/scenarios/) - End-to-end test implementations
- [system/](../tests-new/system/) - System-level integration tests
- [integration/](../tests-new/integration/) - Component integration tests

### Executable Specifications: [../specifications-new/](../specifications-new/)
**BDD features and contract definitions**
- [features/](../specifications-new/features/) - Gherkin feature files
- [contracts/](../specifications-new/contracts/) - API and service contracts
- [state/](../specifications-new/state/) - State validation specifications

## Maintenance

### Document Ownership
- **Architecture**: model-driven-architect agent
- **Testing**: testing-validation-engineer agent  
- **Operations**: infrastructure-deployment-specialist agent
- **Evidence**: quality-performance-specialist agent

### Update Procedures
1. **Change Detection**: Automated scanning for documentation drift
2. **Validation**: Continuous integration validates docs against system
3. **Review Process**: Technical review for all documentation changes
4. **Archive Process**: Systematic archival of obsolete information

### Quality Gates
- **Completeness**: All system features documented
- **Accuracy**: Documentation matches live system behavior
- **Accessibility**: Information easily discoverable by role
- **Maintainability**: Clear ownership and update procedures

---

**🤖 Generated with Claude Code - Living Documentation Framework**  
*This document is automatically validated against system state*