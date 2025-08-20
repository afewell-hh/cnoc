package services

import (
	"context"
	"fmt"
	"time"

	"github.com/hedgehog/cnoc/internal/api/rest/dto"
	"github.com/hedgehog/cnoc/internal/application/commands"
	"github.com/hedgehog/cnoc/internal/application/queries"
)

// SimpleConfigurationApplicationServiceBridge implements the SimpleConfigurationApplicationService interface
// by delegating to the comprehensive ConfigurationApplicationService and transforming DTOs
// This follows the Bridge pattern to maintain backward compatibility with existing web handlers
type SimpleConfigurationApplicationServiceBridge struct {
	comprehensiveService *ConfigurationApplicationService
	dtoMapper           dto.ConfigurationDTOMapper
}

// NewSimpleConfigurationApplicationServiceBridge creates a new bridge service
func NewSimpleConfigurationApplicationServiceBridge(
	comprehensiveService *ConfigurationApplicationService,
	dtoMapper dto.ConfigurationDTOMapper,
) SimpleConfigurationApplicationService {
	return &SimpleConfigurationApplicationServiceBridge{
		comprehensiveService: comprehensiveService,
		dtoMapper:           dtoMapper,
	}
}

// CreateConfiguration creates a new configuration with validation
func (s *SimpleConfigurationApplicationServiceBridge) CreateConfiguration(
	ctx context.Context,
	request dto.CreateConfigurationRequestDTO,
) (*dto.ConfigurationDTO, error) {
	startTime := time.Now()
	
	// Generate workflow ID and request ID for tracing
	workflowID := fmt.Sprintf("create-config-%d", time.Now().UnixNano())
	requestID := fmt.Sprintf("req-%d", time.Now().UnixNano())
	
	// Transform DTO to comprehensive service request
	workflowRequest := CreateConfigurationWorkflowRequest{
		WorkflowID:        workflowID,
		UserID:           extractUserIDFromContext(ctx),
		RequestID:        requestID,
		Source:           "web-api",
		ConfigurationData: s.transformCreateDTOToCommand(request, requestID),
		TemplateName:     "", // Not supported in simple interface
		AutoDeploy:       false, // Default to false for safety
		EnforceCompliance: request.EnterpriseConfig != nil,
		Metadata: map[string]interface{}{
			"created_via": "simple_api",
			"api_version": "v1",
		},
	}
	
	// Execute workflow through comprehensive service
	workflowResult, err := s.comprehensiveService.CreateConfigurationWorkflow(ctx, workflowRequest)
	if err != nil {
		return nil, fmt.Errorf("configuration creation workflow failed: %w", err)
	}
	
	// Check workflow success
	if !workflowResult.Success {
		var errorMsg string
		if workflowResult.Error != nil {
			errorMsg = workflowResult.Error.Message
		} else {
			errorMsg = "workflow completed with errors"
		}
		return nil, fmt.Errorf("configuration creation failed: %s", errorMsg)
	}
	
	// Retrieve the created configuration to return as DTO
	getRequest := GetConfigurationRequest{
		ConfigurationID:  extractConfigurationIDFromWorkflowResult(workflowResult),
		UserID:          extractUserIDFromContext(ctx),
		RequestID:       requestID + "-get",
		Source:          "web-api",
		ProjectionLevel: queries.ProjectionLevelStandard,
		IncludeComponents: true,
		IncludeEvents:    false,
		IncludeMetrics:   false,
		CacheStrategy:   queries.CacheStrategyStandard,
	}
	
	detailResult, err := s.comprehensiveService.GetConfigurationWithRelatedData(ctx, getRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve created configuration: %w", err)
	}
	
	if !detailResult.Success || detailResult.Configuration == nil {
		return nil, fmt.Errorf("created configuration not found")
	}
	
	// Transform back to DTO
	configDTO := s.transformReadModelToDTO(detailResult.Configuration)
	
	// Ensure performance requirement (<100ms)
	if time.Since(startTime) > 100*time.Millisecond {
		// Log performance warning but don't fail
		fmt.Printf("WARNING: CreateConfiguration took %v, exceeding 100ms target\n", time.Since(startTime))
	}
	
	return configDTO, nil
}

