package services

import (
	"context"
	"fmt"
	"time"

	"github.com/hedgehog/cnoc/internal/domain"
)

// crdApplicationServiceImpl implements CRDApplicationService interface
type crdApplicationServiceImpl struct {
	crdRepo       CRDRepository
	k8sService    KubernetesService
	fabricRepo    FabricRepository
}

// NewCRDApplicationService creates a new CRD application service
func NewCRDApplicationService(
	crdRepo CRDRepository,
	k8sService KubernetesService,
	fabricRepo FabricRepository,
) CRDApplicationService {
	return &crdApplicationServiceImpl{
		crdRepo:    crdRepo,
		k8sService: k8sService,
		fabricRepo: fabricRepo,
	}
}

// CreateCRD creates a new CRD in the cluster
func (s *crdApplicationServiceImpl) CreateCRD(ctx context.Context, command CRDCreateCommand) (*CRDCreateResult, error) {
	// Validate command
	if command.Name == "" || command.Namespace == "" || command.Kind == "" {
		return &CRDCreateResult{
			Success: false,
			Errors: []CRDOperationError{
				{
					Code:        "INVALID_COMMAND",
					Message:     "Name, namespace, and kind are required",
					Severity:    "critical",
					Recoverable: true,
				},
			},
			RequestID: command.RequestID,
		}, nil
	}

	// Convert string metadata to interface{} map
	metadata := make(map[string]interface{})
	for k, v := range command.Metadata {
		metadata[k] = v
	}

	// Create domain CRD entity using proper constructors
	crd, err := domain.NewCRD(command.Name, command.Namespace, command.Kind, command.APIVersion, metadata)
	if err != nil {
		return &CRDCreateResult{
			Success: false,
			Errors: []CRDOperationError{
				{
					Code:        "CRD_CREATION_FAILED",
					Message:     fmt.Sprintf("Failed to create CRD: %v", err),
					Severity:    "critical",
					Recoverable: true,
				},
			},
			RequestID: command.RequestID,
		}, nil
	}

	// Set source metadata using proper methods
	if command.Source != "" {
		crd.SetLabel("source", command.Source)
	}
	if command.UserID != "" {
		crd.SetLabel("created_by", command.UserID)
	}

	// Validate domain entity
	if err := crd.Validate(); err != nil {
		return &CRDCreateResult{
			Success: false,
			Errors: []CRDOperationError{
				{
					Code:        "DOMAIN_VALIDATION_FAILED",
					Message:     fmt.Sprintf("CRD validation failed: %v", err),
					Severity:    "critical",
					Recoverable: true,
				},
			},
			RequestID: command.RequestID,
		}, nil
	}

	var errors []CRDOperationError
	var warnings []CRDOperationWarning

	// Apply to Kubernetes cluster
	manifestBytes, err := s.generateManifest(command)
	if err != nil {
		errors = append(errors, CRDOperationError{
			Code:        "MANIFEST_GENERATION_FAILED",
			Message:     fmt.Sprintf("Failed to generate Kubernetes manifest: %v", err),
			Severity:    "critical",
			Recoverable: true,
		})
	} else {
		if err := s.k8sService.ApplyManifest(ctx, manifestBytes); err != nil {
			errors = append(errors, CRDOperationError{
				Code:        "K8S_APPLY_FAILED",
				Message:     fmt.Sprintf("Failed to apply CRD to Kubernetes: %v", err),
				Severity:    "critical",
				Recoverable: true,
			})
		}
	}

	// Save to repository if no critical errors
	if len(errors) == 0 {
		if err := s.crdRepo.Save(ctx, crd); err != nil {
			warnings = append(warnings, CRDOperationWarning{
				Code:       "REPOSITORY_SAVE_FAILED",
				Message:    fmt.Sprintf("CRD created in Kubernetes but failed to save to repository: %v", err),
				Suggestion: "Manually verify CRD state and retry save operation",
			})
		}
	}

	return &CRDCreateResult{
		Success:     len(errors) == 0,
		CRDID:       fmt.Sprintf("%s/%s", command.Namespace, command.Name),
		Name:        command.Name,
		Namespace:   command.Namespace,
		Kind:        command.Kind,
		Errors:      errors,
		Warnings:    warnings,
		CreatedAt:   time.Now(),
		RequestID:   command.RequestID,
	}, nil
}

