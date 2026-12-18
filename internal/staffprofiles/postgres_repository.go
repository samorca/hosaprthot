package staffprofiles

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

type PostgresRepository struct{}

func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

func (r *PostgresRepository) HasOrganizationStaff(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
) (bool, error) {
	var exists bool
	err := db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM organization_memberships
			WHERE organization_id = $1 AND user_id = $2
			UNION ALL
			SELECT 1
			FROM organization_properties op
			JOIN property_memberships pm ON pm.property_id = op.property_id
			WHERE op.organization_id = $1 AND pm.user_id = $2
		)
	`, organizationID.String(), userID.String()).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check staff organization membership: %w", err)
	}
	return exists, nil
}

func (r *PostgresRepository) GetProfile(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
) (*StaffProfile, error) {
	var profile StaffProfile
	var hiredOn *string
	var photoType *string
	var photoSize int
	var photoUpdatedAt *time.Time
	err := db.QueryRow(ctx, `
		SELECT organization_id, user_id, employee_number, job_title,
			department, employment_type, employment_status, hired_on::text,
			photo_content_type, photo_size_bytes, updated_at, created_at, updated_at
		FROM staff_profiles
		WHERE organization_id = $1 AND user_id = $2
	`, organizationID.String(), userID.String()).Scan(
		&profile.OrganizationID, &profile.UserID, &profile.EmployeeNumber, &profile.JobTitle,
		&profile.Department, &profile.EmploymentType, &profile.EmploymentStatus, &hiredOn,
		&photoType, &photoSize, &photoUpdatedAt, &profile.CreatedAt, &profile.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, fmt.Errorf("load staff profile: %w", err)
	}
	if hiredOn != nil {
		profile.HiredOn = hiredOn
	}
	if photoType != nil {
		updatedAt := profile.UpdatedAt
		if photoUpdatedAt != nil {
			updatedAt = *photoUpdatedAt
		}
		profile.Photo = &PhotoMetadata{
			ContentType: *photoType,
			SizeBytes:   photoSize,
			UpdatedAt:   updatedAt,
		}
	}
	return &profile, nil
}

func (r *PostgresRepository) UpsertProfile(
	ctx context.Context,
	db database.Querier,
	profile *StaffProfile,
) error {
	_, err := db.Exec(ctx, `
		INSERT INTO staff_profiles (
			organization_id, user_id, employee_number, job_title,
			department, employment_type, employment_status, hired_on,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (organization_id, user_id) DO UPDATE SET
			employee_number = EXCLUDED.employee_number,
			job_title = EXCLUDED.job_title,
			department = EXCLUDED.department,
			employment_type = EXCLUDED.employment_type,
			employment_status = EXCLUDED.employment_status,
			hired_on = EXCLUDED.hired_on,
			updated_at = EXCLUDED.updated_at
	`, profile.OrganizationID.String(), profile.UserID.String(),
		profile.EmployeeNumber, profile.JobTitle, profile.Department,
		profile.EmploymentType, profile.EmploymentStatus, profile.HiredOn,
		profile.CreatedAt, profile.UpdatedAt)
	if err != nil {
		return fmt.Errorf("save staff profile: %w", err)
	}
	return nil
}

func (r *PostgresRepository) EnsureProfile(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
	now time.Time,
) error {
	_, err := db.Exec(ctx, `
		INSERT INTO staff_profiles (organization_id, user_id, created_at, updated_at)
		VALUES ($1, $2, $3, $3)
		ON CONFLICT (organization_id, user_id) DO NOTHING
	`, organizationID.String(), userID.String(), now.UTC())
	if err != nil {
		return fmt.Errorf("initialize staff profile: %w", err)
	}
	return nil
}

func (r *PostgresRepository) SaveSensitive(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
	ciphertext []byte,
	keyID string,
	now time.Time,
) error {
	result, err := db.Exec(ctx, `
		UPDATE staff_profiles
		SET sensitive_ciphertext = $3, sensitive_key_id = $4, updated_at = $5
		WHERE organization_id = $1 AND user_id = $2
	`, organizationID.String(), userID.String(), ciphertext, keyID, now.UTC())
	if err != nil {
		return fmt.Errorf("save encrypted staff profile: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PostgresRepository) GetSensitive(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
) ([]byte, string, error) {
	var ciphertext []byte
	var keyID *string
	err := db.QueryRow(ctx, `
		SELECT sensitive_ciphertext, sensitive_key_id
		FROM staff_profiles
		WHERE organization_id = $1 AND user_id = $2
	`, organizationID.String(), userID.String()).Scan(&ciphertext, &keyID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrSensitiveNotFound
		}
		return nil, "", fmt.Errorf("load encrypted staff profile: %w", err)
	}
	if keyID == nil {
		return nil, "", ErrSensitiveNotFound
	}
	return ciphertext, *keyID, nil
}

func (r *PostgresRepository) SavePhoto(
	ctx context.Context,
	db database.Querier,
	profile *StaffProfile,
) error {
	result, err := db.Exec(ctx, `
		UPDATE staff_profiles
		SET photo_ciphertext = $3, photo_key_id = $4,
			photo_content_type = $5, photo_size_bytes = $6, updated_at = $7
		WHERE organization_id = $1 AND user_id = $2
	`, profile.OrganizationID.String(), profile.UserID.String(),
		profile.photoCiphertext, profile.photoKeyID, profile.Photo.ContentType,
		profile.Photo.SizeBytes, profile.Photo.UpdatedAt.UTC())
	if err != nil {
		return fmt.Errorf("save encrypted staff photo: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PostgresRepository) GetPhoto(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
) (*StaffPhoto, error) {
	var photo StaffPhoto
	err := db.QueryRow(ctx, `
		SELECT photo_ciphertext, photo_key_id, photo_content_type
		FROM staff_profiles
		WHERE organization_id = $1 AND user_id = $2
		  AND photo_ciphertext IS NOT NULL
	`, organizationID.String(), userID.String()).Scan(
		&photo.ciphertext, &photo.keyID, &photo.ContentType,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPhotoNotFound
		}
		return nil, fmt.Errorf("load encrypted staff photo: %w", err)
	}
	return &photo, nil
}

func (r *PostgresRepository) DeletePhoto(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
) error {
	result, err := db.Exec(ctx, `
		UPDATE staff_profiles
		SET photo_ciphertext = NULL, photo_key_id = NULL,
			photo_content_type = NULL, photo_size_bytes = 0, updated_at = now()
		WHERE organization_id = $1 AND user_id = $2 AND photo_ciphertext IS NOT NULL
	`, organizationID.String(), userID.String())
	if err != nil {
		return fmt.Errorf("delete staff photo: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrPhotoNotFound
	}
	return nil
}

func (r *PostgresRepository) ListDocuments(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
) ([]StaffDocument, error) {
	rows, err := db.Query(ctx, `
		SELECT id, organization_id, user_id, document_type, file_name,
			content_type, size_bytes, uploaded_by, expires_on, uploaded_at
		FROM staff_profile_documents
		WHERE organization_id = $1 AND user_id = $2
		ORDER BY uploaded_at DESC, id
	`, organizationID.String(), userID.String())
	if err != nil {
		return nil, fmt.Errorf("list staff documents: %w", err)
	}
	defer rows.Close()
	documents := make([]StaffDocument, 0)
	for rows.Next() {
		var document StaffDocument
		var id, orgID, userID, uploadedBy string
		if err := rows.Scan(
			&id, &orgID, &userID, &document.DocumentType, &document.FileName,
			&document.ContentType, &document.SizeBytes, &uploadedBy,
			&document.ExpiresOn, &document.UploadedAt,
		); err != nil {
			return nil, fmt.Errorf("scan staff document: %w", err)
		}
		document.ID = identifiers.ID(id)
		document.OrganizationID = identifiers.ID(orgID)
		document.UserID = identifiers.ID(userID)
		document.UploadedBy = identifiers.ID(uploadedBy)
		documents = append(documents, document)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate staff documents: %w", err)
	}
	return documents, nil
}

func (r *PostgresRepository) CreateDocument(
	ctx context.Context,
	db database.Querier,
	document *StaffDocument,
) error {
	_, err := db.Exec(ctx, `
		INSERT INTO staff_profile_documents (
			id, organization_id, user_id, document_type, file_name,
			content_type, size_bytes, ciphertext, key_id, uploaded_by,
			expires_on, uploaded_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, document.ID.String(), document.OrganizationID.String(), document.UserID.String(),
		document.DocumentType, document.FileName, document.ContentType, document.SizeBytes,
		document.Ciphertext, document.KeyID, document.UploadedBy.String(),
		document.ExpiresOn, document.UploadedAt.UTC())
	if err != nil {
		return fmt.Errorf("save encrypted staff document: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetDocument(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID,
	documentID identifiers.ID,
) (*StaffDocument, error) {
	var document StaffDocument
	var orgID, userIDValue, uploaderID string
	err := db.QueryRow(ctx, `
		SELECT id, organization_id, user_id, document_type, file_name,
			content_type, size_bytes, ciphertext, key_id, uploaded_by,
			expires_on, uploaded_at
		FROM staff_profile_documents
		WHERE organization_id = $1 AND user_id = $2 AND id = $3
	`, organizationID.String(), userID.String(), documentID.String()).Scan(
		&document.ID, &orgID, &userIDValue, &document.DocumentType, &document.FileName,
		&document.ContentType, &document.SizeBytes, &document.Ciphertext, &document.KeyID,
		&uploaderID, &document.ExpiresOn, &document.UploadedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDocumentNotFound
		}
		return nil, fmt.Errorf("load encrypted staff document: %w", err)
	}
	document.OrganizationID = identifiers.ID(orgID)
	document.UserID = identifiers.ID(userIDValue)
	document.UploadedBy = identifiers.ID(uploaderID)
	return &document, nil
}

func (r *PostgresRepository) DeleteDocument(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID,
	documentID identifiers.ID,
) error {
	result, err := db.Exec(ctx, `
		DELETE FROM staff_profile_documents
		WHERE organization_id = $1 AND user_id = $2 AND id = $3
	`, organizationID.String(), userID.String(), documentID.String())
	if err != nil {
		return fmt.Errorf("delete staff document: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrDocumentNotFound
	}
	return nil
}

func (r *PostgresRepository) ListAssignments(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
) ([]StaffAssignment, error) {
	rows, err := db.Query(ctx, `
		SELECT 'ORGANIZATION', om.organization_id, o.name, om.role
		FROM organization_memberships om
		JOIN organizations o ON o.id = om.organization_id
		WHERE om.organization_id = $1 AND om.user_id = $2
		UNION ALL
		SELECT 'PROPERTY', p.id, p.name, pm.role
		FROM organization_properties op
		JOIN properties p ON p.id = op.property_id
		JOIN property_memberships pm ON pm.property_id = p.id
		WHERE op.organization_id = $1 AND pm.user_id = $2
		ORDER BY 1, 3, 4
	`, organizationID.String(), userID.String())
	if err != nil {
		return nil, fmt.Errorf("list staff organization and property assignments: %w", err)
	}
	defer rows.Close()
	assignments := make([]StaffAssignment, 0)
	for rows.Next() {
		var assignment StaffAssignment
		var id string
		if err := rows.Scan(&assignment.Scope, &id, &assignment.PropertyName, &assignment.Role); err != nil {
			return nil, fmt.Errorf("scan staff assignment: %w", err)
		}
		if assignment.Scope == "PROPERTY" {
			parsed, err := identifiers.Parse(id)
			if err != nil {
				return nil, fmt.Errorf("parse staff assignment property ID: %w", err)
			}
			assignment.PropertyID = &parsed
		}
		assignments = append(assignments, assignment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate staff assignments: %w", err)
	}
	return assignments, nil
}

func (r *PostgresRepository) ListDirectory(
	ctx context.Context,
	db database.Querier,
	organizationID identifiers.ID,
	params pagination.Params,
) ([]DirectoryEntry, pagination.Meta, error) {
	const members = `
		WITH organization_staff AS (
			SELECT user_id
			FROM organization_memberships
			WHERE organization_id = $1
			UNION
			SELECT pm.user_id
			FROM organization_properties op
			JOIN property_memberships pm ON pm.property_id = op.property_id
			WHERE op.organization_id = $1
		)
	`
	var total int64
	if err := db.QueryRow(ctx, members+`
		SELECT count(*)
		FROM organization_staff os
		JOIN users u ON u.id = os.user_id
		WHERE u.deleted_at IS NULL
	`, organizationID.String()).Scan(&total); err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("count organization staff directory: %w", err)
	}
	rows, err := db.Query(ctx, members+`
		SELECT u.id, u.first_name, u.last_name, u.email::text, u.phone,
			COALESCE(sp.job_title, ''), COALESCE(sp.department, ''),
			(sp.photo_ciphertext IS NOT NULL)
		FROM organization_staff os
		JOIN users u ON u.id = os.user_id
		LEFT JOIN staff_profiles sp
			ON sp.organization_id = $1 AND sp.user_id = u.id
		WHERE u.deleted_at IS NULL
		ORDER BY lower(u.last_name), lower(u.first_name), u.id
		LIMIT $2 OFFSET $3
	`, organizationID.String(), params.Limit(), params.Offset())
	if err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("list organization staff directory: %w", err)
	}
	defer rows.Close()
	entries := make([]DirectoryEntry, 0, params.Limit())
	for rows.Next() {
		var entry DirectoryEntry
		var id string
		if err := rows.Scan(&id, &entry.FirstName, &entry.LastName, &entry.Email,
			&entry.Phone, &entry.JobTitle, &entry.Department, &entry.PhotoAvailable); err != nil {
			return nil, pagination.Meta{}, fmt.Errorf("scan organization staff directory: %w", err)
		}
		entry.UserID = identifiers.ID(id)
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("iterate organization staff directory: %w", err)
	}
	return entries, pagination.NewMeta(params, total), nil
}

func (r *PostgresRepository) ListActivity(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
	params pagination.Params,
) ([]ActivityEntry, pagination.Meta, error) {
	const scope = `
		FROM audit_events ae
		WHERE ae.actor_type = 'USER'
			AND ae.actor_id = $1
			AND (
				(
					ae.metadata->>'organization_id' = $2
					AND ae.metadata->>'route_pattern' LIKE '%/organizations/{organizationID}/%'
				)
				OR EXISTS (
					SELECT 1
					FROM organization_properties op
					WHERE op.organization_id = $2
						AND op.property_id = ae.property_id
				)
			)
	`
	var total int64
	if err := db.QueryRow(ctx, `SELECT count(*) `+scope, userID.String(), organizationID.String()).Scan(&total); err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("count staff activity: %w", err)
	}
	rows, err := db.Query(ctx, `
		SELECT ae.id, ae.property_id, ae.actor_id, ae.action,
			ae.resource_type, ae.resource_id, ae.outcome, ae.occurred_at
	`+scope+`
		ORDER BY ae.occurred_at DESC, ae.id DESC
		LIMIT $3 OFFSET $4
	`, userID.String(), organizationID.String(), params.Limit(), params.Offset())
	if err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("list staff activity: %w", err)
	}
	defer rows.Close()
	entries := make([]ActivityEntry, 0, params.Limit())
	for rows.Next() {
		var entry ActivityEntry
		var id string
		var propertyID *string
		if err := rows.Scan(
			&id, &propertyID, &entry.ActorID, &entry.Action, &entry.ResourceType,
			&entry.ResourceID, &entry.Outcome, &entry.OccurredAt,
		); err != nil {
			return nil, pagination.Meta{}, fmt.Errorf("scan staff activity: %w", err)
		}
		entry.ID = identifiers.ID(id)
		if propertyID != nil {
			parsed, err := identifiers.Parse(*propertyID)
			if err != nil {
				return nil, pagination.Meta{}, fmt.Errorf("parse staff activity property ID: %w", err)
			}
			entry.PropertyID = &parsed
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("iterate staff activity: %w", err)
	}
	return entries, pagination.NewMeta(params, total), nil
}

