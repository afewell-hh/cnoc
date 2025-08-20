package postgresql

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hedgehog/cnoc/internal/domain"
	"github.com/lib/pq"
	"github.com/google/uuid"
)

// CRDRepository implements domain.CRDRepository using PostgreSQL
// Part of FORGE Symphony swarm coordination for CRD management
type CRDRepository struct {
	db *sql.DB
}

// NewCRDRepository creates a new PostgreSQL CRD repository
func NewCRDRepository(db *sql.DB) *CRDRepository {
	return &CRDRepository{
		db: db,
	}
}

// CreateCRD implements domain.CRDRepository.CreateCRD
func (r *CRDRepository) CreateCRD(crd *domain.CRDResource) error {
	// Validate CRD before creation
	if err := crd.Validate(); err != nil {
		return fmt.Errorf("CRD validation failed: %w", err)
	}

	// Generate UUID if not provided
	if crd.ID == "" {
		crd.ID = uuid.New().String()
	}

	// Prepare JSON fields
	labelsJSON, err := json.Marshal(crd.Labels)
	if err != nil {
		return fmt.Errorf("failed to marshal labels: %w", err)
	}

	specJSON := crd.Spec
	if specJSON == nil {
		specJSON = json.RawMessage("{}")
	}

	statusJSON := crd.Status
	if statusJSON == nil {
		statusJSON = json.RawMessage("{}")
	}

	// Set timestamps
	now := time.Now()
	crd.Created = now
	crd.LastModified = now
	crd.LastSyncTime = now

	query := `
		INSERT INTO crd_resources (
			id, fabric_id, name, kind, type, api_version, namespace, labels,
			spec, status, crd_status, validation_status, error_message,
			git_file_path, git_commit_hash, last_synced_from, last_sync_time,
			created, last_modified, created_by, modified_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12, $13,
			$14, $15, $16, $17,
			$18, $19, $20, $21
		)`

	_, err = r.db.Exec(query,
		crd.ID, crd.FabricID, crd.Name, crd.Kind, string(crd.Type),
		crd.APIVersion, crd.Namespace, labelsJSON,
		specJSON, statusJSON, string(crd.CRDStatus), crd.ValidationStatus, crd.ErrorMessage,
		crd.GitFilePath, crd.GitCommitHash, crd.LastSyncedFrom, crd.LastSyncTime,
		crd.Created, crd.LastModified, crd.CreatedBy, crd.ModifiedBy,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			switch pqErr.Code {
			case "23505": // unique_violation
				return fmt.Errorf("CRD with name '%s' and type '%s' already exists in fabric '%s'", crd.Name, crd.Type, crd.FabricID)
			case "23503": // foreign_key_violation
				return fmt.Errorf("fabric with ID '%s' does not exist", crd.FabricID)
			}
		}
		return fmt.Errorf("failed to create CRD: %w", err)
	}

	return nil
}

// GetCRD implements domain.CRDRepository.GetCRD
func (r *CRDRepository) GetCRD(id string) (*domain.CRDResource, error) {
	query := `
		SELECT 
			id, fabric_id, name, kind, type, api_version, namespace, labels,
			spec, status, crd_status, validation_status, error_message,
			git_file_path, git_commit_hash, last_synced_from, last_sync_time,
			created, last_modified, created_by, modified_by
		FROM crd_resources 
		WHERE id = $1`

	row := r.db.QueryRow(query, id)
	return r.scanCRD(row)
}

// GetCRDByName implements domain.CRDRepository.GetCRDByName
func (r *CRDRepository) GetCRDByName(fabricID, name string, crdType domain.CRDType) (*domain.CRDResource, error) {
	query := `
		SELECT 
			id, fabric_id, name, kind, type, api_version, namespace, labels,
			spec, status, crd_status, validation_status, error_message,
			git_file_path, git_commit_hash, last_synced_from, last_sync_time,
			created, last_modified, created_by, modified_by
		FROM crd_resources 
		WHERE fabric_id = $1 AND name = $2 AND type = $3`

	row := r.db.QueryRow(query, fabricID, name, string(crdType))
	return r.scanCRD(row)
}