// GetConfiguration retrieves a configuration by ID
func (s *SimpleConfigurationApplicationServiceBridge) GetConfiguration(
	ctx context.Context,
	id string,
) (*dto.ConfigurationDTO, error) {
	startTime := time.Now()
	
	// Create get request for comprehensive service
	requestID := fmt.Sprintf("get-req-%d", time.Now().UnixNano())
	getRequest := GetConfigurationRequest{
		ConfigurationID:   id,
		UserID:           extractUserIDFromContext(ctx),
		RequestID:        requestID,
		Source:           "web-api",
		ProjectionLevel:  queries.ProjectionLevelComplete,
		IncludeComponents: true,
		IncludeEvents:    false,
		IncludeMetrics:   false,
		CacheStrategy:   queries.CacheStrategyStandard,
	}
	
	// Execute through comprehensive service
	detailResult, err := s.comprehensiveService.GetConfigurationWithRelatedData(ctx, getRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve configuration: %w", err)
	}
	
	if !detailResult.Success {
		if detailResult.Error != nil {
			return nil, fmt.Errorf("configuration retrieval failed: %s", detailResult.Error.Message)
		}
		return nil, fmt.Errorf("configuration retrieval failed")
	}
	
	if detailResult.Configuration == nil {
		return nil, fmt.Errorf("configuration not found")
	}
	
	// Transform to DTO
	configDTO := s.transformReadModelToDTO(detailResult.Configuration)
	
	// Ensure performance requirement (<50ms)
	if time.Since(startTime) > 50*time.Millisecond {
		fmt.Printf("WARNING: GetConfiguration took %v, exceeding 50ms target\n", time.Since(startTime))
	}
	
	return configDTO, nil
}

// ListConfigurations retrieves configurations with pagination
func (s *SimpleConfigurationApplicationServiceBridge) ListConfigurations(
	ctx context.Context,
	page, pageSize int,
) (*dto.ConfigurationListDTO, error) {
	startTime := time.Now()
	
	// Create list request for comprehensive service
	requestID := fmt.Sprintf("list-req-%d", time.Now().UnixNano())
	listRequest := ListConfigurationsRequest{
		UserID:    extractUserIDFromContext(ctx),
		RequestID: requestID,
		Source:    "web-api",
		Filter:    queries.ConfigurationFilter{}, // Empty filter for simple interface
		Pagination: queries.PaginationOptions{
			Offset: (page - 1) * pageSize,
			Limit:  pageSize,
		},
		Sorting: queries.SortingOptions{
			SortBy: []queries.SortField{{
				Field:     "created_at",
				Direction: queries.SortOrderDesc,
			}},
			SortOrder: queries.SortOrderDesc,
		},
		ProjectionLevel: queries.ProjectionLevelStandard,
		CacheStrategy:  queries.CacheStrategyStandard,
	}
	
	// Execute through comprehensive service
	listResult, err := s.comprehensiveService.ListConfigurationsWithFiltering(ctx, listRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to list configurations: %w", err)
	}
	
	if !listResult.Success {
		if listResult.Error != nil {
			return nil, fmt.Errorf("configuration listing failed: %s", listResult.Error.Message)
		}
		return nil, fmt.Errorf("configuration listing failed")
	}
	
	// Transform to simple DTO list
	configDTOs := make([]dto.ConfigurationSummaryDTO, len(listResult.Configurations))
	for i, configItem := range listResult.Configurations {
		configDTOs[i] = s.transformListItemToSummaryDTO(configItem)
	}
	
	listDTO := &dto.ConfigurationListDTO{
		Items:      configDTOs,
		TotalCount: listResult.Pagination.TotalCount,
		Page:       page,
		PageSize:   pageSize,
		HasMore:    (int64(page * pageSize)) < listResult.Pagination.TotalCount,
		Links:      dto.ListLinksDTO{}, // Would be populated with proper HATEOAS links
	}
	
	// Ensure performance requirement (<100ms)
	if time.Since(startTime) > 100*time.Millisecond {
		fmt.Printf("WARNING: ListConfigurations took %v, exceeding 100ms target\n", time.Since(startTime))
	}
	
	return listDTO, nil
}

