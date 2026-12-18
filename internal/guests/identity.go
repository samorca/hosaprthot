package guests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const MaxIdentityDocumentBytes = 10 << 20

var passportNumberPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 -]{3,19}$`)

type GuestIdentity struct {
	GuestID            identifiers.ID            `json:"guest_id"`
	PropertyID         identifiers.ID            `json:"property_id"`
	PassportNumber     string                    `json:"passport_number"`
	PassportCountry    string                    `json:"passport_country"`
	PassportExpiryDate string                    `json:"passport_expiry_date"`
	Document           *IdentityDocumentMetadata `json:"document,omitempty"`
	RetentionExpiresAt time.Time                 `json:"retention_expires_at"`
	CreatedAt          time.Time                 `json:"created_at"`
	UpdatedAt          time.Time                 `json:"updated_at"`
}

type IdentityDocumentMetadata struct {
	ContentType string    `json:"content_type"`
	SizeBytes   int       `json:"size_bytes"`
	UploadedAt  time.Time `json:"uploaded_at"`
}

type IdentityDocument struct {
	Content     []byte
	ContentType string
}

type IdentityInput struct {
	PassportNumber     string
	PassportCountry    string
	PassportExpiryDate time.Time
}

type encryptedIdentity struct {
	PropertyID         identifiers.ID
	GuestID            identifiers.ID
	IdentityCiphertext []byte
	IdentityKeyID      string
	DocumentCiphertext []byte
	DocumentKeyID      *string
	DocumentType       *string
	DocumentSize       int
	DocumentUploadedAt *time.Time
	RetentionExpiresAt time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type IdentityRepository interface {
	GetIdentity(context.Context, database.Querier, identifiers.ID, identifiers.ID) (*encryptedIdentity, error)
	GetIdentityForUpdate(context.Context, database.Querier, identifiers.ID, identifiers.ID) (*encryptedIdentity, error)
	UpsertIdentity(context.Context, database.Querier, *encryptedIdentity) error
	UpsertIdentityDocument(context.Context, database.Querier, *encryptedIdentity) error
	ListIdentityRecordsForKeyRotation(context.Context, database.Querier, string, int) ([]IdentityRetentionRecord, error)
	UpdateIdentityEncryption(context.Context, database.Querier, *encryptedIdentity) error
	DeleteIdentity(context.Context, database.Querier, identifiers.ID, identifiers.ID) error
	ListExpiredIdentities(context.Context, database.Querier, time.Time, int) ([]IdentityRetentionRecord, error)
	DeleteExpiredIdentity(context.Context, database.Querier, identifiers.ID, identifiers.ID, time.Time) (bool, error)
	GetRetentionReport(context.Context, database.Querier, identifiers.ID, time.Time) (RetentionReport, error)
}

type RetentionReport struct {
	GeneratedAt               time.Time `json:"generated_at"`
	StoredCount               int64     `json:"stored_count"`
	ExpiredCount              int64     `json:"expired_count"`
	ExpiringWithin30DaysCount int64     `json:"expiring_within_30_days_count"`
}

type IdentityRetentionRecord struct {
	PropertyID identifiers.ID
	GuestID    identifiers.ID
}

type IdentityService struct {
	repository IdentityRepository
	guests     *Service
	db         database.Querier
	keyring    *IdentityKeyring
	clock      func() time.Time
	retention  time.Duration
}

type IdentityServiceConfig struct {
	Repository IdentityRepository
	Guests     *Service
	Database   database.Querier
	Keyring    *IdentityKeyring
	Clock      func() time.Time
	Retention  time.Duration
}

func NewIdentityService(cfg IdentityServiceConfig) (*IdentityService, error) {
	if cfg.Repository == nil || cfg.Guests == nil || cfg.Database == nil || cfg.Keyring == nil {
		return nil, errors.New("guest identity dependencies must be configured")
	}
	if cfg.Retention < 24*time.Hour || cfg.Retention > 10*365*24*time.Hour {
		return nil, errors.New("guest identity retention must be between 24 hours and 10 years")
	}
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	return &IdentityService{
		repository: cfg.Repository,
		guests:     cfg.Guests,
		db:         cfg.Database,
		keyring:    cfg.Keyring,
		clock:      cfg.Clock,
		retention:  cfg.Retention,
	}, nil
}

func (s *IdentityService) Get(
	ctx context.Context,
	propertyID,
	guestID identifiers.ID,
) (*GuestIdentity, error) {
	if _, err := s.getGuest(ctx, propertyID, guestID); err != nil {
		return nil, err
	}
	record, err := s.repository.GetIdentity(ctx, s.db, propertyID, guestID)
	if err != nil {
		return nil, err
	}
	return s.decryptRecord(record)
}

func (s *IdentityService) Save(
	ctx context.Context,
	propertyID,
	guestID identifiers.ID,
	input IdentityInput,
) (*GuestIdentity, error) {
	input.PassportNumber = strings.ToUpper(strings.TrimSpace(input.PassportNumber))
	input.PassportCountry = strings.ToUpper(strings.TrimSpace(input.PassportCountry))
	input.PassportExpiryDate = dateOnly(input.PassportExpiryDate)
	if !passportNumberPattern.MatchString(input.PassportNumber) {
		return nil, errors.New("passport number must contain 4 to 20 letters, digits, spaces, or hyphens")
	}
	if len(input.PassportCountry) != 2 ||
		input.PassportCountry[0] < 'A' || input.PassportCountry[0] > 'Z' ||
		input.PassportCountry[1] < 'A' || input.PassportCountry[1] > 'Z' {
		return nil, errors.New("passport country must be a two-letter ISO country code")
	}
	if input.PassportExpiryDate.IsZero() {
		return nil, errors.New("passport expiry date is required")
	}
	if _, err := s.getGuest(ctx, propertyID, guestID); err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode guest identity: %w", err)
	}
	ciphertext, keyID, err := s.keyring.Encrypt(encoded, identityAAD(propertyID, guestID, "identity"))
	if err != nil {
		return nil, err
	}
	now := s.clock().UTC()
	record := &encryptedIdentity{
		PropertyID:         propertyID,
		GuestID:            guestID,
		IdentityCiphertext: ciphertext,
		IdentityKeyID:      keyID,
		RetentionExpiresAt: now.Add(s.retention),
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if existing, getErr := s.repository.GetIdentity(ctx, s.db, propertyID, guestID); getErr == nil {
		record.CreatedAt = existing.CreatedAt
		record.DocumentCiphertext = existing.DocumentCiphertext
		record.DocumentKeyID = existing.DocumentKeyID
		record.DocumentType = existing.DocumentType
		record.DocumentSize = existing.DocumentSize
		record.DocumentUploadedAt = existing.DocumentUploadedAt
	} else if !errors.Is(getErr, ErrIdentityNotFound) {
		return nil, getErr
	}
	if err := s.repository.UpsertIdentity(ctx, s.db, record); err != nil {
		return nil, err
	}
	return s.decryptRecord(record)
}

func (s *IdentityService) UploadDocument(
	ctx context.Context,
	propertyID,
	guestID identifiers.ID,
	document IdentityDocument,
) (*IdentityDocumentMetadata, error) {
	if len(document.Content) == 0 || len(document.Content) > MaxIdentityDocumentBytes {
		return nil, errors.New("identity document must be between 1 byte and 10 MiB")
	}
	contentType := http.DetectContentType(document.Content)
	if !allowedIdentityDocumentType(contentType) ||
		document.ContentType != "" && contentType != document.ContentType {
		return nil, errors.New("identity document must be a PDF, JPEG, or PNG with a matching content type")
	}
	if _, err := s.getGuest(ctx, propertyID, guestID); err != nil {
		return nil, err
	}
	record, err := s.repository.GetIdentity(ctx, s.db, propertyID, guestID)
	if err != nil {
		return nil, err
	}
	ciphertext, keyID, err := s.keyring.Encrypt(
		document.Content,
		identityAAD(propertyID, guestID, "document"),
	)
	if err != nil {
		return nil, err
	}
	now := s.clock().UTC()
	record.DocumentCiphertext = ciphertext
	record.DocumentKeyID = &keyID
	record.DocumentType = &contentType
	record.DocumentSize = len(document.Content)
	record.DocumentUploadedAt = &now
	record.RetentionExpiresAt = now.Add(s.retention)
	record.UpdatedAt = now
	if err := s.repository.UpsertIdentityDocument(ctx, s.db, record); err != nil {
		return nil, err
	}
	return &IdentityDocumentMetadata{
		ContentType: contentType,
		SizeBytes:   len(document.Content),
		UploadedAt:  now,
	}, nil
}

func (s *IdentityService) GetDocument(
	ctx context.Context,
	propertyID,
	guestID identifiers.ID,
) (*IdentityDocument, error) {
	if _, err := s.getGuest(ctx, propertyID, guestID); err != nil {
		return nil, err
	}
	record, err := s.repository.GetIdentity(ctx, s.db, propertyID, guestID)
	if err != nil {
		return nil, err
	}
	if record.DocumentKeyID == nil || record.DocumentType == nil {
		return nil, ErrIdentityDocumentNotFound
	}
	content, err := s.keyring.Decrypt(
		*record.DocumentKeyID,
		record.DocumentCiphertext,
		identityAAD(propertyID, guestID, "document"),
	)
	if err != nil {
		return nil, err
	}
	return &IdentityDocument{
		Content:     content,
		ContentType: *record.DocumentType,
	}, nil
}

func (s *IdentityService) Delete(
	ctx context.Context,
	propertyID,
	guestID identifiers.ID,
) error {
	if _, err := s.getGuest(ctx, propertyID, guestID); err != nil {
		return err
	}
	return s.repository.DeleteIdentity(ctx, s.db, propertyID, guestID)
}

func (s *IdentityService) RetentionReport(ctx context.Context, propertyID identifiers.ID) (RetentionReport, error) {
	if propertyID.IsZero() {
		return RetentionReport{}, errors.New("property ID is required for guest identity retention report")
	}
	return s.repository.GetRetentionReport(ctx, s.db, propertyID, s.clock().UTC())
}

func (s *IdentityService) decryptRecord(record *encryptedIdentity) (*GuestIdentity, error) {
	plaintext, err := s.keyring.Decrypt(
		record.IdentityKeyID,
		record.IdentityCiphertext,
		identityAAD(record.PropertyID, record.GuestID, "identity"),
	)
	if err != nil {
		return nil, err
	}
	var input IdentityInput
	if err := json.Unmarshal(plaintext, &input); err != nil {
		return nil, fmt.Errorf("decode encrypted guest identity: %w", err)
	}
	var document *IdentityDocumentMetadata
	if record.DocumentKeyID != nil &&
		record.DocumentType != nil &&
		record.DocumentUploadedAt != nil {
		document = &IdentityDocumentMetadata{
			ContentType: *record.DocumentType,
			SizeBytes:   record.DocumentSize,
			UploadedAt:  *record.DocumentUploadedAt,
		}
	}
	return &GuestIdentity{
		GuestID:            record.GuestID,
		PropertyID:         record.PropertyID,
		PassportNumber:     input.PassportNumber,
		PassportCountry:    input.PassportCountry,
		PassportExpiryDate: input.PassportExpiryDate.Format("2006-01-02"),
		Document:           document,
		RetentionExpiresAt: record.RetentionExpiresAt,
		CreatedAt:          record.CreatedAt,
		UpdatedAt:          record.UpdatedAt,
	}, nil
}

func (s *IdentityService) getGuest(
	ctx context.Context,
	propertyID,
	guestID identifiers.ID,
) (*Guest, error) {
	guest, err := s.guests.Get(ctx, propertyID, guestID)
	if err != nil {
		return nil, err
	}
	if guest.IsDeleted() {
		return nil, ErrDeleted(guestID)
	}
	return guest, nil
}

func identityAAD(propertyID, guestID identifiers.ID, purpose string) []byte {
	return []byte("gcirh:guest-identity:v1:" + propertyID.String() + ":" + guestID.String() + ":" + purpose)
}

func allowedIdentityDocumentType(contentType string) bool {
	switch contentType {
	case "application/pdf", "image/jpeg", "image/png":
		return true
	default:
		return false
	}
}

func dateOnly(value time.Time) time.Time {
	if value.IsZero() {
		return time.Time{}
	}
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

var ErrIdentityNotFound = errors.New("guest identity record not found")
var ErrIdentityDocumentNotFound = errors.New("guest identity document not found")
