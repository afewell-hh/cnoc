package registry

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ComponentRegistry manages component information and dependencies
type ComponentRegistry struct {
	components       map[string]*Component
	dependencyGraph  *DependencyGraph
	versionManager   *VersionManager
	conflictResolver *ConflictResolver
	registryPath     string
	mu               sync.RWMutex
}

// Component represents a HOSS component
type Component struct {
	ID           string            `yaml:"id" json:"id"`
	Name         string            `yaml:"name" json:"name"`
	Version      string            `yaml:"version" json:"version"`
	Description  string            `yaml:"description" json:"description"`
	Category     string            `yaml:"category" json:"category"`
	Dependencies []string          `yaml:"dependencies" json:"dependencies"`
	Conflicts    []string          `yaml:"conflicts" json:"conflicts"`
	Requirements ComponentRequirements `yaml:"requirements" json:"requirements"`
	Metadata     ComponentMetadata `yaml:"metadata" json:"metadata"`
	Status       ComponentStatus   `yaml:"status" json:"status"`
}

// ComponentRequirements represents component requirements
type ComponentRequirements struct {
	MinVersion       string            `yaml:"min_version" json:"min_version"`
	MaxVersion       string            `yaml:"max_version" json:"max_version"`
	Platform         []string          `yaml:"platform" json:"platform"`
	Resources        ResourceRequirements `yaml:"resources" json:"resources"`
	Capabilities     []string          `yaml:"capabilities" json:"capabilities"`
	SecurityContext  SecurityContext   `yaml:"security_context" json:"security_context"`
}

// ComponentMetadata represents component metadata
type ComponentMetadata struct {
	Author       string            `yaml:"author" json:"author"`
	License      string            `yaml:"license" json:"license"`
	Source       string            `yaml:"source" json:"source"`
	Documentation string           `yaml:"documentation" json:"documentation"`
	Tags         []string          `yaml:"tags" json:"tags"`
	Labels       map[string]string `yaml:"labels" json:"labels"`
	Annotations  map[string]string `yaml:"annotations" json:"annotations"`
}

// ComponentStatus represents component status
type ComponentStatus struct {
	Phase        string    `yaml:"phase" json:"phase"`
	Health       string    `yaml:"health" json:"health"`
	LastUpdated  time.Time `yaml:"last_updated" json:"last_updated"`
	Errors       []string  `yaml:"errors" json:"errors"`
	Warnings     []string  `yaml:"warnings" json:"warnings"`
}

// ResourceRequirements represents resource requirements
type ResourceRequirements struct {
	CPU    string `yaml:"cpu" json:"cpu"`
	Memory string `yaml:"memory" json:"memory"`
	Storage string `yaml:"storage" json:"storage"`
}

// SecurityContext represents security context
type SecurityContext struct {
	RunAsUser         int64    `yaml:"run_as_user" json:"run_as_user"`
	RunAsGroup        int64    `yaml:"run_as_group" json:"run_as_group"`
	ReadOnlyRootFS    bool     `yaml:"read_only_root_fs" json:"read_only_root_fs"`
	AllowPrivilegeEscalation bool `yaml:"allow_privilege_escalation" json:"allow_privilege_escalation"`
	Capabilities      []string `yaml:"capabilities" json:"capabilities"`
}

// DependencyGraph represents a component dependency graph
type DependencyGraph struct {
	nodes     map[string]*ComponentNode
	edges     map[string][]string
	conflicts map[string][]string
	mu        sync.RWMutex
}

// ComponentNode represents a node in the dependency graph
type ComponentNode struct {
	Component    *Component
	Dependencies []string
	Dependents   []string
	Conflicts    []string
	Resolved     bool
}

// VersionManager manages component versions
type VersionManager struct {
	versionConstraints map[string][]VersionConstraint
	mu                 sync.RWMutex
}

// VersionConstraint represents a version constraint
type VersionConstraint struct {
	Component  string `yaml:"component" json:"component"`
	Operator   string `yaml:"operator" json:"operator"`
	Version    string `yaml:"version" json:"version"`
	Constraint string `yaml:"constraint" json:"constraint"`
}

// ConflictResolver resolves component conflicts
type ConflictResolver struct {
	resolutionStrategies map[string]ConflictResolutionStrategy
	mu                   sync.RWMutex
}

// ConflictResolutionStrategy represents a conflict resolution strategy
type ConflictResolutionStrategy struct {
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
	Priority    int    `yaml:"priority" json:"priority"`
}

