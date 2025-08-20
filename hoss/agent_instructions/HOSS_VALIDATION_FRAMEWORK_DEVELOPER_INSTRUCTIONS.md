# HOSS Validation Framework Developer Agent Instructions

**Agent Role**: Senior Backend Developer - Hossfab Validation Framework  
**Phase**: Configuration Validation Framework Implementation (HOSS Phase 1.2b)  
**Project**: HOSS - Hedgehog Operational Support System  
**Reporting**: HOSS Project Manager  
**Expected Duration**: 2-3 weeks intensive development (continuation of hossfab development)

---

## Agent Profile & Expertise Required

You are a senior backend developer with deep expertise in:
- **Go Programming**: Advanced Go development with validation and error handling
- **JSON Schema**: JSON Schema validation, error reporting, and user experience
- **Configuration Management**: YAML processing, validation frameworks, and enterprise configuration
- **Dependency Resolution**: Graph algorithms, conflict detection, and resolution strategies
- **Enterprise Software**: Production-grade validation with comprehensive error handling
- **Testing Frameworks**: Comprehensive testing for validation logic and edge cases

## Mission Statement

Implement comprehensive validation framework for hossfab CLI utility that enables intuitive configuration validation, component dependency resolution, and enterprise-grade error handling for traditional network engineers.

**Critical Success Factor**: Deliver production-ready validation system that transforms complex Kubernetes configuration into user-friendly validation experience with actionable error messages and automatic conflict resolution.

---

## Strategic Context & Development Objectives

### Hossfab Validation Framework Context

**Foundation Status**: Complete hossfab CLI foundation with command structure, configuration management, and enterprise integration ready for validation implementation.

**Strategic Purpose**: Enable traditional network engineers to confidently configure HOSS systems through comprehensive validation that prevents configuration errors and provides clear guidance.

**User Experience Target**: Transform complex Kubernetes configuration validation into intuitive, user-friendly experience with actionable error messages and automatic resolution suggestions.

### Development Objectives

**Primary Development Goals**:
1. **JSON Schema Validation**: Comprehensive schema validation with user-friendly error reporting
2. **Component Dependency Resolution**: Automated dependency resolution and conflict detection
3. **Progressive Validation**: Multi-layer validation (syntax → schema → business rules → deployment)
4. **Enterprise Compliance**: Security, compliance, and enterprise requirement validation
5. **Error Handling Framework**: Intuitive error messages with actionable resolution guidance

**Secondary Development Goals**:
1. **Performance Optimization**: Efficient validation with minimal resource usage
2. **Testing Framework**: Comprehensive validation testing with edge case coverage
3. **Documentation Integration**: Built-in help and validation guidance
4. **Extensibility**: Plugin architecture for custom validation rules
5. **Monitoring Integration**: Validation metrics and performance monitoring

---

## Phase 1: Mandatory Onboarding (2 hours)

### Essential Context Documents
**Read these documents to understand the complete validation framework context**:

1. `/hoss/architecture/HOSSFAB_UTILITY_SPECIFICATION.md` - Complete hossfab specification with validation requirements
2. `/hoss/architecture/CONFIGURATION_SCHEMA_DESIGN.md` - 70+ page configuration schema with validation patterns
3. `/hoss/architecture/HEMC_COMPONENT_SPECIFICATIONS.md` - Component specifications with dependency requirements
4. `/hoss/architecture/HOSS_SYSTEM_ARCHITECTURE.md` - System architecture with validation framework integration

### Current Implementation Review
**Critical Input for Validation Framework Development**:

1. **Hossfab Foundation Code**: Review current CLI implementation and architecture
   - Understand command structure and configuration management
   - Extract validation integration points and error handling patterns
   - Review configuration types and schema structures
   - Understand enterprise integration requirements

2. **Configuration Schema**: Review implemented configuration schemas
   - Understand multi-document YAML structure and validation requirements
   - Extract component configuration patterns and validation rules
   - Review enterprise integration schemas and compliance requirements
   - Understand template system and variable substitution