// GetCRD retrieves a CRD by name and namespace
func (s *crdApplicationServiceImpl) GetCRD(ctx context.Context, name, namespace string) (*CRDDetailDTO, error) {
	// Retrieve from repository
	crd, err := s.crdRepo.GetByName(ctx, name, namespace)
	if err != nil {
		return nil, fmt.Errorf("failed to get CRD %s/%s: %w", namespace, name, err)
	}

	// Convert to detail DTO
	return &CRDDetailDTO{
		Name:       crd.Name(),
		Namespace:  crd.Namespace(),
		Kind:       crd.Kind(),
		APIVersion: crd.APIVersion(),
		Status:     crd.Status(),
		Manifest:   crd.Manifest(),
		CreatedAt:  crd.CreatedAt(),
		UpdatedAt:  crd.UpdatedAt(),
		Metadata:   make(map[string]string), // TODO: Add metadata accessor
	}, nil
}

// ListCRDs retrieves CRDs with filtering
func (s *crdApplicationServiceImpl) ListCRDs(ctx context.Context, filter CRDFilter) (*CRDListDTO, error) {
	// Retrieve from repository
	crds, totalCount, err := s.crdRepo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list CRDs: %w", err)
	}

	// Convert to DTOs
	items := make([]CRDDetailDTO, len(crds))
	for i, crd := range crds {
		items[i] = CRDDetailDTO{
			Name:       crd.Name(),
			Namespace:  crd.Namespace(),
			Kind:       crd.Kind(),
			APIVersion: crd.APIVersion(),
			Status:     crd.Status(),
			Manifest:   crd.Manifest(),
			CreatedAt:  crd.CreatedAt(),
			UpdatedAt:  crd.UpdatedAt(),
			Metadata:   make(map[string]string), // TODO: Add metadata accessor
		}
	}

	return &CRDListDTO{
		Items:      items,
		TotalCount: totalCount,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		HasMore:    (filter.Page * filter.PageSize) < totalCount,
	}, nil
}

// UpdateCRD updates an existing CRD
func (s *crdApplicationServiceImpl) UpdateCRD(ctx context.Context, command CRDUpdateCommand) (*CRDUpdateResult, error) {
	// Retrieve existing CRD
	crd, err := s.crdRepo.GetByName(ctx, command.Name, command.Namespace)
	if err != nil {
		return &CRDUpdateResult{
			Success: false,
			Errors: []CRDOperationError{
				{
					Code:        "CRD_NOT_FOUND",
					Message:     fmt.Sprintf("CRD %s/%s not found", command.Namespace, command.Name),
					Severity:    "critical",
					Recoverable: false,
				},
			},
			RequestID: command.RequestID,
		}, nil
	}

	// Update CRD properties using domain methods
	if command.Metadata != nil {
		for k, v := range command.Metadata {
			crd.SetLabel(k, v)
		}
	}

	var errors []CRDOperationError
	var warnings []CRDOperationWarning

	// Apply updates to Kubernetes
	manifestBytes, err := s.generateManifestFromCRD(crd, command.Manifest)
	if err != nil {
		errors = append(errors, CRDOperationError{
			Code:        "MANIFEST_GENERATION_FAILED",
			Message:     fmt.Sprintf("Failed to generate updated manifest: %v", err),
			Severity:    "critical",
			Recoverable: true,
		})
	} else {
		if err := s.k8sService.ApplyManifest(ctx, manifestBytes); err != nil {
			errors = append(errors, CRDOperationError{
				Code:        "K8S_UPDATE_FAILED",
				Message:     fmt.Sprintf("Failed to update CRD in Kubernetes: %v", err),
				Severity:    "critical",
				Recoverable: true,
			})
		}
	}

	// Save updated CRD to repository
	if len(errors) == 0 {
		if err := s.crdRepo.Save(ctx, crd); err != nil {
			warnings = append(warnings, CRDOperationWarning{
				Code:       "REPOSITORY_UPDATE_FAILED",
				Message:    fmt.Sprintf("CRD updated in Kubernetes but failed to save to repository: %v", err),
				Suggestion: "Manually verify CRD state and retry save operation",
			})
		}
	}

	return &CRDUpdateResult{
		Success:   len(errors) == 0,
		Name:      command.Name,
		Namespace: command.Namespace,
		Errors:    errors,
		Warnings:  warnings,
		UpdatedAt: time.Now(),
		RequestID: command.RequestID,
	}, nil
}

