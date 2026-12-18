package guests

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type PostgresIdentityRepository struct{}

func NewPostgresIdentityRepository() *PostgresIdentityRepository {
	return &PostgresIdentityRepository{}
}

var _ IdentityRepository = (*PostgresIdentityRepository)(nil)

func (r *PostgresIdentityRepository) GetIdentity(
	ctx context.Context,
	db database.Querier,
	propertyID,
	guestID identifiers.ID,
) (*encryptedIdentity, error) {
	return r.loadIdentity(ctx, db, propertyID, guestID, false)
}

func (r *PostgresIdentityRepository) GetIdentityForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID,
	guestID identifiers.ID,
) (*encryptedIdentity, error) {
	return r.loadIdentity(ctx, db, propertyID, guestID, true)
}

func (r *PostgresIdentityRepository) loadIdentity(
	ctx context.Context,
	db database.Querier,
	propertyID,
	guestID identifiers.ID,
	forUpdate bool,
) (*encryptedIdentity, error) {
	const query = `
		SELECT
			identity_ciphertext,
			identity_key_id,
			document_ciphertext,
			document_key_id,
			document_content_type,
			document_size_bytes,
			document_uploaded_at,
			retention_expires_at,
			created_at,
			updated_at
		FROM guest_identities
		WHERE property_id = $1 AND guest_id = $2
	`
	lock := ""
	if forUpdate {
		lock = " FOR UPDATE"
	}
	var record encryptedIdentity
	if err := db.QueryRow(ctx, query+lock, propertyID.String(), guestID.String()).Scan(
		&record.IdentityCiphertext,
		&record.IdentityKeyID,
		&record.DocumentCiphertext,
		&record.DocumentKeyID,
		&record.DocumentType,
		&record.DocumentSize,
		&record.DocumentUploadedAt,
		&record.RetentionExpiresAt,
		&record.CreatedAt,
		&record.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIdentityNotFound
		}
		return nil, fmt.Errorf("load encrypted guest identity: %w", err)
	}
	record.PropertyID = propertyID
	record.GuestID = guestID
	return &record, nil
}

func (r *PostgresIdentityRepository) ListIdentityRecordsForKeyRotation(
	ctx context.Context,
	db database.Querier,
	activeKeyID string,
	limit int,
) ([]IdentityRetentionRecord, error) {
	rows, err := db.Query(ctx, `
		SELECT property_id, guest_id
		FROM guest_identities
		WHERE identity_key_id <> $1
		   OR (document_key_id IS NOT NULL AND document_key_id <> $1)
		ORDER BY property_id, guest_id
		LIMIT $2
	`, activeKeyID, limit)
	if err != nil {
		return nil, fmt.Errorf("list guest identities for key rotation: %w", err)
	}
	defer rows.Close()
	records := make([]IdentityRetentionRecord, 0, limit)
	for rows.Next() {
		var propertyID, guestID string
		if err := rows.Scan(&propertyID, &guestID); err != nil {
			return nil, fmt.Errorf("scan guest identity for key rotation: %w", err)
		}
		parsedProperty, err := identifiers.Parse(propertyID)
		if err != nil {
			return nil, fmt.Errorf("parse guest identity property ID for key rotation: %w", err)
		}
		parsedGuest, err := identifiers.Parse(guestID)
		if err != nil {
			return nil, fmt.Errorf("parse guest identity ID for key rotation: %w", err)
		}
		records = append(records, IdentityRetentionRecord{PropertyID: parsedProperty, GuestID: parsedGuest})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate guest identities for key rotation: %w", err)
	}
	return records, nil
}

func (r *PostgresIdentityRepository) UpdateIdentityEncryption(
	ctx context.Context,
	db database.Querier,
	record *encryptedIdentity,
) error {
	result, err := db.Exec(ctx, `
		UPDATE guest_identities
		SET identity_ciphertext = $3,
			identity_key_id = $4,
			document_ciphertext = $5,
			document_key_id = $6,
			updated_at = $7
		WHERE property_id = $1 AND guest_id = $2
	`, record.PropertyID.String(), record.GuestID.String(),
		record.IdentityCiphertext, record.IdentityKeyID,
		record.DocumentCiphertext, record.DocumentKeyID, record.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update guest identity encryption: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrIdentityNotFound
	}
	return nil
}

