package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/hedgehog/cnoc/internal/domain"
)

// MemoryFabricRepository implements FabricRepository interface using in-memory storage
// This follows the same pattern as ConfigurationRepositoryImpl for consistency
type MemoryFabricRepository struct {
	mu      sync.RWMutex
	fabrics map[string]*domain.Fabric
	nextID  int
}

// NewMemoryFabricRepository creates a new in-memory fabric repository
func NewMemoryFabricRepository() *MemoryFabricRepository {
	return &MemoryFabricRepository{
		fabrics: make(map[string]*domain.Fabric),
		nextID:  1,
	}
}

// Save persists a fabric to the repository
func (r *MemoryFabricRepository) Save(ctx context.Context, fabric *domain.Fabric) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Validate the fabric before saving
	if err := fabric.Validate(); err != nil {
		return fmt.Errorf("fabric validation failed: %w", err)
	}

	// Set audit fields
	now := time.Now()
	if fabric.ID == "" {
		fabric.ID = fmt.Sprintf("fabric-%d", r.nextID)
		r.nextID++
		fabric.Created = now
	}
	fabric.LastModified = now

	// Set default values if not set
	if fabric.Status == "" {
		fabric.Status = domain.FabricStatusPlanned
	}
	if fabric.ConnectionStatus == "" {
		fabric.ConnectionStatus = domain.ConnectionStatusUnknown
	}
	if fabric.SyncStatus == "" {
		fabric.SyncStatus = domain.SyncStatusNeverSynced
	}
	if fabric.GitSyncStatus == "" {
		fabric.GitSyncStatus = domain.GitSyncStatusNeverSynced
	}
	if fabric.GitOpsBranch == "" {
		fabric.GitOpsBranch = "main"
	}

	r.fabrics[fabric.ID] = fabric
	return nil
}

// GetByID retrieves a fabric by its ID
func (r *MemoryFabricRepository) GetByID(ctx context.Context, id string) (*domain.Fabric, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	fabric, exists := r.fabrics[id]
	if !exists {
		return nil, fmt.Errorf("fabric with ID %s not found", id)
	}

	// Return a copy to prevent external modification
	fabricCopy := *fabric
	return &fabricCopy, nil
}

// GetByName retrieves a fabric by its name
func (r *MemoryFabricRepository) GetByName(ctx context.Context, name string) (*domain.Fabric, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, fabric := range r.fabrics {
		if fabric.Name == name {
			// Return a copy to prevent external modification
			fabricCopy := *fabric
			return &fabricCopy, nil
		}
	}

	return nil, fmt.Errorf("fabric with name %s not found", name)
}

// List retrieves fabrics with pagination
func (r *MemoryFabricRepository) List(ctx context.Context, page, pageSize int) ([]*domain.Fabric, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Convert map to slice for pagination
	var allFabrics []*domain.Fabric
	for _, fabric := range r.fabrics {
		// Add a copy to prevent external modification
		fabricCopy := *fabric
		allFabrics = append(allFabrics, &fabricCopy)
	}

	totalCount := len(allFabrics)

	// Calculate pagination (page is 1-based)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	
	offset := (page - 1) * pageSize
	if offset >= totalCount {
		return []*domain.Fabric{}, totalCount, nil
	}

	end := offset + pageSize
	if end > totalCount {
		end = totalCount
	}

	return allFabrics[offset:end], totalCount, nil
}

// Delete removes a fabric from the repository
func (r *MemoryFabricRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.fabrics[id]; !exists {
		return fmt.Errorf("fabric with ID %s not found", id)
	}

	delete(r.fabrics, id)
	return nil
}

// ExistsByName checks if a fabric with the given name exists
func (r *MemoryFabricRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, fabric := range r.fabrics {
		if fabric.Name == name {
			return true, nil
		}
	}

	return false, nil
}

// Additional helper methods for testing and development

// Clear removes all fabrics from the repository (useful for testing)
func (r *MemoryFabricRepository) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fabrics = make(map[string]*domain.Fabric)
	r.nextID = 1
}

// Count returns the total number of fabrics in the repository
func (r *MemoryFabricRepository) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.fabrics)
}

// PostgreSQLFabricRepository implements FabricRepository interface using PostgreSQL
// This is the production repository implementation for CNOC
type PostgreSQLFabricRepository struct {
	db *sql.DB
}