// DependencyResolution represents the result of dependency resolution
type DependencyResolution struct {
	Components       []string                `json:"components"`
	InstallOrder     []string                `json:"install_order"`
	Conflicts        []ComponentConflict     `json:"conflicts"`
	MissingDependencies []string             `json:"missing_dependencies"`
	Suggestions      []ResolutionSuggestion  `json:"suggestions"`
	Valid            bool                    `json:"valid"`
}

// ComponentConflict represents a component conflict
type ComponentConflict struct {
	Component1  string `json:"component1"`
	Component2  string `json:"component2"`
	Reason      string `json:"reason"`
	Resolution  string `json:"resolution"`
	Severity    string `json:"severity"`
}

// ResolutionSuggestion represents a suggestion for resolving issues
type ResolutionSuggestion struct {
	Type        string `json:"type"`
	Message     string `json:"message"`
	Action      string `json:"action"`
	Component   string `json:"component"`
	Priority    int    `json:"priority"`
}

// NewComponentRegistry creates a new component registry
func NewComponentRegistry() (*ComponentRegistry, error) {
	registryPath := os.Getenv("HOSS_COMPONENT_REGISTRY")
	if registryPath == "" {
		registryPath = filepath.Join("pkg", "validation", "components")
	}

	registry := &ComponentRegistry{
		components:       make(map[string]*Component),
		dependencyGraph:  NewDependencyGraph(),
		versionManager:   NewVersionManager(),
		conflictResolver: NewConflictResolver(),
		registryPath:     registryPath,
	}

	// Load default components
	if err := registry.loadDefaultComponents(); err != nil {
		return nil, fmt.Errorf("failed to load default components: %w", err)
	}

	return registry, nil
}

// NewDependencyGraph creates a new dependency graph
func NewDependencyGraph() *DependencyGraph {
	return &DependencyGraph{
		nodes:     make(map[string]*ComponentNode),
		edges:     make(map[string][]string),
		conflicts: make(map[string][]string),
	}
}

// NewVersionManager creates a new version manager
func NewVersionManager() *VersionManager {
	return &VersionManager{
		versionConstraints: make(map[string][]VersionConstraint),
	}
}

// NewConflictResolver creates a new conflict resolver
func NewConflictResolver() *ConflictResolver {
	return &ConflictResolver{
		resolutionStrategies: make(map[string]ConflictResolutionStrategy),
	}
}

// RegisterComponent registers a new component
func (cr *ComponentRegistry) RegisterComponent(component *Component) error {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	if component.ID == "" {
		return fmt.Errorf("component ID cannot be empty")
	}

	cr.components[component.ID] = component
	
	// Add to dependency graph
	cr.dependencyGraph.AddComponent(component)

	return nil
}

// GetComponent retrieves a component by ID
func (cr *ComponentRegistry) GetComponent(id string) (*Component, error) {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	component, exists := cr.components[id]
	if !exists {
		return nil, fmt.Errorf("component %s not found", id)
	}

	return component, nil
}

// ListComponents returns all registered components
func (cr *ComponentRegistry) ListComponents() []*Component {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	components := make([]*Component, 0, len(cr.components))
	for _, component := range cr.components {
		components = append(components, component)
	}

	return components
}

// ResolveDependencies resolves dependencies for a set of components
func (cr *ComponentRegistry) ResolveDependencies(ctx context.Context, componentIDs []string) (*DependencyResolution, error) {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	resolution := &DependencyResolution{
		Components:          []string{},
		InstallOrder:        []string{},
		Conflicts:           []ComponentConflict{},
		MissingDependencies: []string{},
		Suggestions:         []ResolutionSuggestion{},
		Valid:               true,
	}

	// Build dependency graph for selected components
	graph := cr.buildDependencyGraph(componentIDs)

	// Check for missing dependencies
	missing := cr.findMissingDependencies(graph)
	if len(missing) > 0 {
		resolution.MissingDependencies = missing
		resolution.Valid = false
		
		// Generate suggestions for missing dependencies
		for _, dep := range missing {
			resolution.Suggestions = append(resolution.Suggestions, ResolutionSuggestion{
				Type:      "missing_dependency",
				Message:   fmt.Sprintf("Enable required dependency: %s", dep),
				Action:    "enable",
				Component: dep,
				Priority:  1,
			})
		}
	}

	// Check for conflicts
	conflicts := cr.findConflicts(graph)
	if len(conflicts) > 0 {
		resolution.Conflicts = conflicts
		resolution.Valid = false
		
		// Generate suggestions for conflicts
		for _, conflict := range conflicts {
			resolution.Suggestions = append(resolution.Suggestions, ResolutionSuggestion{
				Type:      "conflict",
				Message:   fmt.Sprintf("Resolve conflict between %s and %s", conflict.Component1, conflict.Component2),
				Action:    "resolve",
				Component: conflict.Component1,
				Priority:  2,
			})
		}
	}

	// Perform topological sort for install order
	if resolution.Valid {
		order, err := cr.topologicalSort(graph)
		if err != nil {
			return nil, fmt.Errorf("failed to determine install order: %w", err)
		}
		resolution.InstallOrder = order
	}

	resolution.Components = componentIDs

	return resolution, nil
}