// UpdateCRD implements domain.CRDRepository.UpdateCRD
func (r *CRDRepository) UpdateCRD(crd *domain.CRDResource) error {
	// Validate CRD before update
	if err := crd.Validate(); err != nil {
		return fmt.Errorf("CRD validation failed: %w", err)
	}

	// Prepare JSON fields
	labelsJSON, err := json.Marshal(crd.Labels)
	if err != nil {
		return fmt.Errorf("failed to marshal labels: %w", err)
	}

	query := `
		UPDATE crd_resources SET
			name = $2, kind = $3, type = $4, api_version = $5, namespace = $6, labels = $7,
			spec = $8, status = $9, crd_status = $10, validation_status = $11, error_message = $12,
			git_file_path = $13, git_commit_hash = $14, last_synced_from = $15, last_sync_time = $16,
			modified_by = $17
		WHERE id = $1`

	result, err := r.db.Exec(query,
		crd.ID, crd.Name, crd.Kind, string(crd.Type), crd.APIVersion, crd.Namespace, labelsJSON,
		crd.Spec, crd.Status, string(crd.CRDStatus), crd.ValidationStatus, crd.ErrorMessage,
		crd.GitFilePath, crd.GitCommitHash, crd.LastSyncedFrom, crd.LastSyncTime,
		crd.ModifiedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to update CRD: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("CRD with ID '%s' not found", crd.ID)
	}

	return nil
}

// DeleteCRD implements domain.CRDRepository.DeleteCRD
func (r *CRDRepository) DeleteCRD(id string) error {
	query := `DELETE FROM crd_resources WHERE id = $1`
	
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete CRD: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("CRD with ID '%s' not found", id)
	}

	return nil
}

// ListCRDs implements domain.CRDRepository.ListCRDs
func (r *CRDRepository) ListCRDs(fabricID string, crdType domain.CRDType, offset, limit int) ([]*domain.CRDResource, int, error) {
	// Count total CRDs for this fabric and type
	countQuery := `SELECT COUNT(*) FROM crd_resources WHERE fabric_id = $1`
	args := []interface{}{fabricID}
	
	if crdType != "" {
		countQuery += ` AND type = $2`
		args = append(args, string(crdType))
	}

	var totalCount int
	err := r.db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count CRDs: %w", err)
	}

	// Query CRDs with pagination
	query := `
		SELECT 
			id, fabric_id, name, kind, type, api_version, namespace, labels,
			spec, status, crd_status, validation_status, error_message,
			git_file_path, git_commit_hash, last_synced_from, last_sync_time,
			created, last_modified, created_by, modified_by
		FROM crd_resources 
		WHERE fabric_id = $1`

	queryArgs := []interface{}{fabricID}
	if crdType != "" {
		query += ` AND type = $2`
		queryArgs = append(queryArgs, string(crdType))
	}

	query += ` ORDER BY created DESC LIMIT $` + fmt.Sprintf("%d", len(queryArgs)+1) + 
			 ` OFFSET $` + fmt.Sprintf("%d", len(queryArgs)+2)
	queryArgs = append(queryArgs, limit, offset)

	rows, err := r.db.Query(query, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query CRDs: %w", err)
	}
	defer rows.Close()

	var crds []*domain.CRDResource
	for rows.Next() {
		crd, err := r.scanCRDFromRows(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan CRD: %w", err)
		}
		crds = append(crds, crd)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows iteration error: %w", err)
	}

	return crds, totalCount, nil
}

// ListAllCRDs implements domain.CRDRepository.ListAllCRDs
func (r *CRDRepository) ListAllCRDs(offset, limit int) ([]*domain.CRDResource, int, error) {
	// Count total CRDs
	var totalCount int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM crd_resources`).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count CRDs: %w", err)
	}

	// Query all CRDs with pagination
	query := `
		SELECT 
			id, fabric_id, name, kind, type, api_version, namespace, labels,
			spec, status, crd_status, validation_status, error_message,
			git_file_path, git_commit_hash, last_synced_from, last_sync_time,
			created, last_modified, created_by, modified_by
		FROM crd_resources 
		ORDER BY created DESC 
		LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query CRDs: %w", err)
	}
	defer rows.Close()

	var crds []*domain.CRDResource
	for rows.Next() {
		crd, err := r.scanCRDFromRows(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan CRD: %w", err)
		}
		crds = append(crds, crd)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows iteration error: %w", err)
	}

	return crds, totalCount, nil
}