// UpdateConfiguration updates an existing configuration
func (s *SimpleConfigurationApplicationServiceBridge) UpdateConfiguration(
	ctx context.Context,
	id string,
	request dto.UpdateConfigurationRequestDTO,
) (*dto.ConfigurationDTO, error) {
	startTime := time.Now()
	
	// Generate workflow ID and request ID
	workflowID := fmt.Sprintf("update-config-%d", time.Now().UnixNano())
	requestID := fmt.Sprintf("update-req-%d", time.Now().UnixNano())
	
	// Transform DTO to comprehensive service request
	workflowRequest := UpdateConfigurationWorkflowRequest{
		WorkflowID:         workflowID,
		UserID:            extractUserIDFromContext(ctx),
		RequestID:         requestID,
		Source:            "web-api",
		ConfigurationData: s.transformUpdateDTOToCommand(id, request, requestID),
		CreateBackup:      true, // Always create backup for safety
		AutoDeploy:        false, // Default to false for safety
		DeploymentStrategy: "rolling",
		Metadata: map[string]interface{}{
			"updated_via": "simple_api",
			"api_version": "v1",
		},
	}
	
	// Execute workflow through comprehensive service
	workflowResult, err := s.comprehensiveService.UpdateConfigurationWorkflow(ctx, workflowRequest)
	if err != nil {
		return nil, fmt.Errorf("configuration update workflow failed: %w", err)
	}
	
	// Check workflow success
	if !workflowResult.Success {
		var errorMsg string
		if workflowResult.Error != nil {
			errorMsg = workflowResult.Error.Message
		} else {
			errorMsg = "workflow completed with errors"
		}
		return nil, fmt.Errorf("configuration update failed: %s", errorMsg)
	}
	
	// Retrieve the updated configuration
	getRequest := GetConfigurationRequest{
		ConfigurationID:   id,
		UserID:           extractUserIDFromContext(ctx),
		RequestID:        requestID + "-get",
		Source:           "web-api",
		ProjectionLevel:  queries.ProjectionLevelMinimal,
		IncludeComponents: true,
		CacheStrategy:   queries.CacheStrategyNone, // Force fresh read after update
	}
	
	detailResult, err := s.comprehensiveService.GetConfigurationWithRelatedData(ctx, getRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve updated configuration: %w", err)
	}
	
	if !detailResult.Success || detailResult.Configuration == nil {
		return nil, fmt.Errorf("updated configuration not found")
	}
	
	// Transform back to DTO
	configDTO := s.transformReadModelToDTO(detailResult.Configuration)
	
	// Ensure performance requirement (<100ms)
	if time.Since(startTime) > 100*time.Millisecond {
		fmt.Printf("WARNING: UpdateConfiguration took %v, exceeding 100ms target\n", time.Since(startTime))
	}
	
	return configDTO, nil
}

// DeleteConfiguration removes a configuration
func (s *SimpleConfigurationApplicationServiceBridge) DeleteConfiguration(
	ctx context.Context,
	id string,
) error {
	// Note: The comprehensive service doesn't have a simple delete method
	// In a real implementation, this would delegate to a delete workflow
	// For now, we'll implement a simplified approach
	
	// TODO: Implement delete workflow in comprehensive service
	// This is a placeholder that would delegate to:
	// s.comprehensiveService.DeleteConfigurationWorkflow(ctx, deleteRequest)
	
	return fmt.Errorf("delete configuration not yet implemented in comprehensive service")
}