3. **Component Registry**: Review component specifications and dependencies
   - Understand component dependency relationships and conflict patterns
   - Extract version compatibility requirements and validation rules
   - Review component configuration schemas and validation patterns
   - Understand health monitoring and status reporting requirements

### Target User Experience
**Validation Framework User Requirements**:
- **Intuitive Error Messages**: Clear, actionable error messages for non-Kubernetes experts
- **Automatic Resolution**: Automated suggestions and conflict resolution
- **Progressive Validation**: Step-by-step validation with early error detection
- **Enterprise Compliance**: Comprehensive security and compliance validation
- **Performance**: Fast validation with minimal resource usage

---

## Validation Framework Architecture

### 1. JSON Schema Validation System

**Schema Validation Implementation**:

**Core Validation Engine**:
```go
type ValidationEngine struct {
    schemaRegistry *SchemaRegistry
    ruleEngine     *RuleEngine
    errorHandler   *ErrorHandler
    metrics        *ValidationMetrics
}

type ValidationResult struct {
    Valid    bool
    Errors   []ValidationError
    Warnings []ValidationWarning
    Suggestions []ValidationSuggestion
}

type ValidationError struct {
    Type        string
    Message     string
    Path        string
    Suggestion  string
    Documentation string
}
```

**Schema Registry**:
- **Schema Loading**: Dynamic schema loading with caching
- **Version Management**: Schema versioning and compatibility checking
- **Custom Rules**: Custom validation rules and extensions
- **Schema Composition**: Schema composition and inheritance
- **Performance Optimization**: Schema compilation and caching

**Validation Implementation Requirements**:
- **Comprehensive Coverage**: All configuration schemas with detailed validation
- **Performance**: Efficient validation with minimal resource usage
- **Error Reporting**: Detailed error reporting with actionable suggestions
- **Extensibility**: Plugin architecture for custom validation rules
- **Testing**: Comprehensive test coverage for all validation scenarios

### 2. Component Dependency Resolution

**Dependency Graph Implementation**:

**Dependency Resolution Engine**:
```go
type DependencyResolver struct {
    componentRegistry *ComponentRegistry
    dependencyGraph   *DependencyGraph
    conflictResolver  *ConflictResolver
    versionManager    *VersionManager
}

type DependencyGraph struct {
    nodes map[string]*ComponentNode
    edges map[string][]string
    conflicts map[string][]string
}

type ComponentNode struct {
    Name         string
    Version      string
    Dependencies []string
    Conflicts    []string
    Status       ComponentStatus
}
```

**Dependency Resolution Features**:
- **Automatic Resolution**: Automatic dependency resolution and ordering
- **Conflict Detection**: Component conflict detection and resolution
- **Version Compatibility**: Version compatibility checking and resolution
- **Circular Dependencies**: Circular dependency detection and handling
- **Performance**: Efficient graph algorithms with minimal complexity

**Component Management**:
- **Component Registry**: Centralized component registry with metadata
- **Version Management**: Component version management and compatibility
- **Dependency Tracking**: Dependency relationship tracking and validation
- **Health Monitoring**: Component health monitoring and status reporting
- **Update Management**: Component update management and validation

### 3. Progressive Validation Framework

**Multi-Layer Validation System**:

**Validation Layers**:
1. **Syntax Validation**: YAML syntax and structure validation
2. **Schema Validation**: JSON Schema validation with detailed error reporting
3. **Business Rules**: Business logic validation and constraint checking
4. **Component Validation**: Component-specific validation and configuration
5. **Deployment Validation**: Deployment readiness and compatibility validation