func (r *PostgresIdentityRepository) GetRetentionReport(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	now time.Time,
) (RetentionReport, error) {
	var report RetentionReport
	err := db.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE retention_expires_at <= $2),
			COUNT(*) FILTER (
				WHERE retention_expires_at > $2
				  AND retention_expires_at <= $3
			),
			COUNT(*)
		FROM guest_identities
		WHERE property_id = $1
	`, propertyID.String(), now.UTC(), now.UTC().Add(30*24*time.Hour)).Scan(
		&report.ExpiredCount,
		&report.ExpiringWithin30DaysCount,
		&report.StoredCount,
	)
	if err != nil {
		return RetentionReport{}, fmt.Errorf("load guest identity retention report: %w", err)
	}
	report.GeneratedAt = now.UTC()
	return report, nil
}

func (r *PostgresIdentityRepository) UpsertIdentity(
	ctx context.Context,
	db database.Querier,
	record *encryptedIdentity,
) error {
	const query = `
		INSERT INTO guest_identities (
			property_id, guest_id, identity_ciphertext, identity_key_id,
			retention_expires_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (property_id, guest_id) DO UPDATE SET
			identity_ciphertext = EXCLUDED.identity_ciphertext,
			identity_key_id = EXCLUDED.identity_key_id,
			retention_expires_at = EXCLUDED.retention_expires_at,
			updated_at = EXCLUDED.updated_at
	`
	if _, err := db.Exec(ctx, query,
		record.PropertyID.String(),
		record.GuestID.String(),
		record.IdentityCiphertext,
		record.IdentityKeyID,
		record.RetentionExpiresAt,
		record.CreatedAt,
		record.UpdatedAt,
	); err != nil {
		return fmt.Errorf("save encrypted guest identity: %w", err)
	}
	return nil
}

func (r *PostgresIdentityRepository) UpsertIdentityDocument(
	ctx context.Context,
	db database.Querier,
	record *encryptedIdentity,
) error {
	const query = `
		UPDATE guest_identities
		SET document_ciphertext = $3,
			document_key_id = $4,
			document_content_type = $5,
			document_size_bytes = $6,
			document_uploaded_at = $7,
			retention_expires_at = $8,
			updated_at = $9
		WHERE property_id = $1 AND guest_id = $2
	`
	result, err := db.Exec(ctx, query,
		record.PropertyID.String(),
		record.GuestID.String(),
		record.DocumentCiphertext,
		record.DocumentKeyID,
		record.DocumentType,
		record.DocumentSize,
		record.DocumentUploadedAt,
		record.RetentionExpiresAt,
		record.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("save encrypted guest identity document: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrIdentityNotFound
	}
	return nil
}

func (r *PostgresIdentityRepository) DeleteIdentity(
	ctx context.Context,
	db database.Querier,
	propertyID,
	guestID identifiers.ID,
) error {
	result, err := db.Exec(ctx,
		`DELETE FROM guest_identities WHERE property_id = $1 AND guest_id = $2`,
		propertyID.String(),
		guestID.String(),
	)
	if err != nil {
		return fmt.Errorf("delete guest identity: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrIdentityNotFound
	}
	return nil
}

func (r *PostgresIdentityRepository) ListExpiredIdentities(
	ctx context.Context,
	db database.Querier,
	before time.Time,
	limit int,
) ([]IdentityRetentionRecord, error) {
	rows, err := db.Query(ctx, `
		SELECT property_id, guest_id
		FROM guest_identities
		WHERE retention_expires_at <= $1
		ORDER BY retention_expires_at, property_id, guest_id
		LIMIT $2
	`, before.UTC(), limit)
	if err != nil {
		return nil, fmt.Errorf("list expired guest identities: %w", err)
	}
	defer rows.Close()
	records := make([]IdentityRetentionRecord, 0, limit)
	for rows.Next() {
		var propertyID, guestID string
		if err := rows.Scan(&propertyID, &guestID); err != nil {
			return nil, fmt.Errorf("scan expired guest identity: %w", err)
		}
		parsedProperty, err := identifiers.Parse(propertyID)
		if err != nil {
			return nil, fmt.Errorf("parse expired identity property ID: %w", err)
		}
		parsedGuest, err := identifiers.Parse(guestID)
		if err != nil {
			return nil, fmt.Errorf("parse expired identity guest ID: %w", err)
		}
		records = append(records, IdentityRetentionRecord{
			PropertyID: parsedProperty,
			GuestID:    parsedGuest,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate expired guest identities: %w", err)
	}
	return records, nil
}

func (r *PostgresIdentityRepository) DeleteExpiredIdentity(
	ctx context.Context,
	db database.Querier,
	propertyID,
	guestID identifiers.ID,
	before time.Time,
) (bool, error) {
	result, err := db.Exec(ctx, `
		DELETE FROM guest_identities
		WHERE property_id = $1
		  AND guest_id = $2
		  AND retention_expires_at <= $3
	`, propertyID.String(), guestID.String(), before.UTC())
	if err != nil {
		return false, fmt.Errorf("purge expired guest identity: %w", err)
	}
	return result.RowsAffected() > 0, nil
}
