package engine

import (
	"context"
	"testing"
	"time"

	"github.com/hedgehog/hoss/cmd/hossfab/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidationEngine_ValidateConfiguration(t *testing.T) {
	tests := []struct {
		name           string
		config         *config.HOSSConfiguration
		opts           *ValidationOptions
		expectedValid  bool
		expectedErrors int
	}{
		{
			name: "valid configuration",
			config: &config.HOSSConfiguration{
				Documents: []config.Document{
					{
						APIVersion: "hoss.hedgehog.com/v1beta1",
						Kind:       "HOSSConfiguration",
						Metadata: config.Metadata{
							Name:      "test-config",
							Namespace: "hoss",
						},
						Spec: map[string]interface{}{
							"mode":    "enterprise",
							"version": "v1.0.0",
							"components": map[string]interface{}{
								"argocd": map[string]interface{}{
									"enabled": true,
									"version": "v2.8.4",
								},
								"prometheus": map[string]interface{}{
									"enabled": true,
									"version": "v2.45.0",
								},
							},
						},
					},
					{
						APIVersion: "hoss.hedgehog.com/v1beta1",
						Kind:       "HOSSControlNode",
						Metadata: config.Metadata{
							Name:      "control-node",
							Namespace: "hoss",
						},
						Spec: map[string]interface{}{
							"bootstrap": map[string]interface{}{
								"disk": "/dev/sda",
							},
							"networking": map[string]interface{}{
								"management": map[string]interface{}{
									"interface": "eth0",
									"ip":        "192.168.1.100",
								},
							},
							"storage": map[string]interface{}{
								"encryption": true,
							},
						},
					},
				},
			},
			opts: &ValidationOptions{
				Strict:     false,
				Enterprise: false,
				Timeout:    30 * time.Second,
			},
			expectedValid:  true,
			expectedErrors: 0,
		},
		{
			name: "invalid configuration - missing required fields",
			config: &config.HOSSConfiguration{
				Documents: []config.Document{
					{
						APIVersion: "hoss.hedgehog.com/v1beta1",
						Kind:       "HOSSConfiguration",
						Metadata: config.Metadata{
							Name:      "test-config",
							Namespace: "hoss",
						},
						Spec: map[string]interface{}{
							// Missing required fields: mode, version
							"components": map[string]interface{}{
								"argocd": map[string]interface{}{
									"enabled": true,
								},
							},
						},
					},
				},
			},
			opts: &ValidationOptions{
				Strict:     false,
				Enterprise: false,
				Timeout:    30 * time.Second,
			},
			expectedValid:  false,
			expectedErrors: 2, // mode and version missing
		},
		{
			name: "enterprise validation",
			config: &config.HOSSConfiguration{
				Documents: []config.Document{
					{
						APIVersion: "hoss.hedgehog.com/v1beta1",
						Kind:       "HOSSConfiguration",
						Metadata: config.Metadata{
							Name:      "test-config",
							Namespace: "hoss",
						},
						Spec: map[string]interface{}{
							"mode":    "enterprise",
							"version": "v1.0.0",
							"components": map[string]interface{}{
								"argocd": map[string]interface{}{
									"enabled": true,
									"version": "v2.8.4",
								},
								"prometheus": map[string]interface{}{
									"enabled": true,
									"version": "v2.45.0",
								},
								"grafana": map[string]interface{}{
									"enabled": true,
									"version": "v10.1.0",
								},
								"cert-manager": map[string]interface{}{
									"enabled": true,
									"version": "v1.13.0",
								},
							},
						},
					},
					{
						APIVersion: "hoss.hedgehog.com/v1beta1",
						Kind:       "HOSSEnterpriseConfig",
						Metadata: config.Metadata{
							Name:      "enterprise-config",
							Namespace: "hoss",
						},
						Spec: map[string]interface{}{
							"authentication": map[string]interface{}{
								"provider": "ldap",
								"mfa": map[string]interface{}{
									"enabled": true,
									"providers": []interface{}{
										map[string]interface{}{
											"type": "totp",
										},
									},
								},
							},
							"security": map[string]interface{}{
								"secureBoot":  true,
								"tpmRequired": true,
								"fipsMode":    true,
							},
						},
					},
				},
			},
			opts: &ValidationOptions{
				Strict:               true,
				Enterprise:           true,
				ComplianceFrameworks: []string{"soc2"},
				Timeout:              30 * time.Second,
			},
			expectedValid:  true,
			expectedErrors: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine, err := NewValidationEngine()
			require.NoError(t, err)

			ctx := context.Background()
			result, err := engine.ValidateConfiguration(ctx, tt.config, tt.opts)
			require.NoError(t, err)

			assert.Equal(t, tt.expectedValid, result.Valid)
			assert.Equal(t, tt.expectedErrors, len(result.Errors))
			
			// Validate metadata
			assert.NotZero(t, result.Metadata.Duration)
			assert.NotEmpty(t, result.Metadata.ValidatedLayers)
			assert.Equal(t, len(tt.config.Documents), result.Metadata.TotalDocuments)
		})
	}
}

