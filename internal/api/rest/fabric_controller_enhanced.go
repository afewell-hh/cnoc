package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	
	"github.com/hedgehog/cnoc/internal/application/services"
	"github.com/hedgehog/cnoc/internal/domain"
	"github.com/hedgehog/cnoc/internal/infrastructure/database"
)

// FabricControllerEnhanced handles HTTP requests for fabric operations with full domain integration
type FabricControllerEnhanced struct {
	fabricService services.FabricApplicationService
	fabricRepo    services.FabricRepository
}

// NewFabricControllerEnhanced creates a new enhanced fabric controller with database integration
func NewFabricControllerEnhanced() (*FabricControllerEnhanced, error) {
	factory, err := database.NewServiceFactory()
	if err != nil {
		return nil, fmt.Errorf("failed to create service factory: %w", err)
	}

	return &FabricControllerEnhanced{
		fabricService: factory.CreateFabricApplicationService(),
		fabricRepo:    factory.CreateFabricRepository(),
	}, nil
}

// CreateFabric handles POST /api/fabrics with full domain validation
func (fc *FabricControllerEnhanced) CreateFabric(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := uuid.New().String()
	ctx := context.Background()
	
	// Parse request body
	var fabricReq CreateFabricRequest
	if err := json.NewDecoder(r.Body).Decode(&fabricReq); err != nil {
		fc.writeErrorResponse(w, requestID, "Invalid JSON payload", http.StatusBadRequest, start)
		return
	}
	
	// Convert request to domain model
	fabric := &domain.Fabric{
		Name:             fabricReq.Name,
		Description:      fabricReq.Description,
		KubernetesServer: fabricReq.KubernetesServer,
		KubernetesToken:  fabricReq.KubernetesToken,
		GitOpsDirectory:  fabricReq.GitOpsDirectory,
		GitOpsBranch:     fabricReq.GitOpsBranch,
		Status:           domain.FabricStatusPlanned,
		ConnectionStatus: domain.ConnectionStatusUnknown,
		SyncStatus:       domain.SyncStatusNeverSynced,
		GitSyncStatus:    domain.GitSyncStatusNeverSynced,
		CreatedBy:        "api-user", // TODO: Get from auth context
		ModifiedBy:       "api-user",
	}

	// Set defaults if not provided
	if fabric.GitOpsBranch == "" {
		fabric.GitOpsBranch = "main"
	}
	if fabric.GitOpsDirectory == "" {
		fabric.GitOpsDirectory = fmt.Sprintf("gitops/%s/", strings.ToLower(fabric.Name))
	}

	// Save to repository (domain validation happens automatically)
	if err := fc.fabricRepo.Save(ctx, fabric); err != nil {
		if strings.Contains(err.Error(), "already exists") {
			fc.writeErrorResponse(w, requestID, "Fabric with this name already exists", http.StatusConflict, start)
		} else if strings.Contains(err.Error(), "validation failed") {
			fc.writeErrorResponse(w, requestID, err.Error(), http.StatusBadRequest, start)
		} else {
			fc.writeErrorResponse(w, requestID, "Failed to create fabric", http.StatusInternalServerError, start)
		}
		return
	}
	
	// Convert domain model back to API response
	fabricResp := fc.convertDomainToAPI(fabric)
	
	response := APIResponse{
		Success:   true,
		Data:      fabricResp,
		Timestamp: time.Now(),
		RequestID: requestID,
		Duration:  time.Since(start).String(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// GetFabric handles GET /api/fabrics/{id}
func (fc *FabricControllerEnhanced) GetFabric(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := uuid.New().String()
	ctx := context.Background()
	
	vars := mux.Vars(r)
	fabricID := vars["id"]
	
	if fabricID == "" {
		fc.writeErrorResponse(w, requestID, "Fabric ID is required", http.StatusBadRequest, start)
		return
	}
	
	// Get fabric from repository
	fabric, err := fc.fabricRepo.GetByID(ctx, fabricID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			fc.writeErrorResponse(w, requestID, "Fabric not found", http.StatusNotFound, start)
		} else {
			fc.writeErrorResponse(w, requestID, "Failed to retrieve fabric", http.StatusInternalServerError, start)
		}
		return
	}
	
	// Convert domain model to API response
	fabricResp := fc.convertDomainToAPI(fabric)
	
	response := APIResponse{
		Success:   true,
		Data:      fabricResp,
		Timestamp: time.Now(),
		RequestID: requestID,
		Duration:  time.Since(start).String(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// ListFabrics handles GET /api/fabrics with pagination
func (fc *FabricControllerEnhanced) ListFabrics(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := uuid.New().String()
	ctx := context.Background()
	
	// Parse pagination parameters
	page := 1
	pageSize := 10
	
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	
	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}
	
	// Get fabrics from repository
	fabrics, totalCount, err := fc.fabricRepo.List(ctx, page, pageSize)
	if err != nil {
		fc.writeErrorResponse(w, requestID, "Failed to list fabrics", http.StatusInternalServerError, start)
		return
	}
	
	// Convert domain models to API response
	var fabricResps []FabricResponse
	for _, fabric := range fabrics {
		fabricResps = append(fabricResps, fc.convertDomainToAPI(fabric))
	}
	
	// Create paginated response
	paginatedResp := PaginatedResponse{
		Items:      fabricResps,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		HasMore:    (page * pageSize) < totalCount,
	}
	
	response := APIResponse{
		Success:   true,
		Data:      paginatedResp,
		Timestamp: time.Now(),
		RequestID: requestID,
		Duration:  time.Since(start).String(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// UpdateFabric handles PUT /api/fabrics/{id}
func (fc *FabricControllerEnhanced) UpdateFabric(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := uuid.New().String()
	ctx := context.Background()
	
	vars := mux.Vars(r)
	fabricID := vars["id"]
	
	if fabricID == "" {
		fc.writeErrorResponse(w, requestID, "Fabric ID is required", http.StatusBadRequest, start)
		return
	}
	
	// Get existing fabric
	existingFabric, err := fc.fabricRepo.GetByID(ctx, fabricID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			fc.writeErrorResponse(w, requestID, "Fabric not found", http.StatusNotFound, start)
		} else {
			fc.writeErrorResponse(w, requestID, "Failed to retrieve fabric", http.StatusInternalServerError, start)
		}
		return
	}
	
	// Parse request body
	var updateReq UpdateFabricRequest
	if err := json.NewDecoder(r.Body).Decode(&updateReq); err != nil {
		fc.writeErrorResponse(w, requestID, "Invalid JSON payload", http.StatusBadRequest, start)
		return
	}
	
	// Update fabric fields (preserve audit fields)
	if updateReq.Name != "" {
		existingFabric.Name = updateReq.Name
	}
	if updateReq.Description != nil {
		existingFabric.Description = *updateReq.Description
	}
	if updateReq.KubernetesServer != "" {
		existingFabric.KubernetesServer = updateReq.KubernetesServer
	}
	if updateReq.GitOpsDirectory != "" {
		existingFabric.GitOpsDirectory = updateReq.GitOpsDirectory
	}
	if updateReq.GitOpsBranch != "" {
		existingFabric.GitOpsBranch = updateReq.GitOpsBranch
	}
	if updateReq.Status != "" {
		switch updateReq.Status {
		case "planned":
			existingFabric.Status = domain.FabricStatusPlanned
		case "active":
			existingFabric.Status = domain.FabricStatusActive
		case "maintenance":
			existingFabric.Status = domain.FabricStatusMaintenance
		case "retired":
			existingFabric.Status = domain.FabricStatusRetired
		}
	}
	
	// Set audit fields
	existingFabric.ModifiedBy = "api-user" // TODO: Get from auth context
	
	// Save updated fabric
	if err := fc.fabricRepo.Save(ctx, existingFabric); err != nil {
		if strings.Contains(err.Error(), "validation failed") {
			fc.writeErrorResponse(w, requestID, err.Error(), http.StatusBadRequest, start)
		} else if strings.Contains(err.Error(), "already exists") {
			fc.writeErrorResponse(w, requestID, "Fabric name already exists", http.StatusConflict, start)
		} else {
			fc.writeErrorResponse(w, requestID, "Failed to update fabric", http.StatusInternalServerError, start)
		}
		return
	}
	
	// Convert domain model to API response
	fabricResp := fc.convertDomainToAPI(existingFabric)
	
	response := APIResponse{
		Success:   true,
		Data:      fabricResp,
		Timestamp: time.Now(),
		RequestID: requestID,
		Duration:  time.Since(start).String(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// DeleteFabric handles DELETE /api/fabrics/{id}
func (fc *FabricControllerEnhanced) DeleteFabric(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := uuid.New().String()
	ctx := context.Background()
	
	vars := mux.Vars(r)
	fabricID := vars["id"]
	
	if fabricID == "" {
		fc.writeErrorResponse(w, requestID, "Fabric ID is required", http.StatusBadRequest, start)
		return
	}
	
	// Delete fabric from repository
	if err := fc.fabricRepo.Delete(ctx, fabricID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			fc.writeErrorResponse(w, requestID, "Fabric not found", http.StatusNotFound, start)
		} else {
			fc.writeErrorResponse(w, requestID, "Failed to delete fabric", http.StatusInternalServerError, start)
		}
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}

// SyncFabric handles POST /api/fabrics/{id}/sync using application service
func (fc *FabricControllerEnhanced) SyncFabric(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := uuid.New().String()
	ctx := context.Background()
	
	vars := mux.Vars(r)
	fabricID := vars["id"]
	
	if fabricID == "" {
		fc.writeErrorResponse(w, requestID, "Fabric ID is required", http.StatusBadRequest, start)
		return
	}
	
	// Parse sync request
	var syncRequest FabricSyncRequest
	if err := json.NewDecoder(r.Body).Decode(&syncRequest); err != nil {
		fc.writeErrorResponse(w, requestID, "Invalid sync request", http.StatusBadRequest, start)
		return
	}
	
	// Create sync command
	syncCommand := services.FabricSyncCommand{
		FabricID:  fabricID,
		ForceSync: syncRequest.Force,
		DryRun:    syncRequest.DryRun,
		RequestID: requestID,
		UserID:    "api-user", // TODO: Get from auth context
	}
	
	// Execute sync using application service
	syncResult, err := fc.fabricService.SynchronizeFabric(ctx, syncCommand)
	if err != nil {
		fc.writeErrorResponse(w, requestID, fmt.Sprintf("Sync failed: %v", err), http.StatusInternalServerError, start)
		return
	}
	
	statusCode := http.StatusAccepted
	if syncRequest.DryRun {
		statusCode = http.StatusOK
	}
	
	response := APIResponse{
		Success:   syncResult.Success,
		Data:      syncResult,
		Timestamp: time.Now(),
		RequestID: requestID,
		Duration:  time.Since(start).String(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// TestFabricConnection handles POST /api/fabrics/{id}/test
func (fc *FabricControllerEnhanced) TestFabricConnection(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := uuid.New().String()
	ctx := context.Background()
	
	vars := mux.Vars(r)
	fabricID := vars["id"]
	
	if fabricID == "" {
		fc.writeErrorResponse(w, requestID, "Fabric ID is required", http.StatusBadRequest, start)
		return
	}
	
	// Parse test request
	var testRequest FabricConnectionTestRequest
	if err := json.NewDecoder(r.Body).Decode(&testRequest); err != nil {
		fc.writeErrorResponse(w, requestID, "Invalid test request", http.StatusBadRequest, start)
		return
	}
	
	// Validate fabric configuration using application service
	validationResult, err := fc.fabricService.ValidateFabricConfiguration(ctx, fabricID)
	if err != nil {
		fc.writeErrorResponse(w, requestID, fmt.Sprintf("Validation failed: %v", err), http.StatusInternalServerError, start)
		return
	}
	
	// Convert validation result to test result format
	testResults := map[string]interface{}{
		"overall_status": "success",
		"fabric_id":      fabricID,
		"validation":     validationResult,
	}
	
	if !validationResult.Valid {
		testResults["overall_status"] = "failed"
		testResults["errors"] = validationResult.Errors
	}
	
	if len(validationResult.Warnings) > 0 {
		testResults["warnings"] = validationResult.Warnings
	}
	
	response := APIResponse{
		Success:   validationResult.Valid,
		Data:      testResults,
		Timestamp: time.Now(),
		RequestID: requestID,
		Duration:  time.Since(start).String(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Helper methods

// convertDomainToAPI converts domain.Fabric to API response format
func (fc *FabricControllerEnhanced) convertDomainToAPI(fabric *domain.Fabric) FabricResponse {
	return FabricResponse{
		ID:                fabric.ID,
		Name:              fabric.Name,
		Description:       fabric.Description,
		Status:            string(fabric.Status),
		ConnectionStatus:  string(fabric.ConnectionStatus),
		SyncStatus:        string(fabric.SyncStatus),
		KubernetesServer:  fabric.KubernetesServer,
		GitOpsDirectory:   fabric.GitOpsDirectory,
		GitOpsBranch:      fabric.GitOpsBranch,
		GitSyncStatus:     string(fabric.GitSyncStatus),
		LastGitSync:       fabric.LastGitSync,
		LastGitCommitHash: fabric.LastGitCommitHash,
		CachedCRDCount:    fabric.CachedCRDCount,
		CachedVPCCount:    fabric.CachedVPCCount,
		CachedSwitchCount: fabric.CachedSwitchCount,
		LastSyncTime:      fabric.LastSyncTime,
		DriftStatus:       fabric.DriftStatus,
		DriftCount:        fabric.DriftCount,
		LastDriftCheck:    fabric.LastDriftCheck,
		CreatedAt:         fabric.Created,
		UpdatedAt:         fabric.LastModified,
		CreatedBy:         fabric.CreatedBy,
		ModifiedBy:        fabric.ModifiedBy,
		
		// Add computed fields
		StatusBadgeClass:     fabric.GetStatusBadgeClass(),
		ConnectionBadgeClass: fabric.GetConnectionBadgeClass(),
		SyncBadgeClass:       fabric.GetSyncBadgeClass(),
		GitSyncBadgeClass:    fabric.GetGitSyncBadgeClass(),
		
		Metadata: map[string]interface{}{
			"can_sync":         fabric.CanSync(),
			"is_connected":     fabric.IsConnected(),
			"is_synced":        fabric.IsSynced(),
			"has_drift":        fabric.HasDrift(),
			"can_perform_gitops": fabric.CanPerformGitOps(),
			"needs_git_sync":   fabric.NeedsGitSync(),
		},
	}
}

// writeErrorResponse writes a standardized error response
func (fc *FabricControllerEnhanced) writeErrorResponse(w http.ResponseWriter, requestID, message string, statusCode int, start time.Time) {
	response := APIResponse{
		Success:   false,
		Error:     message,
		Timestamp: time.Now(),
		RequestID: requestID,
		Duration:  time.Since(start).String(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// Request/Response DTOs

type CreateFabricRequest struct {
	Name             string `json:"name" validate:"required"`
	Description      string `json:"description"`
	KubernetesServer string `json:"kubernetes_server" validate:"required"`
	KubernetesToken  string `json:"kubernetes_token,omitempty"`
	GitOpsDirectory  string `json:"gitops_directory"`
	GitOpsBranch     string `json:"gitops_branch"`
}

type UpdateFabricRequest struct {
	Name             string  `json:"name,omitempty"`
	Description      *string `json:"description,omitempty"`
	KubernetesServer string  `json:"kubernetes_server,omitempty"`
	GitOpsDirectory  string  `json:"gitops_directory,omitempty"`
	GitOpsBranch     string  `json:"gitops_branch,omitempty"`
	Status           string  `json:"status,omitempty"`
}

type FabricResponse struct {
	ID                   string     `json:"id"`
	Name                 string     `json:"name"`
	Description          string     `json:"description"`
	Status               string     `json:"status"`
	ConnectionStatus     string     `json:"connection_status"`
	SyncStatus           string     `json:"sync_status"`
	KubernetesServer     string     `json:"kubernetes_server"`
	GitOpsDirectory      string     `json:"gitops_directory"`
	GitOpsBranch         string     `json:"gitops_branch"`
	GitSyncStatus        string     `json:"git_sync_status"`
	LastGitSync          *time.Time `json:"last_git_sync,omitempty"`
	LastGitCommitHash    string     `json:"last_git_commit_hash,omitempty"`
	CachedCRDCount       int        `json:"cached_crd_count"`
	CachedVPCCount       int        `json:"cached_vpc_count"`
	CachedSwitchCount    int        `json:"cached_switch_count"`
	LastSyncTime         time.Time  `json:"last_sync_time"`
	DriftStatus          string     `json:"drift_status"`
	DriftCount           int        `json:"drift_count"`
	LastDriftCheck       time.Time  `json:"last_drift_check"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	CreatedBy            string     `json:"created_by"`
	ModifiedBy           string     `json:"modified_by"`
	
	// Computed fields for UI
	StatusBadgeClass     string                 `json:"status_badge_class"`
	ConnectionBadgeClass string                 `json:"connection_badge_class"`
	SyncBadgeClass       string                 `json:"sync_badge_class"`
	GitSyncBadgeClass    string                 `json:"git_sync_badge_class"`
	Metadata             map[string]interface{} `json:"metadata"`
}

// NewFabricRouterEnhanced creates and configures the enhanced fabric API router
func NewFabricRouterEnhanced() (*mux.Router, error) {
	controller, err := NewFabricControllerEnhanced()
	if err != nil {
		return nil, fmt.Errorf("failed to create enhanced fabric controller: %w", err)
	}
	
	router := mux.NewRouter()
	
	// Apply CORS middleware
	router.Use(corsMiddleware)
	router.Use(contentTypeMiddleware)
	
	// API routes
	apiRouter := router.PathPrefix("/api").Subrouter()
	
	// Fabric routes
	apiRouter.HandleFunc("/fabrics", controller.ListFabrics).Methods("GET")
	apiRouter.HandleFunc("/fabrics", controller.CreateFabric).Methods("POST")
	apiRouter.HandleFunc("/fabrics/{id}", controller.GetFabric).Methods("GET")
	apiRouter.HandleFunc("/fabrics/{id}", controller.UpdateFabric).Methods("PUT")
	apiRouter.HandleFunc("/fabrics/{id}", controller.DeleteFabric).Methods("DELETE")
	apiRouter.HandleFunc("/fabrics/{id}/sync", controller.SyncFabric).Methods("POST")
	apiRouter.HandleFunc("/fabrics/{id}/test", controller.TestFabricConnection).Methods("POST")
	
	return router, nil
}

// Middleware functions

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}
		
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

func contentTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" || r.Method == "PUT" {
			contentType := r.Header.Get("Content-Type")
			if contentType != "application/json" {
				response := APIResponse{
					Success:   false,
					Error:     "Content-Type must be application/json",
					Timestamp: time.Now(),
					RequestID: uuid.New().String(),
					Duration:  "0ms",
				}
				
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnsupportedMediaType)
				json.NewEncoder(w).Encode(response)
				return
			}
		}
		
		next.ServeHTTP(w, r)
	})
}