// NewPostgreSQLFabricRepository creates a new PostgreSQL-backed fabric repository
func NewPostgreSQLFabricRepository(db *sql.DB) *PostgreSQLFabricRepository {
	return &PostgreSQLFabricRepository{
		db: db,
	}
}

// Save persists a fabric to PostgreSQL database
func (r *PostgreSQLFabricRepository) Save(ctx context.Context, fabric *domain.Fabric) error {
	// Validate the fabric before saving
	if err := fabric.Validate(); err != nil {
		return fmt.Errorf("fabric validation failed: %w", err)
	}

	// Set audit fields and generate ID if needed
	now := time.Now()
	isNew := fabric.ID == ""
	
	if isNew {
		fabric.ID = uuid.New().String()
		fabric.Created = now
	}
	fabric.LastModified = now

	// Set default values if not set
	if fabric.Status == "" {
		fabric.Status = domain.FabricStatusPlanned
	}
	if fabric.ConnectionStatus == "" {
		fabric.ConnectionStatus = domain.ConnectionStatusUnknown
	}
	if fabric.SyncStatus == "" {
		fabric.SyncStatus = domain.SyncStatusNeverSynced
	}
	if fabric.GitSyncStatus == "" {
		fabric.GitSyncStatus = domain.GitSyncStatusNeverSynced
	}
	if fabric.GitOpsBranch == "" {
		fabric.GitOpsBranch = "main"
	}
	if fabric.CreatedBy == "" {
		fabric.CreatedBy = "system"
	}
	if fabric.ModifiedBy == "" {
		fabric.ModifiedBy = "system"
	}

	var query string
	if isNew {
		// INSERT new fabric
		query = `
		INSERT INTO fabrics (
			id, name, description, status, connection_status, sync_status,
			kubernetes_server, kubernetes_token, git_repository_id, git_repository,
			gitops_directory, gitops_branch, last_git_sync, last_git_commit_hash,
			git_sync_status, cached_crd_count, cached_vpc_count, cached_switch_count,
			last_sync_time, drift_status, drift_count, last_drift_check,
			created, last_modified, created_by, modified_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26
		)`
		
		_, err := r.db.ExecContext(ctx, query,
			fabric.ID, fabric.Name, fabric.Description,
			string(fabric.Status), string(fabric.ConnectionStatus), string(fabric.SyncStatus),
			fabric.KubernetesServer, fabric.KubernetesToken,
			fabric.GitRepositoryID, fabric.GitOpsDirectory, // git_repository field will be null for now
			fabric.GitOpsDirectory, fabric.GitOpsBranch,
			fabric.LastGitSync, fabric.LastGitCommitHash, string(fabric.GitSyncStatus),
			fabric.CachedCRDCount, fabric.CachedVPCCount, fabric.CachedSwitchCount,
			fabric.LastSyncTime, fabric.DriftStatus, fabric.DriftCount, fabric.LastDriftCheck,
			fabric.Created, fabric.LastModified, fabric.CreatedBy, fabric.ModifiedBy)
		
		if err != nil {
			if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" { // unique_violation
				return fmt.Errorf("fabric with name '%s' already exists", fabric.Name)
			}
			return fmt.Errorf("failed to create fabric: %w", err)
		}
	} else {
		// UPDATE existing fabric
		query = `
		UPDATE fabrics SET
			name = $2, description = $3, status = $4, connection_status = $5, sync_status = $6,
			kubernetes_server = $7, kubernetes_token = $8, git_repository_id = $9, git_repository = $10,
			gitops_directory = $11, gitops_branch = $12, last_git_sync = $13, last_git_commit_hash = $14,
			git_sync_status = $15, cached_crd_count = $16, cached_vpc_count = $17, cached_switch_count = $18,
			last_sync_time = $19, drift_status = $20, drift_count = $21, last_drift_check = $22,
			last_modified = $23, modified_by = $24
		WHERE id = $1`
		
		result, err := r.db.ExecContext(ctx, query,
			fabric.ID, fabric.Name, fabric.Description,
			string(fabric.Status), string(fabric.ConnectionStatus), string(fabric.SyncStatus),
			fabric.KubernetesServer, fabric.KubernetesToken,
			fabric.GitRepositoryID, fabric.GitOpsDirectory, // git_repository field placeholder
			fabric.GitOpsDirectory, fabric.GitOpsBranch,
			fabric.LastGitSync, fabric.LastGitCommitHash, string(fabric.GitSyncStatus),
			fabric.CachedCRDCount, fabric.CachedVPCCount, fabric.CachedSwitchCount,
			fabric.LastSyncTime, fabric.DriftStatus, fabric.DriftCount, fabric.LastDriftCheck,
			fabric.LastModified, fabric.ModifiedBy)
		
		if err != nil {
			if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" { // unique_violation
				return fmt.Errorf("fabric with name '%s' already exists", fabric.Name)
			}
			return fmt.Errorf("failed to update fabric: %w", err)
		}
		
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("failed to get rows affected: %w", err)
		}
		if rowsAffected == 0 {
			return fmt.Errorf("fabric with ID %s not found", fabric.ID)
		}
	}

	return nil
}