// AddComponent adds a component to the dependency graph
func (dg *DependencyGraph) AddComponent(component *Component) {
	dg.mu.Lock()
	defer dg.mu.Unlock()

	node := &ComponentNode{
		Component:    component,
		Dependencies: component.Dependencies,
		Dependents:   []string{},
		Conflicts:    component.Conflicts,
		Resolved:     false,
	}

	dg.nodes[component.ID] = node
	dg.edges[component.ID] = component.Dependencies
	dg.conflicts[component.ID] = component.Conflicts
}

// buildDependencyGraph builds a dependency graph for the given components
func (cr *ComponentRegistry) buildDependencyGraph(componentIDs []string) *DependencyGraph {
	graph := NewDependencyGraph()
	visited := make(map[string]bool)

	// Add components and their dependencies recursively
	for _, id := range componentIDs {
		cr.addComponentToDependencyGraph(graph, id, visited)
	}

	return graph
}

// addComponentToDependencyGraph adds a component and its dependencies to the graph
func (cr *ComponentRegistry) addComponentToDependencyGraph(graph *DependencyGraph, componentID string, visited map[string]bool) {
	if visited[componentID] {
		return
	}

	visited[componentID] = true

	component, exists := cr.components[componentID]
	if !exists {
		return
	}

	graph.AddComponent(component)

	// Add dependencies recursively
	for _, depID := range component.Dependencies {
		cr.addComponentToDependencyGraph(graph, depID, visited)
	}
}

// findMissingDependencies finds missing dependencies in the graph
func (cr *ComponentRegistry) findMissingDependencies(graph *DependencyGraph) []string {
	var missing []string

	for _, node := range graph.nodes {
		for _, depID := range node.Dependencies {
			if _, exists := graph.nodes[depID]; !exists {
				missing = append(missing, depID)
			}
		}
	}

	return missing
}

// findConflicts finds conflicts in the dependency graph
func (cr *ComponentRegistry) findConflicts(graph *DependencyGraph) []ComponentConflict {
	var conflicts []ComponentConflict

	for id1, node1 := range graph.nodes {
		for _, conflictID := range node1.Conflicts {
			if node2, exists := graph.nodes[conflictID]; exists {
				conflicts = append(conflicts, ComponentConflict{
					Component1: id1,
					Component2: conflictID,
					Reason:     fmt.Sprintf("%s conflicts with %s", node1.Component.Name, node2.Component.Name),
					Resolution: "Disable one of the conflicting components",
					Severity:   "error",
				})
			}
		}
	}

	return conflicts
}

// topologicalSort performs topological sort on the dependency graph
func (cr *ComponentRegistry) topologicalSort(graph *DependencyGraph) ([]string, error) {
	var result []string
	visited := make(map[string]bool)
	tempVisited := make(map[string]bool)

	// Visit all nodes
	for id := range graph.nodes {
		if !visited[id] {
			if err := cr.topologicalSortVisit(graph, id, visited, tempVisited, &result); err != nil {
				return nil, err
			}
		}
	}

	// Reverse the result
	for i := len(result)/2 - 1; i >= 0; i-- {
		opp := len(result) - 1 - i
		result[i], result[opp] = result[opp], result[i]
	}

	return result, nil
}

// topologicalSortVisit performs DFS visit for topological sort
func (cr *ComponentRegistry) topologicalSortVisit(graph *DependencyGraph, id string, visited, tempVisited map[string]bool, result *[]string) error {
	if tempVisited[id] {
		return fmt.Errorf("circular dependency detected involving component %s", id)
	}

	if visited[id] {
		return nil
	}

	tempVisited[id] = true

	// Visit dependencies
	for _, depID := range graph.edges[id] {
		if err := cr.topologicalSortVisit(graph, depID, visited, tempVisited, result); err != nil {
			return err
		}
	}

	tempVisited[id] = false
	visited[id] = true
	*result = append(*result, id)

	return nil
}

