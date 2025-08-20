package registry

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v5"
	"gopkg.in/yaml.v3"
)

// SchemaRegistry manages JSON schemas for validation
type SchemaRegistry struct {
	schemas    map[string]*jsonschema.Schema
	compiler   *jsonschema.Compiler
	schemaDir  string
	mu         sync.RWMutex
}

// SchemaInfo contains information about a schema
type SchemaInfo struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	FilePath    string `json:"file_path"`
}

// NewSchemaRegistry creates a new schema registry
func NewSchemaRegistry() (*SchemaRegistry, error) {
	compiler := jsonschema.NewCompiler()
	
	// Configure compiler settings
	compiler.Draft = jsonschema.Draft2020
	compiler.ExtractAnnotations = true
	compiler.LoadURL = func(url string) (io.ReadCloser, error) {
		// Custom URL loader for loading schemas from local files
		return loadSchemaFromURL(url)
	}

	// Determine schema directory
	schemaDir := os.Getenv("HOSS_SCHEMA_DIR")
	if schemaDir == "" {
		// Default to embedded schemas or local directory
		schemaDir = filepath.Join("pkg", "validation", "schemas")
	}

	registry := &SchemaRegistry{
		schemas:   make(map[string]*jsonschema.Schema),
		compiler:  compiler,
		schemaDir: schemaDir,
	}

	// Load default schemas
	if err := registry.loadDefaultSchemas(); err != nil {
		return nil, fmt.Errorf("failed to load default schemas: %w", err)
	}

	return registry, nil
}

// LoadSchema loads a schema from file
func (sr *SchemaRegistry) LoadSchema(schemaID, filePath string) error {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read schema file %s: %w", filePath, err)
	}

	// Parse the schema
	var schemaData interface{}
	if err := yaml.Unmarshal(data, &schemaData); err != nil {
		return fmt.Errorf("failed to parse schema file %s: %w", filePath, err)
	}

	// Compile the schema
	schema, err := sr.compiler.Compile(schemaID)
	if err != nil {
		// If compilation fails, add the schema to the compiler first
		schemaReader := strings.NewReader(string(data))
		if err := sr.compiler.AddResource(schemaID, schemaReader); err != nil {
			return fmt.Errorf("failed to add schema resource %s: %w", schemaID, err)
		}
		
		schema, err = sr.compiler.Compile(schemaID)
		if err != nil {
			return fmt.Errorf("failed to compile schema %s: %w", schemaID, err)
		}
	}

	sr.schemas[schemaID] = schema
	return nil
}

// GetSchema retrieves a schema by ID
func (sr *SchemaRegistry) GetSchema(schemaID string) (*jsonschema.Schema, error) {
	sr.mu.RLock()
	schema, exists := sr.schemas[schemaID]
	sr.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("schema %s not found", schemaID)
	}

	return schema, nil
}

// ValidateDocument validates a document against a schema
func (sr *SchemaRegistry) ValidateDocument(schemaID string, document interface{}) error {
	schema, err := sr.GetSchema(schemaID)
	if err != nil {
		return fmt.Errorf("failed to get schema %s: %w", schemaID, err)
	}

	return schema.Validate(document)
}

// ListSchemas returns a list of all registered schemas
func (sr *SchemaRegistry) ListSchemas() []SchemaInfo {
	sr.mu.RLock()
	defer sr.mu.RUnlock()

	infos := make([]SchemaInfo, 0, len(sr.schemas))
	for id, schema := range sr.schemas {
		info := SchemaInfo{
			ID:   id,
			Type: getSchemaType(schema),
		}
		
		// Extract additional metadata if available
		if schema.Location != "" {
			info.FilePath = schema.Location
		}
		
		infos = append(infos, info)
	}

	return infos
}

// ReloadSchemas reloads all schemas from disk
func (sr *SchemaRegistry) ReloadSchemas() error {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	// Clear existing schemas
	sr.schemas = make(map[string]*jsonschema.Schema)
	sr.compiler = jsonschema.NewCompiler()

	// Reload default schemas
	return sr.loadDefaultSchemas()
}

// loadDefaultSchemas loads the default HOSS schemas
func (sr *SchemaRegistry) loadDefaultSchemas() error {
	// Define default schemas
	defaultSchemas := map[string]string{
		"https://hoss.hedgehog.com/schemas/v1beta1/hoss-configuration.json":     "hoss-configuration.json",
		"https://hoss.hedgehog.com/schemas/v1beta1/hoss-control-node.json":     "hoss-control-node.json",
		"https://hoss.hedgehog.com/schemas/v1beta1/hoss-enterprise-config.json": "hoss-enterprise-config.json",
		"https://hoss.hedgehog.com/schemas/v1beta1/hemc-component.json":        "hemc-component.json",
		"https://hoss.hedgehog.com/schemas/v1beta1/hoss-build-config.json":     "hoss-build-config.json",
	}

	// Load each schema
	for schemaID, filename := range defaultSchemas {
		schemaPath := filepath.Join(sr.schemaDir, filename)
		
		// Check if schema file exists
		if _, err := os.Stat(schemaPath); os.IsNotExist(err) {
			// Create default schema if it doesn't exist
			if err := sr.createDefaultSchema(schemaID, schemaPath); err != nil {
				return fmt.Errorf("failed to create default schema %s: %w", schemaID, err)
			}
		}

		// Load the schema
		if err := sr.LoadSchema(schemaID, schemaPath); err != nil {
			return fmt.Errorf("failed to load schema %s: %w", schemaID, err)
		}
	}

	return nil
}