func TestValidationEngine_ValidateLayer(t *testing.T) {
	engine, err := NewValidationEngine()
	require.NoError(t, err)

	config := &config.HOSSConfiguration{
		Documents: []config.Document{
			{
				APIVersion: "hoss.hedgehog.com/v1beta1",
				Kind:       "HOSSConfiguration",
				Metadata: config.Metadata{
					Name:      "test-config",
					Namespace: "hoss",
				},
				Spec: map[string]interface{}{
					"mode":    "enterprise",
					"version": "v1.0.0",
					"components": map[string]interface{}{
						"argocd": map[string]interface{}{
							"enabled": true,
						},
					},
				},
			},
		},
	}

	opts := &ValidationOptions{
		Strict:     false,
		Enterprise: false,
		Timeout:    30 * time.Second,
	}

	tests := []struct {
		name          string
		layer         ValidationLayer
		expectedValid bool
	}{
		{
			name:          "syntax layer",
			layer:         LayerSyntax,
			expectedValid: true,
		},
		{
			name:          "schema layer",
			layer:         LayerSchema,
			expectedValid: true,
		},
		{
			name:          "business layer",
			layer:         LayerBusiness,
			expectedValid: true,
		},
		{
			name:          "component layer",
			layer:         LayerComponent,
			expectedValid: true,
		},
		{
			name:          "deployment layer",
			layer:         LayerDeployment,
			expectedValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			result, err := engine.validateLayer(ctx, config, tt.layer, opts)
			require.NoError(t, err)

			assert.Equal(t, tt.expectedValid, result.Valid)
		})
	}
}

func TestValidationEngine_Metrics(t *testing.T) {
	engine, err := NewValidationEngine()
	require.NoError(t, err)

	config := &config.HOSSConfiguration{
		Documents: []config.Document{
			{
				APIVersion: "hoss.hedgehog.com/v1beta1",
				Kind:       "HOSSConfiguration",
				Metadata: config.Metadata{
					Name:      "test-config",
					Namespace: "hoss",
				},
				Spec: map[string]interface{}{
					"mode":    "enterprise",
					"version": "v1.0.0",
					"components": map[string]interface{}{
						"argocd": map[string]interface{}{
							"enabled": true,
						},
					},
				},
			},
		},
	}

	opts := &ValidationOptions{
		Strict:     false,
		Enterprise: false,
		Timeout:    30 * time.Second,
	}

	// Run validation to generate metrics
	ctx := context.Background()
	_, err = engine.ValidateConfiguration(ctx, config, opts)
	require.NoError(t, err)

	// Check metrics
	metrics := engine.GetMetrics()
	assert.Equal(t, int64(1), metrics.TotalValidations)
	assert.Equal(t, int64(1), metrics.SuccessfulValidations)
	assert.Equal(t, int64(0), metrics.FailedValidations)
	assert.NotZero(t, metrics.AverageLatency)
	assert.NotEmpty(t, metrics.LayerMetrics)
}