// loadDefaultComponents loads default components from the registry
func (cr *ComponentRegistry) loadDefaultComponents() error {
	// Define default components
	defaultComponents := []*Component{
		{
			ID:          "argocd",
			Name:        "ArgoCD",
			Version:     "v2.8.4",
			Description: "GitOps continuous delivery tool for Kubernetes",
			Category:    "gitops",
			Dependencies: []string{},
			Conflicts:   []string{},
			Requirements: ComponentRequirements{
				MinVersion: "v2.8.0",
				Platform:   []string{"linux/amd64", "linux/arm64"},
				Resources: ResourceRequirements{
					CPU:    "500m",
					Memory: "512Mi",
					Storage: "1Gi",
				},
			},
			Metadata: ComponentMetadata{
				Author:        "Argo Project",
				License:       "Apache-2.0",
				Source:        "https://github.com/argoproj/argo-cd",
				Documentation: "https://argo-cd.readthedocs.io/",
				Tags:          []string{"gitops", "deployment", "kubernetes"},
			},
			Status: ComponentStatus{
				Phase:       "stable",
				Health:      "healthy",
				LastUpdated: time.Now(),
			},
		},
		{
			ID:          "prometheus",
			Name:        "Prometheus",
			Version:     "v2.45.0",
			Description: "Monitoring system and time series database",
			Category:    "monitoring",
			Dependencies: []string{},
			Conflicts:   []string{},
			Requirements: ComponentRequirements{
				MinVersion: "v2.40.0",
				Platform:   []string{"linux/amd64", "linux/arm64"},
				Resources: ResourceRequirements{
					CPU:    "1000m",
					Memory: "2Gi",
					Storage: "50Gi",
				},
			},
			Metadata: ComponentMetadata{
				Author:        "Prometheus Team",
				License:       "Apache-2.0",
				Source:        "https://github.com/prometheus/prometheus",
				Documentation: "https://prometheus.io/docs/",
				Tags:          []string{"monitoring", "metrics", "alerting"},
			},
			Status: ComponentStatus{
				Phase:       "stable",
				Health:      "healthy",
				LastUpdated: time.Now(),
			},
		},
		{
			ID:          "grafana",
			Name:        "Grafana",
			Version:     "v10.1.0",
			Description: "Visualization and analytics platform",
			Category:    "monitoring",
			Dependencies: []string{"prometheus"},
			Conflicts:   []string{},
			Requirements: ComponentRequirements{
				MinVersion: "v10.0.0",
				Platform:   []string{"linux/amd64", "linux/arm64"},
				Resources: ResourceRequirements{
					CPU:    "500m",
					Memory: "1Gi",
					Storage: "10Gi",
				},
			},
			Metadata: ComponentMetadata{
				Author:        "Grafana Labs",
				License:       "AGPL-3.0",
				Source:        "https://github.com/grafana/grafana",
				Documentation: "https://grafana.com/docs/",
				Tags:          []string{"monitoring", "visualization", "dashboards"},
			},
			Status: ComponentStatus{
				Phase:       "stable",
				Health:      "healthy",
				LastUpdated: time.Now(),
			},
		},
		{
			ID:          "loki",
			Name:        "Loki",
			Version:     "v2.9.0",
			Description: "Log aggregation system",
			Category:    "logging",
			Dependencies: []string{},
			Conflicts:   []string{},
			Requirements: ComponentRequirements{
				MinVersion: "v2.8.0",
				Platform:   []string{"linux/amd64", "linux/arm64"},
				Resources: ResourceRequirements{
					CPU:    "500m",
					Memory: "1Gi",
					Storage: "20Gi",
				},
			},
			Metadata: ComponentMetadata{
				Author:        "Grafana Labs",
				License:       "AGPL-3.0",
				Source:        "https://github.com/grafana/loki",
				Documentation: "https://grafana.com/docs/loki/",
				Tags:          []string{"logging", "aggregation", "observability"},
			},
			Status: ComponentStatus{
				Phase:       "stable",
				Health:      "healthy",
				LastUpdated: time.Now(),
			},
		},
		{
			ID:          "cert-manager",
			Name:        "cert-manager",
			Version:     "v1.13.0",
			Description: "X.509 certificate management for Kubernetes",
			Category:    "security",
			Dependencies: []string{},
			Conflicts:   []string{},
			Requirements: ComponentRequirements{
				MinVersion: "v1.12.0",
				Platform:   []string{"linux/amd64", "linux/arm64"},
				Resources: ResourceRequirements{
					CPU:    "100m",
					Memory: "128Mi",
					Storage: "1Gi",
				},
			},
			Metadata: ComponentMetadata{
				Author:        "cert-manager maintainers",
				License:       "Apache-2.0",
				Source:        "https://github.com/cert-manager/cert-manager",
				Documentation: "https://cert-manager.io/docs/",
				Tags:          []string{"security", "certificates", "tls"},
			},
			Status: ComponentStatus{
				Phase:       "stable",
				Health:      "healthy",
				LastUpdated: time.Now(),
			},
		},
	}

	// Register each component
	for _, component := range defaultComponents {
		if err := cr.RegisterComponent(component); err != nil {
			return fmt.Errorf("failed to register component %s: %w", component.ID, err)
		}
	}

	return nil
}