func (r *PostgresRepository) ListKeyRotationCandidates(
	ctx context.Context,
	db database.Querier,
	activeKeyID string,
	limit int,
) ([]KeyRotationCandidate, error) {
	rows, err := db.Query(ctx, `
		SELECT sp.organization_id, sp.user_id
		FROM staff_profiles sp
		WHERE (sp.sensitive_key_id IS DISTINCT FROM $1 AND sp.sensitive_ciphertext IS NOT NULL)
			OR (sp.photo_key_id IS DISTINCT FROM $1 AND sp.photo_ciphertext IS NOT NULL)
			OR EXISTS (
				SELECT 1
				FROM staff_profile_documents d
				WHERE d.organization_id = sp.organization_id
					AND d.user_id = sp.user_id
					AND d.key_id <> $1
			)
		ORDER BY sp.organization_id, sp.user_id
		LIMIT $2
	`, activeKeyID, limit)
	if err != nil {
		return nil, fmt.Errorf("list staff profiles for key rotation: %w", err)
	}
	defer rows.Close()
	candidates := make([]KeyRotationCandidate, 0, limit)
	for rows.Next() {
		var candidate KeyRotationCandidate
		if err := rows.Scan(&candidate.OrganizationID, &candidate.UserID); err != nil {
			return nil, fmt.Errorf("scan staff profile key rotation candidate: %w", err)
		}
		candidates = append(candidates, candidate)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate staff profile key rotation candidates: %w", err)
	}
	return candidates, nil
}