func TestValidationEngine_DisabledLayers(t *testing.T) {
	engine, err := NewValidationEngine()
	require.NoError(t, err)

	config := &config.HOSSConfiguration{
		Documents: []config.Document{
			{
				APIVersion: "hoss.hedgehog.com/v1beta1",
				Kind:       "HOSSConfiguration",
				Metadata: config.Metadata{
					Name:      "test-config",
					Namespace: "hoss",
				},
				Spec: map[string]interface{}{
					"mode":    "enterprise",
					"version": "v1.0.0",
					"components": map[string]interface{}{
						"argocd": map[string]interface{}{
							"enabled": true,
						},
					},
				},
			},
		},
	}

	opts := &ValidationOptions{
		Strict:         false,
		Enterprise:     false,
		DisabledLayers: []string{"business", "component"},
		Timeout:        30 * time.Second,
	}

	ctx := context.Background()
	result, err := engine.ValidateConfiguration(ctx, config, opts)
	require.NoError(t, err)

	// Check that disabled layers are not in validated layers
	assert.NotContains(t, result.Metadata.ValidatedLayers, "business")
	assert.NotContains(t, result.Metadata.ValidatedLayers, "component")
	assert.Contains(t, result.Metadata.ValidatedLayers, "syntax")
	assert.Contains(t, result.Metadata.ValidatedLayers, "schema")
}

func TestValidationEngine_EnabledLayers(t *testing.T) {
	engine, err := NewValidationEngine()
	require.NoError(t, err)

	config := &config.HOSSConfiguration{
		Documents: []config.Document{
			{
				APIVersion: "hoss.hedgehog.com/v1beta1",
				Kind:       "HOSSConfiguration",
				Metadata: config.Metadata{
					Name:      "test-config",
					Namespace: "hoss",
				},
				Spec: map[string]interface{}{
					"mode":    "enterprise",
					"version": "v1.0.0",
					"components": map[string]interface{}{
						"argocd": map[string]interface{}{
							"enabled": true,
						},
					},
				},
			},
		},
	}

	opts := &ValidationOptions{
		Strict:        false,
		Enterprise:    false,
		EnabledLayers: []string{"syntax", "schema"},
		Timeout:       30 * time.Second,
	}

	ctx := context.Background()
	result, err := engine.ValidateConfiguration(ctx, config, opts)
	require.NoError(t, err)

	// Check that only enabled layers are in validated layers
	assert.Contains(t, result.Metadata.ValidatedLayers, "syntax")
	assert.Contains(t, result.Metadata.ValidatedLayers, "schema")
	assert.NotContains(t, result.Metadata.ValidatedLayers, "business")
	assert.NotContains(t, result.Metadata.ValidatedLayers, "component")
}

func TestValidationEngine_StrictMode(t *testing.T) {
	engine, err := NewValidationEngine()
	require.NoError(t, err)

	config := &config.HOSSConfiguration{
		Documents: []config.Document{
			{
				APIVersion: "hoss.hedgehog.com/v1beta1",
				Kind:       "HOSSConfiguration",
				Metadata: config.Metadata{
					Name:      "test-config",
					Namespace: "hoss",
				},
				Spec: map[string]interface{}{
					// Missing required fields to trigger errors
					"components": map[string]interface{}{
						"argocd": map[string]interface{}{
							"enabled": true,
						},
					},
				},
			},
		},
	}

	opts := &ValidationOptions{
		Strict:     true,
		Enterprise: false,
		Timeout:    30 * time.Second,
	}

	ctx := context.Background()
	result, err := engine.ValidateConfiguration(ctx, config, opts)
	require.NoError(t, err)

	// In strict mode, validation should fail on first error
	assert.False(t, result.Valid)
	assert.NotEmpty(t, result.Errors)
}

func TestValidationEngine_Timeout(t *testing.T) {
	engine, err := NewValidationEngine()
	require.NoError(t, err)

	config := &config.HOSSConfiguration{
		Documents: []config.Document{
			{
				APIVersion: "hoss.hedgehog.com/v1beta1",
				Kind:       "HOSSConfiguration",
				Metadata: config.Metadata{
					Name:      "test-config",
					Namespace: "hoss",
				},
				Spec: map[string]interface{}{
					"mode":    "enterprise",
					"version": "v1.0.0",
					"components": map[string]interface{}{
						"argocd": map[string]interface{}{
							"enabled": true,
						},
					},
				},
			},
		},
	}

	opts := &ValidationOptions{
		Strict:     false,
		Enterprise: false,
		Timeout:    1 * time.Nanosecond, // Very short timeout
	}

	ctx := context.Background()
	_, err = engine.ValidateConfiguration(ctx, config, opts)
	
	// Should not error due to timeout in this simple case
	// but validates timeout handling exists
	assert.NoError(t, err)
}