// GetCRDsByFabric implements domain.CRDRepository.GetCRDsByFabric
func (r *CRDRepository) GetCRDsByFabric(fabricID string) ([]*domain.CRDResource, error) {
	query := `
		SELECT 
			id, fabric_id, name, kind, type, api_version, namespace, labels,
			spec, status, crd_status, validation_status, error_message,
			git_file_path, git_commit_hash, last_synced_from, last_sync_time,
			created, last_modified, created_by, modified_by
		FROM crd_resources 
		WHERE fabric_id = $1
		ORDER BY type, name`

	rows, err := r.db.Query(query, fabricID)
	if err != nil {
		return nil, fmt.Errorf("failed to query CRDs by fabric: %w", err)
	}
	defer rows.Close()

	var crds []*domain.CRDResource
	for rows.Next() {
		crd, err := r.scanCRDFromRows(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan CRD: %w", err)
		}
		crds = append(crds, crd)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return crds, nil
}

// CountCRDsByType implements domain.CRDRepository.CountCRDsByType
func (r *CRDRepository) CountCRDsByType(fabricID string) (map[domain.CRDType]int, error) {
	query := `
		SELECT type, COUNT(*) 
		FROM crd_resources 
		WHERE fabric_id = $1 
		GROUP BY type`

	rows, err := r.db.Query(query, fabricID)
	if err != nil {
		return nil, fmt.Errorf("failed to count CRDs by type: %w", err)
	}
	defer rows.Close()

	counts := make(map[domain.CRDType]int)
	for rows.Next() {
		var typeStr string
		var count int
		
		if err := rows.Scan(&typeStr, &count); err != nil {
			return nil, fmt.Errorf("failed to scan CRD count: %w", err)
		}
		
		counts[domain.CRDType(typeStr)] = count
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return counts, nil
}

// scanCRD scans a single CRD from sql.Row
func (r *CRDRepository) scanCRD(row *sql.Row) (*domain.CRDResource, error) {
	crd := &domain.CRDResource{}
	var labelsJSON []byte
	var typeStr string
	var crdStatusStr string

	err := row.Scan(
		&crd.ID, &crd.FabricID, &crd.Name, &crd.Kind, &typeStr,
		&crd.APIVersion, &crd.Namespace, &labelsJSON,
		&crd.Spec, &crd.Status, &crdStatusStr, &crd.ValidationStatus, &crd.ErrorMessage,
		&crd.GitFilePath, &crd.GitCommitHash, &crd.LastSyncedFrom, &crd.LastSyncTime,
		&crd.Created, &crd.LastModified, &crd.CreatedBy, &crd.ModifiedBy,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("CRD not found")
		}
		return nil, fmt.Errorf("failed to scan CRD: %w", err)
	}

	// Unmarshal JSON fields
	if err := json.Unmarshal(labelsJSON, &crd.Labels); err != nil {
		return nil, fmt.Errorf("failed to unmarshal labels: %w", err)
	}

	// Convert string fields to domain types
	crd.Type = domain.CRDType(typeStr)
	crd.CRDStatus = domain.CRDStatus(crdStatusStr)

	return crd, nil
}

// scanCRDFromRows scans a single CRD from sql.Rows
func (r *CRDRepository) scanCRDFromRows(rows *sql.Rows) (*domain.CRDResource, error) {
	crd := &domain.CRDResource{}
	var labelsJSON []byte
	var typeStr string
	var crdStatusStr string

	err := rows.Scan(
		&crd.ID, &crd.FabricID, &crd.Name, &crd.Kind, &typeStr,
		&crd.APIVersion, &crd.Namespace, &labelsJSON,
		&crd.Spec, &crd.Status, &crdStatusStr, &crd.ValidationStatus, &crd.ErrorMessage,
		&crd.GitFilePath, &crd.GitCommitHash, &crd.LastSyncedFrom, &crd.LastSyncTime,
		&crd.Created, &crd.LastModified, &crd.CreatedBy, &crd.ModifiedBy,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to scan CRD from rows: %w", err)
	}

	// Unmarshal JSON fields
	if err := json.Unmarshal(labelsJSON, &crd.Labels); err != nil {
		return nil, fmt.Errorf("failed to unmarshal labels: %w", err)
	}

	// Convert string fields to domain types
	crd.Type = domain.CRDType(typeStr)
	crd.CRDStatus = domain.CRDStatus(crdStatusStr)

	return crd, nil
}