func (r *PostgresRepository) GetProfileCryptoForUpdate(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
) (*ProfileCryptoRecord, error) {
	var record ProfileCryptoRecord
	err := db.QueryRow(ctx, `
		SELECT organization_id, user_id, sensitive_ciphertext, sensitive_key_id,
			photo_ciphertext, photo_key_id
		FROM staff_profiles
		WHERE organization_id = $1 AND user_id = $2
		FOR UPDATE
	`, organizationID.String(), userID.String()).Scan(
		&record.OrganizationID, &record.UserID, &record.SensitiveCiphertext,
		&record.SensitiveKeyID, &record.PhotoCiphertext, &record.PhotoKeyID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, fmt.Errorf("load staff profile ciphertext for key rotation: %w", err)
	}
	return &record, nil
}

func (r *PostgresRepository) UpdateProfileCrypto(
	ctx context.Context,
	db database.Querier,
	record *ProfileCryptoRecord,
) error {
	result, err := db.Exec(ctx, `
		UPDATE staff_profiles
		SET sensitive_ciphertext = $3, sensitive_key_id = $4,
			photo_ciphertext = $5, photo_key_id = $6, updated_at = now()
		WHERE organization_id = $1 AND user_id = $2
	`, record.OrganizationID.String(), record.UserID.String(),
		record.SensitiveCiphertext, record.SensitiveKeyID,
		record.PhotoCiphertext, record.PhotoKeyID)
	if err != nil {
		return fmt.Errorf("update staff profile ciphertext after key rotation: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PostgresRepository) ListDocumentCryptoForUpdate(
	ctx context.Context,
	db database.Querier,
	organizationID,
	userID identifiers.ID,
	activeKeyID string,
) ([]DocumentCryptoRecord, error) {
	rows, err := db.Query(ctx, `
		SELECT id, ciphertext, key_id
		FROM staff_profile_documents
		WHERE organization_id = $1 AND user_id = $2 AND key_id <> $3
		ORDER BY id
		FOR UPDATE
	`, organizationID.String(), userID.String(), activeKeyID)
	if err != nil {
		return nil, fmt.Errorf("lock staff documents for key rotation: %w", err)
	}
	defer rows.Close()
	records := make([]DocumentCryptoRecord, 0)
	for rows.Next() {
		var record DocumentCryptoRecord
		if err := rows.Scan(&record.ID, &record.Ciphertext, &record.KeyID); err != nil {
			return nil, fmt.Errorf("scan staff document for key rotation: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate staff documents for key rotation: %w", err)
	}
	return records, nil
}

func (r *PostgresRepository) UpdateDocumentCrypto(
	ctx context.Context,
	db database.Querier,
	record *DocumentCryptoRecord,
) error {
	result, err := db.Exec(ctx, `
		UPDATE staff_profile_documents
		SET ciphertext = $2, key_id = $3
		WHERE id = $1
	`, record.ID.String(), record.Ciphertext, record.KeyID)
	if err != nil {
		return fmt.Errorf("update staff document ciphertext after key rotation: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrDocumentNotFound
	}
	return nil
}