// createDefaultSchema creates a default schema file
func (sr *SchemaRegistry) createDefaultSchema(schemaID, filePath string) error {
	// Ensure directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create schema directory: %w", err)
	}

	// Generate default schema based on ID
	schema := sr.generateDefaultSchema(schemaID)

	// Write schema to file
	data, err := yaml.Marshal(schema)
	if err != nil {
		return fmt.Errorf("failed to marshal schema: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write schema file: %w", err)
	}

	return nil
}

// generateDefaultSchema generates a default schema based on the schema ID
func (sr *SchemaRegistry) generateDefaultSchema(schemaID string) map[string]interface{} {
	baseSchema := map[string]interface{}{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"$id":     schemaID,
		"type":    "object",
		"properties": map[string]interface{}{
			"apiVersion": map[string]interface{}{
				"type":    "string",
				"pattern": "^hoss\\.hedgehog\\.com/v1beta1$",
			},
			"kind": map[string]interface{}{
				"type": "string",
			},
			"metadata": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type": "string",
					},
					"namespace": map[string]interface{}{
						"type": "string",
					},
				},
				"required": []string{"name", "namespace"},
			},
		},
		"required": []string{"apiVersion", "kind", "metadata"},
	}

	// Customize schema based on ID
	if strings.Contains(schemaID, "hoss-configuration") {
		baseSchema["properties"].(map[string]interface{})["kind"].(map[string]interface{})["enum"] = []string{"HOSSConfiguration"}
		baseSchema["properties"].(map[string]interface{})["spec"] = map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"mode": map[string]interface{}{
					"type": "string",
					"enum": []string{"enterprise", "minimal", "development"},
				},
				"version": map[string]interface{}{
					"type": "string",
				},
				"components": map[string]interface{}{
					"type": "object",
					"additionalProperties": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"enabled": map[string]interface{}{
								"type": "boolean",
							},
							"version": map[string]interface{}{
								"type": "string",
							},
						},
						"required": []string{"enabled"},
					},
				},
			},
			"required": []string{"mode", "version"},
		}
	} else if strings.Contains(schemaID, "hoss-control-node") {
		baseSchema["properties"].(map[string]interface{})["kind"].(map[string]interface{})["enum"] = []string{"HOSSControlNode"}
		baseSchema["properties"].(map[string]interface{})["spec"] = map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"bootstrap": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"disk": map[string]interface{}{
							"type": "string",
						},
						"hostname": map[string]interface{}{
							"type": "string",
						},
					},
					"required": []string{"disk"},
				},
				"networking": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"management": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"interface": map[string]interface{}{
									"type": "string",
								},
								"ip": map[string]interface{}{
									"type": "string",
									"format": "ipv4",
								},
							},
							"required": []string{"interface"},
						},
					},
					"required": []string{"management"},
				},
			},
			"required": []string{"bootstrap", "networking"},
		}
	} else if strings.Contains(schemaID, "hoss-enterprise-config") {
		baseSchema["properties"].(map[string]interface{})["kind"].(map[string]interface{})["enum"] = []string{"HOSSEnterpriseConfig"}
		baseSchema["properties"].(map[string]interface{})["spec"] = map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"authentication": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"provider": map[string]interface{}{
							"type": "string",
							"enum": []string{"ldap", "saml", "oidc"},
						},
					},
				},
				"security": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"secureBoot": map[string]interface{}{
							"type": "boolean",
						},
						"tpmRequired": map[string]interface{}{
							"type": "boolean",
						},
					},
				},
			},
		}
	}

	return baseSchema
}

// loadSchemaFromURL loads a schema from a URL (custom loader)
func loadSchemaFromURL(url string) (io.ReadCloser, error) {
	// For now, just return an error - this would be implemented for remote schema loading
	return nil, fmt.Errorf("remote schema loading not implemented for URL: %s", url)
}

// getSchemaType extracts the type from a schema
func getSchemaType(schema *jsonschema.Schema) string {
	// This is a simplified implementation
	// In a real implementation, you'd extract the type from the schema
	return "object"
}

// ValidateWithCustomErrors validates a document and returns custom error messages
func (sr *SchemaRegistry) ValidateWithCustomErrors(ctx context.Context, schemaID string, document interface{}) []ValidationError {
	schema, err := sr.GetSchema(schemaID)
	if err != nil {
		return []ValidationError{{
			Type:    "schema_not_found",
			Message: fmt.Sprintf("Schema %s not found", schemaID),
			Path:    "",
		}}
	}

	err = schema.Validate(document)
	if err == nil {
		return []ValidationError{}
	}

	// Convert JSON schema errors to custom validation errors
	var errors []ValidationError
	
	if validationErr, ok := err.(*jsonschema.ValidationError); ok {
		errors = append(errors, sr.convertJSONSchemaError(validationErr)...)
	} else {
		errors = append(errors, ValidationError{
			Type:    "validation_error",
			Message: err.Error(),
			Path:    "",
		})
	}

	return errors
}

// ValidationError represents a validation error from schema validation
type ValidationError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Path    string `json:"path"`
}

// convertJSONSchemaError converts a JSON schema error to custom validation errors
func (sr *SchemaRegistry) convertJSONSchemaError(err *jsonschema.ValidationError) []ValidationError {
	var errors []ValidationError

	// Convert the main error
	errors = append(errors, ValidationError{
		Type:    "schema_validation",
		Message: err.Message,
		Path:    err.InstanceLocation,
	})

	// Convert any nested errors
	for _, cause := range err.Causes {
		errors = append(errors, sr.convertJSONSchemaError(cause)...)
	}

	return errors
}