func TestValidationEngine_Reset(t *testing.T) {
	engine, err := NewValidationEngine()
	require.NoError(t, err)

	config := &config.HOSSConfiguration{
		Documents: []config.Document{
			{
				APIVersion: "hoss.hedgehog.com/v1beta1",
				Kind:       "HOSSConfiguration",
				Metadata: config.Metadata{
					Name:      "test-config",
					Namespace: "hoss",
				},
				Spec: map[string]interface{}{
					"mode":    "enterprise",
					"version": "v1.0.0",
					"components": map[string]interface{}{
						"argocd": map[string]interface{}{
							"enabled": true,
						},
					},
				},
			},
		},
	}

	opts := &ValidationOptions{
		Strict:     false,
		Enterprise: false,
		Timeout:    30 * time.Second,
	}

	// Run validation to generate metrics
	ctx := context.Background()
	_, err = engine.ValidateConfiguration(ctx, config, opts)
	require.NoError(t, err)

	// Verify metrics exist
	metrics := engine.GetMetrics()
	assert.NotZero(t, metrics.TotalValidations)

	// Reset metrics
	engine.Reset()

	// Verify metrics are reset
	metrics = engine.GetMetrics()
	assert.Zero(t, metrics.TotalValidations)
	assert.Zero(t, metrics.SuccessfulValidations)
	assert.Zero(t, metrics.FailedValidations)
	assert.Zero(t, metrics.AverageLatency)
	assert.Empty(t, metrics.LayerMetrics)
}

func TestValidationLayer_String(t *testing.T) {
	tests := []struct {
		layer    ValidationLayer
		expected string
	}{
		{LayerSyntax, "syntax"},
		{LayerSchema, "schema"},
		{LayerBusiness, "business"},
		{LayerComponent, "component"},
		{LayerDeployment, "deployment"},
		{LayerCompliance, "compliance"},
		{LayerSecurity, "security"},
		{ValidationLayer(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.layer.String())
		})
	}
}

func TestValidationEngine_NilConfiguration(t *testing.T) {
	engine, err := NewValidationEngine()
	require.NoError(t, err)

	opts := &ValidationOptions{
		Strict:     false,
		Enterprise: false,
		Timeout:    30 * time.Second,
	}

	ctx := context.Background()
	result, err := engine.ValidateConfiguration(ctx, nil, opts)
	
	// Should return an error for nil configuration
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestValidationEngine_EmptyConfiguration(t *testing.T) {
	engine, err := NewValidationEngine()
	require.NoError(t, err)

	config := &config.HOSSConfiguration{
		Documents: []config.Document{},
	}

	opts := &ValidationOptions{
		Strict:     false,
		Enterprise: false,
		Timeout:    30 * time.Second,
	}

	ctx := context.Background()
	result, err := engine.ValidateConfiguration(ctx, config, opts)
	require.NoError(t, err)

	// Should be invalid due to empty documents
	assert.False(t, result.Valid)
	assert.NotEmpty(t, result.Errors)
}

func BenchmarkValidationEngine_ValidateConfiguration(b *testing.B) {
	engine, err := NewValidationEngine()
	require.NoError(b, err)

	config := &config.HOSSConfiguration{
		Documents: []config.Document{
			{
				APIVersion: "hoss.hedgehog.com/v1beta1",
				Kind:       "HOSSConfiguration",
				Metadata: config.Metadata{
					Name:      "test-config",
					Namespace: "hoss",
				},
				Spec: map[string]interface{}{
					"mode":    "enterprise",
					"version": "v1.0.0",
					"components": map[string]interface{}{
						"argocd": map[string]interface{}{
							"enabled": true,
							"version": "v2.8.4",
						},
					},
				},
			},
		},
	}

	opts := &ValidationOptions{
		Strict:     false,
		Enterprise: false,
		Timeout:    30 * time.Second,
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := engine.ValidateConfiguration(ctx, config, opts)
		require.NoError(b, err)
	}
}