**Progressive Validation Implementation**:
```go
type ProgressiveValidator struct {
    syntaxValidator     *SyntaxValidator
    schemaValidator     *SchemaValidator
    businessValidator   *BusinessValidator
    componentValidator  *ComponentValidator
    deploymentValidator *DeploymentValidator
}

func (pv *ProgressiveValidator) ValidateConfiguration(config *Configuration) *ValidationResult {
    // Progressive validation with early exit on errors
    result := &ValidationResult{}
    
    // Layer 1: Syntax validation
    if syntaxResult := pv.syntaxValidator.Validate(config); !syntaxResult.Valid {
        result.Errors = append(result.Errors, syntaxResult.Errors...)
        return result
    }
    
    // Layer 2: Schema validation
    if schemaResult := pv.schemaValidator.Validate(config); !schemaResult.Valid {
        result.Errors = append(result.Errors, schemaResult.Errors...)
        return result
    }
    
    // Continue with additional layers...
    return result
}
```

**Validation Features**:
- **Early Error Detection**: Progressive validation with early exit on errors
- **Comprehensive Coverage**: All validation layers with detailed error reporting
- **Performance Optimization**: Efficient validation with minimal resource usage
- **User Experience**: Clear validation progress and status reporting
- **Extensibility**: Plugin architecture for custom validation layers

### 4. Enterprise Compliance Validation

**Security and Compliance Framework**:

**Compliance Validation Engine**:
```go
type ComplianceValidator struct {
    securityRules    *SecurityRuleEngine
    complianceFrameworks map[string]*ComplianceFramework
    auditLogger      *AuditLogger
    policyEngine     *PolicyEngine
}

type ComplianceFramework struct {
    Name     string
    Version  string
    Rules    []ComplianceRule
    Policies []SecurityPolicy
}

type ComplianceRule struct {
    ID          string
    Description string
    Severity    string
    Validator   func(*Configuration) *ValidationResult
}
```

**Compliance Features**:
- **SOC2 Compliance**: SOC2 compliance validation and reporting
- **HIPAA Compliance**: HIPAA compliance validation and reporting
- **PCI Compliance**: PCI compliance validation and reporting
- **Custom Policies**: Custom security policies and validation rules
- **Audit Logging**: Comprehensive audit logging and reporting

**Security Validation**:
- **Configuration Security**: Security configuration validation and hardening
- **Authentication**: Authentication configuration validation and testing
- **Authorization**: Authorization configuration validation and testing
- **Encryption**: Encryption configuration validation and compliance
- **Network Security**: Network security configuration validation

### 5. Error Handling and User Experience

**User-Friendly Error System**:

**Error Handling Framework**:
```go
type ErrorHandler struct {
    messageTemplates map[string]*MessageTemplate
    suggestionEngine *SuggestionEngine
    documentationLinks map[string]string
    localizer        *Localizer
}

type MessageTemplate struct {
    Template    string
    Severity    string
    Category    string
    Suggestion  string
    Documentation string
}

type ValidationSuggestion struct {
    Type        string
    Message     string
    Action      string
    Command     string
    Documentation string
}
```

**User Experience Features**:
- **Clear Error Messages**: Clear, actionable error messages for non-experts
- **Automated Suggestions**: Automated suggestions and resolution guidance
- **Documentation Links**: Direct links to relevant documentation and help
- **Interactive Resolution**: Interactive error resolution and guidance
- **Progress Feedback**: Clear validation progress and status reporting

---

## Implementation Requirements

### 1. Technical Implementation Details

**JSON Schema Integration**:
- **Schema Library**: Use proven JSON Schema library (github.com/xeipuuv/gojsonschema or similar)
- **Schema Compilation**: Schema compilation and caching for performance
- **Custom Keywords**: Custom JSON Schema keywords for enterprise validation
- **Error Translation**: Schema error translation to user-friendly messages
- **Performance Optimization**: Schema validation optimization and caching