// GetComponentsByCategory returns components filtered by category
func (cr *ComponentRegistry) GetComponentsByCategory(category string) []*Component {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	var components []*Component
	for _, component := range cr.components {
		if component.Category == category {
			components = append(components, component)
		}
	}

	return components
}

// GetDependents returns components that depend on the given component
func (cr *ComponentRegistry) GetDependents(componentID string) []*Component {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	var dependents []*Component
	for _, component := range cr.components {
		for _, depID := range component.Dependencies {
			if depID == componentID {
				dependents = append(dependents, component)
				break
			}
		}
	}

	return dependents
}

// ValidateComponentConfig validates a component configuration
func (cr *ComponentRegistry) ValidateComponentConfig(componentID string, config map[string]interface{}) error {
	component, err := cr.GetComponent(componentID)
	if err != nil {
		return fmt.Errorf("failed to get component %s: %w", componentID, err)
	}

	// Validate component requirements
	if err := cr.validateComponentRequirements(component, config); err != nil {
		return fmt.Errorf("component requirements validation failed: %w", err)
	}

	// Validate dependencies
	if err := cr.validateComponentDependencies(component, config); err != nil {
		return fmt.Errorf("dependency validation failed: %w", err)
	}

	return nil
}

// validateComponentRequirements validates component requirements
func (cr *ComponentRegistry) validateComponentRequirements(component *Component, config map[string]interface{}) error {
	// Validate version constraints
	if version, exists := config["version"].(string); exists {
		if !cr.versionManager.IsVersionCompatible(component.ID, version) {
			return fmt.Errorf("version %s is not compatible with component %s", version, component.ID)
		}
	}

	// Validate resource requirements
	if resources, exists := config["resources"].(map[string]interface{}); exists {
		if err := cr.validateResourceRequirements(component.Requirements.Resources, resources); err != nil {
			return fmt.Errorf("resource requirements validation failed: %w", err)
		}
	}

	return nil
}

// validateComponentDependencies validates component dependencies
func (cr *ComponentRegistry) validateComponentDependencies(component *Component, config map[string]interface{}) error {
	// This would validate that all dependencies are met
	// For now, just check if dependencies exist
	for _, depID := range component.Dependencies {
		if _, err := cr.GetComponent(depID); err != nil {
			return fmt.Errorf("dependency %s not found", depID)
		}
	}

	return nil
}

// validateResourceRequirements validates resource requirements
func (cr *ComponentRegistry) validateResourceRequirements(required ResourceRequirements, provided map[string]interface{}) error {
	// This would validate that provided resources meet requirements
	// For now, just check if required fields are present
	if required.CPU != "" {
		if _, exists := provided["cpu"]; !exists {
			return fmt.Errorf("CPU resource requirement not specified")
		}
	}

	if required.Memory != "" {
		if _, exists := provided["memory"]; !exists {
			return fmt.Errorf("Memory resource requirement not specified")
		}
	}

	return nil
}

// IsVersionCompatible checks if a version is compatible with a component
func (vm *VersionManager) IsVersionCompatible(componentID, version string) bool {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	// Simplified version compatibility check
	// In a real implementation, this would use proper semantic versioning
	constraints, exists := vm.versionConstraints[componentID]
	if !exists {
		return true // No constraints means any version is compatible
	}

	for _, constraint := range constraints {
		if !vm.checkVersionConstraint(version, constraint) {
			return false
		}
	}

	return true
}

// checkVersionConstraint checks if a version satisfies a constraint
func (vm *VersionManager) checkVersionConstraint(version string, constraint VersionConstraint) bool {
	// Simplified constraint checking
	// In a real implementation, this would use proper semantic versioning
	switch constraint.Operator {
	case ">=":
		return version >= constraint.Version
	case "<=":
		return version <= constraint.Version
	case "=":
		return version == constraint.Version
	case "!=":
		return version != constraint.Version
	default:
		return true
	}
}