// GetByID retrieves a fabric by its ID from PostgreSQL
func (r *PostgreSQLFabricRepository) GetByID(ctx context.Context, id string) (*domain.Fabric, error) {
	query := `
	SELECT 
		id, name, description, status, connection_status, sync_status,
		kubernetes_server, COALESCE(kubernetes_token, ''), 
		git_repository_id, COALESCE(git_repository, ''),
		COALESCE(gitops_directory, ''), COALESCE(gitops_branch, 'main'),
		last_git_sync, COALESCE(last_git_commit_hash, ''), git_sync_status,
		cached_crd_count, cached_vpc_count, cached_switch_count,
		last_sync_time, COALESCE(drift_status, ''), drift_count, last_drift_check,
		created, last_modified, COALESCE(created_by, ''), COALESCE(modified_by, '')
	FROM fabrics WHERE id = $1`

	fabric := &domain.Fabric{}
	var gitRepositoryID sql.NullString
	var lastGitSync sql.NullTime
	
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&fabric.ID, &fabric.Name, &fabric.Description,
		&fabric.Status, &fabric.ConnectionStatus, &fabric.SyncStatus,
		&fabric.KubernetesServer, &fabric.KubernetesToken,
		&gitRepositoryID, &fabric.GitOpsDirectory, // git_repository field placeholder
		&fabric.GitOpsDirectory, &fabric.GitOpsBranch,
		&lastGitSync, &fabric.LastGitCommitHash, &fabric.GitSyncStatus,
		&fabric.CachedCRDCount, &fabric.CachedVPCCount, &fabric.CachedSwitchCount,
		&fabric.LastSyncTime, &fabric.DriftStatus, &fabric.DriftCount, &fabric.LastDriftCheck,
		&fabric.Created, &fabric.LastModified, &fabric.CreatedBy, &fabric.ModifiedBy)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("fabric with ID %s not found", id)
		}
		return nil, fmt.Errorf("failed to get fabric: %w", err)
	}

	// Handle nullable fields
	if gitRepositoryID.Valid {
		fabric.GitRepositoryID = &gitRepositoryID.String
	}
	if lastGitSync.Valid {
		fabric.LastGitSync = &lastGitSync.Time
	}

	return fabric, nil
}

// GetByName retrieves a fabric by its name from PostgreSQL
func (r *PostgreSQLFabricRepository) GetByName(ctx context.Context, name string) (*domain.Fabric, error) {
	query := `
	SELECT 
		id, name, description, status, connection_status, sync_status,
		kubernetes_server, COALESCE(kubernetes_token, ''), 
		git_repository_id, COALESCE(git_repository, ''),
		COALESCE(gitops_directory, ''), COALESCE(gitops_branch, 'main'),
		last_git_sync, COALESCE(last_git_commit_hash, ''), git_sync_status,
		cached_crd_count, cached_vpc_count, cached_switch_count,
		last_sync_time, COALESCE(drift_status, ''), drift_count, last_drift_check,
		created, last_modified, COALESCE(created_by, ''), COALESCE(modified_by, '')
	FROM fabrics WHERE name = $1`

	fabric := &domain.Fabric{}
	var gitRepositoryID sql.NullString
	var lastGitSync sql.NullTime
	
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&fabric.ID, &fabric.Name, &fabric.Description,
		&fabric.Status, &fabric.ConnectionStatus, &fabric.SyncStatus,
		&fabric.KubernetesServer, &fabric.KubernetesToken,
		&gitRepositoryID, &fabric.GitOpsDirectory, // git_repository placeholder
		&fabric.GitOpsDirectory, &fabric.GitOpsBranch,
		&lastGitSync, &fabric.LastGitCommitHash, &fabric.GitSyncStatus,
		&fabric.CachedCRDCount, &fabric.CachedVPCCount, &fabric.CachedSwitchCount,
		&fabric.LastSyncTime, &fabric.DriftStatus, &fabric.DriftCount, &fabric.LastDriftCheck,
		&fabric.Created, &fabric.LastModified, &fabric.CreatedBy, &fabric.ModifiedBy)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("fabric with name %s not found", name)
		}
		return nil, fmt.Errorf("failed to get fabric: %w", err)
	}

	// Handle nullable fields
	if gitRepositoryID.Valid {
		fabric.GitRepositoryID = &gitRepositoryID.String
	}
	if lastGitSync.Valid {
		fabric.LastGitSync = &lastGitSync.Time
	}

	return fabric, nil
}