// DeleteCRD removes a CRD from the cluster
func (s *crdApplicationServiceImpl) DeleteCRD(ctx context.Context, name, namespace string) error {
	// Check if CRD exists
	_, err := s.crdRepo.GetByName(ctx, name, namespace)
	if err != nil {
		return fmt.Errorf("CRD %s/%s not found", namespace, name)
	}

	// Delete from Kubernetes
	if err := s.k8sService.DeleteResource(ctx, "CustomResourceDefinition", name, namespace); err != nil {
		return fmt.Errorf("failed to delete CRD from Kubernetes: %w", err)
	}

	// Delete from repository
	if err := s.crdRepo.Delete(ctx, name, namespace); err != nil {
		// Log warning but don't fail - Kubernetes deletion succeeded
		return fmt.Errorf("CRD deleted from Kubernetes but failed to remove from repository: %w", err)
	}

	return nil
}

// ValidateCRD validates CRD compliance and health
func (s *crdApplicationServiceImpl) ValidateCRD(ctx context.Context, name, namespace string) (*CRDValidationResult, error) {
	// Retrieve CRD
	crd, err := s.crdRepo.GetByName(ctx, name, namespace)
	if err != nil {
		return nil, fmt.Errorf("failed to get CRD %s/%s: %w", namespace, name, err)
	}

	var errors []CRDValidationError
	var warnings []CRDValidationWarning

	// Validate domain rules
	if err := crd.Validate(); err != nil {
		errors = append(errors, CRDValidationError{
			Code:        "DOMAIN_VALIDATION_FAILED",
			Message:     err.Error(),
			Severity:    "critical",
			Recoverable: true,
		})
	}

	// Validate Kubernetes resource exists and is healthy
	if _, err := s.k8sService.GetResource(ctx, crd.Kind(), crd.Name(), crd.Namespace()); err != nil {
		errors = append(errors, CRDValidationError{
			Code:        "K8S_RESOURCE_NOT_FOUND",
			Message:     fmt.Sprintf("CRD not found in Kubernetes cluster: %v", err),
			Severity:    "critical",
			Recoverable: true,
		})
	}

	// Check for potential issues
	if crd.Status() == "" {
		warnings = append(warnings, CRDValidationWarning{
			Code:       "UNKNOWN_STATUS",
			Message:    "CRD status is not set",
			Suggestion: "Verify CRD deployment and set appropriate status",
		})
	}

	return &CRDValidationResult{
		Valid:       len(errors) == 0,
		Name:        name,
		Namespace:   namespace,
		Errors:      errors,
		Warnings:    warnings,
		ValidatedAt: time.Now(),
		RequestID:   fmt.Sprintf("validation-%d", time.Now().Unix()),
	}, nil
}

// Helper methods

func (s *crdApplicationServiceImpl) generateManifest(command CRDCreateCommand) ([]byte, error) {
	// Generate basic Kubernetes manifest from command
	// This is a simplified implementation - in production would use proper YAML generation
	manifest := fmt.Sprintf(`apiVersion: %s
kind: %s
metadata:
  name: %s
  namespace: %s
spec:
  # Generated from CRD command
`, command.APIVersion, command.Kind, command.Name, command.Namespace)
	
	return []byte(manifest), nil
}

func (s *crdApplicationServiceImpl) generateManifestFromCRD(crd *domain.CRD, manifestData map[string]interface{}) ([]byte, error) {
	// Generate Kubernetes manifest from CRD domain entity and update data
	// This is a simplified implementation
	manifest := fmt.Sprintf(`apiVersion: %s
kind: %s
metadata:
  name: %s
  namespace: %s
spec:
  # Updated from CRD entity
`, crd.APIVersion, crd.Kind, crd.Name, crd.Namespace)
	
	return []byte(manifest), nil
}