// ValidateConfiguration performs comprehensive validation
func (s *SimpleConfigurationApplicationServiceBridge) ValidateConfiguration(
	ctx context.Context,
	id string,
) (*dto.ValidationResultDTO, error) {
	startTime := time.Now()
	
	// Create validation request for comprehensive service
	requestID := fmt.Sprintf("validate-req-%d", time.Now().UnixNano())
	validateRequest := ValidateConfigurationWorkflowRequest{
		ConfigurationID:   id,
		UserID:           extractUserIDFromContext(ctx),
		RequestID:        requestID,
		Source:           "web-api",
		Framework:        "cnoc-standard",
		ValidationLevel:  "comprehensive",
		ComponentChecks:  true,
		DependencyChecks: true,
		PolicyChecks:     true,
		SecurityChecks:   true,
		EnforceCompliance: true,
	}
	
	// Execute validation through comprehensive service
	validationResult, err := s.comprehensiveService.ValidateConfigurationWorkflow(ctx, validateRequest)
	if err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}
	
	// Transform to simple validation DTO
	validationDTO := &dto.ValidationResultDTO{
		Valid:           validationResult.Success,
		ConfigurationID: id,
		Errors:          make([]dto.ValidationErrorDTO, len(validationResult.Errors)),
		Warnings:        make([]dto.ValidationWarningDTO, len(validationResult.Warnings)),
		ValidatedAt:     validationResult.ExecutedAt,
	}
	
	// Transform errors
	for i, err := range validationResult.Errors {
		validationDTO.Errors[i] = dto.ValidationErrorDTO{
			Field:   err.Field,
			Message: err.Message,
			Code:    err.Code,
		}
	}
	
	// Transform warnings
	for i, warning := range validationResult.Warnings {
		validationDTO.Warnings[i] = dto.ValidationWarningDTO{
			Field:   warning.Field,
			Message: warning.Message,
			Code:    warning.Code,
		}
	}
	
	// Ensure performance requirement (<50ms)
	if time.Since(startTime) > 50*time.Millisecond {
		fmt.Printf("WARNING: ValidateConfiguration took %v, exceeding 50ms target\n", time.Since(startTime))
	}
	
	return validationDTO, nil
}

// Helper methods for DTO transformation

func (s *SimpleConfigurationApplicationServiceBridge) transformCreateDTOToCommand(
	dto dto.CreateConfigurationRequestDTO,
	requestID string,
) commands.CreateConfigurationCommand {
	return commands.CreateConfigurationCommand{
		Name:        dto.Name,
		Description: dto.Description,
		Mode:        dto.Mode,
		Version:     dto.Version,
		Labels:      dto.Labels,
		Annotations: dto.Annotations,
		// Components and EnterpriseConfig would be transformed here
		// CommandContext functionality moved to handler layer
	}
}

func (s *SimpleConfigurationApplicationServiceBridge) transformUpdateDTOToCommand(
	id string,
	dto dto.UpdateConfigurationRequestDTO,
	requestID string,
) commands.UpdateConfigurationCommand {
	return commands.UpdateConfigurationCommand{
		ID: id,
		// Transform update fields from DTO
		// CommandContext functionality moved to handler layer
	}
}

func (s *SimpleConfigurationApplicationServiceBridge) transformReadModelToDTO(
	readModel interface{}, // queryHandlers.ConfigurationReadModel in real implementation
) *dto.ConfigurationDTO {
	// Placeholder transformation - would use the DTO mapper in real implementation
	return &dto.ConfigurationDTO{
		ID:          "temp-id", // Would extract from readModel
		Name:        "temp-name",
		Description: "Configuration from comprehensive service",
		Mode:        "production",
		Version:     "1.0.0",
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Links:       dto.ConfigurationLinksDTO{},
	}
}

func (s *SimpleConfigurationApplicationServiceBridge) transformListItemToSummaryDTO(
	listItem interface{}, // queryHandlers.ConfigurationListItem in real implementation
) dto.ConfigurationSummaryDTO {
	// Placeholder transformation
	return dto.ConfigurationSummaryDTO{
		ID:             "temp-id",
		Name:           "temp-name",
		Mode:           "production",
		Version:        "1.0.0",
		Status:         "active",
		ComponentCount: 1,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		Links:          dto.ConfigurationLinksDTO{},
	}
}

// Helper functions

func extractUserIDFromContext(ctx context.Context) string {
	// In a real implementation, this would extract user ID from context
	// For now, return a default value
	return "system-user"
}

func extractConfigurationIDFromWorkflowResult(result *ConfigurationWorkflowResult) string {
	// In a real implementation, this would extract the configuration ID from workflow result
	// For now, return a placeholder
	return fmt.Sprintf("config-%d", time.Now().UnixNano())
}