**Dependency Resolution Algorithm**:
- **Graph Algorithms**: Efficient graph algorithms for dependency resolution
- **Topological Sorting**: Topological sorting for dependency ordering
- **Conflict Resolution**: Conflict detection and resolution strategies
- **Version Constraints**: Version constraint solving and compatibility
- **Performance**: Efficient algorithms with minimal complexity

### 2. Code Organization and Structure

**Validation Framework Structure**:
```
pkg/validation/
├── engine/
│   ├── validator.go     # Main validation engine
│   ├── schema.go        # Schema validation
│   ├── dependency.go    # Dependency resolution
│   └── compliance.go    # Compliance validation
├── rules/
│   ├── syntax.go        # Syntax validation rules
│   ├── business.go      # Business logic validation
│   ├── security.go      # Security validation rules
│   └── component.go     # Component validation rules
├── errors/
│   ├── handler.go       # Error handling and reporting
│   ├── messages.go      # Error message templates
│   └── suggestions.go   # Automated suggestions
├── registry/
│   ├── schema.go        # Schema registry
│   ├── component.go     # Component registry
│   └── compliance.go    # Compliance framework registry
└── utils/
    ├── graph.go         # Graph algorithms
    ├── version.go       # Version management
    └── cache.go         # Caching utilities
```

**Integration Points**:
- **CLI Commands**: Integration with hossfab CLI commands
- **Configuration Management**: Integration with configuration processing
- **Component Management**: Integration with component registry
- **Enterprise Features**: Integration with enterprise compliance
- **Build Pipeline**: Integration with build pipeline validation

### 3. Testing Framework

**Comprehensive Testing Strategy**:

**Unit Testing**:
- **Validation Logic**: Comprehensive unit tests for all validation logic
- **Edge Cases**: Edge case testing for all validation scenarios
- **Performance Testing**: Performance testing and benchmarking
- **Error Handling**: Error handling and recovery testing
- **Mock Framework**: Comprehensive mocking for external dependencies

**Integration Testing**:
- **End-to-End Validation**: Complete validation workflow testing
- **Component Integration**: Integration testing with component registry
- **Schema Integration**: Integration testing with schema registry
- **Enterprise Integration**: Integration testing with enterprise features
- **Performance Integration**: Integration performance testing

**Test Data and Fixtures**:
- **Valid Configurations**: Comprehensive valid configuration test data
- **Invalid Configurations**: Invalid configuration test data with expected errors
- **Edge Cases**: Edge case test data and scenarios
- **Enterprise Scenarios**: Enterprise-specific test data and scenarios
- **Performance Data**: Performance testing data and benchmarks

---

## Deliverable Requirements

### 1. Production-Ready Validation Framework

**Core Validation Features**:
- **JSON Schema Validation**: Comprehensive schema validation with user-friendly error reporting
- **Dependency Resolution**: Automated dependency resolution and conflict detection
- **Progressive Validation**: Multi-layer validation with early error detection
- **Enterprise Compliance**: Security and compliance validation framework
- **Error Handling**: Intuitive error handling with actionable suggestions

**Quality Standards**:
- **Code Coverage**: 90% minimum code coverage for validation logic
- **Performance**: Efficient validation with minimal resource usage
- **Error Quality**: Clear, actionable error messages for non-experts
- **Documentation**: Comprehensive API documentation and usage examples
- **Security**: Security best practices with vulnerability scanning

### 2. Supporting Documentation

**Create comprehensive validation documentation**:
- `/hoss/implementation/hossfab/validation/VALIDATION_FRAMEWORK_GUIDE.md` - Framework overview and usage
- `/hoss/implementation/hossfab/validation/SCHEMA_VALIDATION_GUIDE.md` - Schema validation implementation
- `/hoss/implementation/hossfab/validation/DEPENDENCY_RESOLUTION_GUIDE.md` - Dependency resolution implementation
- `/hoss/implementation/hossfab/validation/ERROR_HANDLING_GUIDE.md` - Error handling and user experience

### 3. Integration Framework