// List retrieves fabrics with pagination from PostgreSQL
func (r *PostgreSQLFabricRepository) List(ctx context.Context, page, pageSize int) ([]*domain.Fabric, int, error) {
	// Calculate pagination (page is 1-based)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	
	offset := (page - 1) * pageSize

	// Get total count
	var totalCount int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM fabrics").Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total fabric count: %w", err)
	}

	// Get paginated results
	query := `
	SELECT 
		id, name, description, status, connection_status, sync_status,
		kubernetes_server, COALESCE(kubernetes_token, ''), 
		git_repository_id, COALESCE(git_repository, ''),
		COALESCE(gitops_directory, ''), COALESCE(gitops_branch, 'main'),
		last_git_sync, COALESCE(last_git_commit_hash, ''), git_sync_status,
		cached_crd_count, cached_vpc_count, cached_switch_count,
		last_sync_time, COALESCE(drift_status, ''), drift_count, last_drift_check,
		created, last_modified, COALESCE(created_by, ''), COALESCE(modified_by, '')
	FROM fabrics 
	ORDER BY created DESC
	LIMIT $1 OFFSET $2`

	rows, err := r.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query fabrics: %w", err)
	}
	defer rows.Close()

	var fabrics []*domain.Fabric
	for rows.Next() {
		fabric := &domain.Fabric{}
		var gitRepositoryID sql.NullString
		var lastGitSync sql.NullTime
		
		err := rows.Scan(
			&fabric.ID, &fabric.Name, &fabric.Description,
			&fabric.Status, &fabric.ConnectionStatus, &fabric.SyncStatus,
			&fabric.KubernetesServer, &fabric.KubernetesToken,
			&gitRepositoryID, &fabric.GitOpsDirectory, // git_repository placeholder
			&fabric.GitOpsDirectory, &fabric.GitOpsBranch,
			&lastGitSync, &fabric.LastGitCommitHash, &fabric.GitSyncStatus,
			&fabric.CachedCRDCount, &fabric.CachedVPCCount, &fabric.CachedSwitchCount,
			&fabric.LastSyncTime, &fabric.DriftStatus, &fabric.DriftCount, &fabric.LastDriftCheck,
			&fabric.Created, &fabric.LastModified, &fabric.CreatedBy, &fabric.ModifiedBy)

		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan fabric row: %w", err)
		}

		// Handle nullable fields
		if gitRepositoryID.Valid {
			fabric.GitRepositoryID = &gitRepositoryID.String
		}
		if lastGitSync.Valid {
			fabric.LastGitSync = &lastGitSync.Time
		}

		fabrics = append(fabrics, fabric)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate fabric rows: %w", err)
	}

	return fabrics, totalCount, nil
}

// Delete removes a fabric from PostgreSQL
func (r *PostgreSQLFabricRepository) Delete(ctx context.Context, id string) error {
	query := "DELETE FROM fabrics WHERE id = $1"
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete fabric: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("fabric with ID %s not found", id)
	}

	return nil
}

// ExistsByName checks if a fabric with the given name exists in PostgreSQL
func (r *PostgreSQLFabricRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM fabrics WHERE name = $1", name).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check fabric existence: %w", err)
	}
	return count > 0, nil
}

// FabricRepository interface definition
type FabricRepository interface {
	Save(ctx context.Context, fabric *domain.Fabric) error
	GetByID(ctx context.Context, id string) (*domain.Fabric, error)
	GetByName(ctx context.Context, name string) (*domain.Fabric, error)
	List(ctx context.Context, page, pageSize int) ([]*domain.Fabric, int, error)
	Delete(ctx context.Context, id string) error
	ExistsByName(ctx context.Context, name string) (bool, error)
}