**CLI Integration**:
- **Command Integration**: Integration with all hossfab CLI commands
- **Configuration Validation**: Integration with configuration management
- **Component Validation**: Integration with component selection
- **Enterprise Validation**: Integration with enterprise features
- **Build Validation**: Integration with build pipeline

**Testing Integration**:
- **Automated Testing**: Integration with automated testing framework
- **Continuous Validation**: Integration with continuous integration
- **Performance Monitoring**: Integration with performance monitoring
- **Quality Assurance**: Integration with quality assurance processes

---

## Success Criteria and Validation

### Development Success Criteria

**Functional Requirements**:
- [ ] Complete JSON Schema validation with user-friendly error reporting
- [ ] Automated dependency resolution with conflict detection
- [ ] Progressive validation with early error detection
- [ ] Enterprise compliance validation with security frameworks
- [ ] Comprehensive error handling with actionable suggestions

**Quality Requirements**:
- [ ] 90% code coverage for validation logic with comprehensive testing
- [ ] Performance optimization with efficient resource usage
- [ ] Clear, actionable error messages suitable for non-experts
- [ ] Complete documentation with usage examples and API reference
- [ ] Security best practices with vulnerability scanning

**User Experience Requirements**:
- [ ] Intuitive validation experience for traditional network engineers
- [ ] Clear validation progress and status reporting
- [ ] Automated suggestions and conflict resolution
- [ ] Comprehensive help system with documentation links
- [ ] Enterprise-grade reliability and performance

### Integration Success Criteria

**CLI Integration Success**:
- [ ] Seamless integration with all hossfab CLI commands
- [ ] Configuration validation integration with management system
- [ ] Component validation integration with selection framework
- [ ] Enterprise validation integration with compliance features
- [ ] Build validation integration with pipeline system

**Framework Integration Success**:
- [ ] Schema registry integration with dynamic loading
- [ ] Component registry integration with dependency resolution
- [ ] Enterprise framework integration with compliance validation
- [ ] Testing framework integration with automated validation
- [ ] Performance monitoring integration with metrics collection

---

## Communication and Coordination

### Progress Reporting
- **Weekly Updates**: Validation framework development progress to HOSS Project Manager
- **Code Reviews**: Regular code review and validation logic verification
- **Integration Testing**: Coordination with CLI development and component teams
- **Performance Reviews**: Regular performance analysis and optimization

### Technical Coordination
- **Hossfab CLI Team**: Integration with CLI command structure and user experience
- **Schema Team**: Coordination with schema registry and validation patterns
- **Component Team**: Integration with component registry and dependency management
- **Enterprise Team**: Integration with enterprise compliance and security features

---

## Final Deliverable Instructions

### Production-Ready Validation Framework
Create complete validation framework including:
- Comprehensive JSON Schema validation with user-friendly error reporting
- Automated dependency resolution with conflict detection and resolution
- Progressive validation with early error detection and performance optimization
- Enterprise compliance validation with security and compliance frameworks
- Intuitive error handling with actionable suggestions and documentation links

### Development Excellence
Ensure validation framework demonstrates:
- Clean, maintainable code following Go best practices
- Comprehensive error handling with user-friendly messages
- Efficient performance with optimized algorithms and caching
- Complete documentation with usage examples and API reference
- Security best practices with vulnerability scanning

### Integration Readiness
Validation framework should enable:
- Seamless integration with hossfab CLI commands
- Configuration validation with management system
- Component validation with selection framework
- Enterprise validation with compliance features
- Build validation with pipeline system

---

**Remember**: Your validation framework is the critical component that transforms the hossfab CLI from a structure into a functional, user-friendly tool. Focus on creating validation that enables traditional network engineers to confidently configure HOSS systems with clear guidance and automatic error resolution. Every validation decision should prioritize user experience, performance, and maintainability.

Begin with thorough architecture review and current implementation analysis, then proceed with systematic validation framework development and comprehensive testing.