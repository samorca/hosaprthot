package staffprofiles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/users"
)

const (
	MaxPhotoBytes    = 5 << 20
	MaxDocumentBytes = 10 << 20
)

type Keyring interface {
	ActiveKeyID() string
	Encrypt([]byte, []byte) ([]byte, string, error)
	Decrypt(string, []byte, []byte) ([]byte, error)
}

type Repository interface {
	HasOrganizationStaff(context.Context, database.Querier, identifiers.ID, identifiers.ID) (bool, error)
	GetProfile(context.Context, database.Querier, identifiers.ID, identifiers.ID) (*StaffProfile, error)
	UpsertProfile(context.Context, database.Querier, *StaffProfile) error
	EnsureProfile(context.Context, database.Querier, identifiers.ID, identifiers.ID, time.Time) error
	SaveSensitive(context.Context, database.Querier, identifiers.ID, identifiers.ID, []byte, string, time.Time) error
	GetSensitive(context.Context, database.Querier, identifiers.ID, identifiers.ID) ([]byte, string, error)
	SavePhoto(context.Context, database.Querier, *StaffProfile) error
	GetPhoto(context.Context, database.Querier, identifiers.ID, identifiers.ID) (*StaffPhoto, error)
	DeletePhoto(context.Context, database.Querier, identifiers.ID, identifiers.ID) error
	ListDocuments(context.Context, database.Querier, identifiers.ID, identifiers.ID) ([]StaffDocument, error)
	CreateDocument(context.Context, database.Querier, *StaffDocument) error
	GetDocument(context.Context, database.Querier, identifiers.ID, identifiers.ID, identifiers.ID) (*StaffDocument, error)
	DeleteDocument(context.Context, database.Querier, identifiers.ID, identifiers.ID, identifiers.ID) error
	ListAssignments(context.Context, database.Querier, identifiers.ID, identifiers.ID) ([]StaffAssignment, error)
	ListDirectory(context.Context, database.Querier, identifiers.ID, pagination.Params) ([]DirectoryEntry, pagination.Meta, error)
	ListActivity(context.Context, database.Querier, identifiers.ID, identifiers.ID, pagination.Params) ([]ActivityEntry, pagination.Meta, error)
	ListKeyRotationCandidates(context.Context, database.Querier, string, int) ([]KeyRotationCandidate, error)
	GetProfileCryptoForUpdate(context.Context, database.Querier, identifiers.ID, identifiers.ID) (*ProfileCryptoRecord, error)
	UpdateProfileCrypto(context.Context, database.Querier, *ProfileCryptoRecord) error
	ListDocumentCryptoForUpdate(context.Context, database.Querier, identifiers.ID, identifiers.ID, string) ([]DocumentCryptoRecord, error)
	UpdateDocumentCrypto(context.Context, database.Querier, *DocumentCryptoRecord) error
}

type StaffProfile struct {
	OrganizationID   identifiers.ID    `json:"organization_id"`
	UserID           identifiers.ID    `json:"user_id"`
	Email            string            `json:"email"`
	FirstName        string            `json:"first_name"`
	LastName         string            `json:"last_name"`
	Phone            *string           `json:"phone,omitempty"`
	EmployeeNumber   string            `json:"employee_number,omitempty"`
	JobTitle         string            `json:"job_title,omitempty"`
	Department       string            `json:"department,omitempty"`
	EmploymentType   string            `json:"employment_type,omitempty"`
	EmploymentStatus string            `json:"employment_status"`
	HiredOn          *string           `json:"hired_on,omitempty"`
	Photo            *PhotoMetadata    `json:"photo,omitempty"`
	Assignments      []StaffAssignment `json:"assignments"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
	photoCiphertext  []byte
	photoKeyID       string
}

type StaffAssignment struct {
	Scope        string          `json:"scope"`
	PropertyID   *identifiers.ID `json:"property_id,omitempty"`
	PropertyName string          `json:"property_name"`
	Role         string          `json:"role"`
}

type ProfileInput struct {
	EmployeeNumber   string     `json:"employee_number"`
	JobTitle         string     `json:"job_title"`
	Department       string     `json:"department"`
	EmploymentType   string     `json:"employment_type"`
	EmploymentStatus string     `json:"employment_status"`
	HiredOn          *time.Time `json:"hired_on"`
}

type EmergencyContact struct {
	Name         string `json:"name"`
	Relationship string `json:"relationship"`
	Phone        string `json:"phone"`
	Email        string `json:"email"`
}

type GovernmentIdentity struct {
	DocumentType string     `json:"document_type"`
	Number       string     `json:"number"`
	CountryCode  string     `json:"country_code"`
	ExpiresOn    *time.Time `json:"expires_on,omitempty"`
}

type SensitiveProfile struct {
	HomeAddress      string             `json:"home_address"`
	EmergencyContact EmergencyContact   `json:"emergency_contact"`
	GovernmentID     GovernmentIdentity `json:"government_id"`
}

type PhotoMetadata struct {
	ContentType string    `json:"content_type"`
	SizeBytes   int       `json:"size_bytes"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type StaffPhoto struct {
	Content     []byte
	ContentType string
	ciphertext  []byte
	keyID       string
}

type StaffDocument struct {
	ID             identifiers.ID `json:"id"`
	OrganizationID identifiers.ID `json:"organization_id"`
	UserID         identifiers.ID `json:"user_id"`
	DocumentType   string         `json:"document_type"`
	FileName       string         `json:"file_name"`
	ContentType    string         `json:"content_type"`
	SizeBytes      int            `json:"size_bytes"`
	UploadedBy     identifiers.ID `json:"uploaded_by,omitempty"`
	ExpiresOn      *time.Time     `json:"expires_on,omitempty"`
	UploadedAt     time.Time      `json:"uploaded_at"`
	Ciphertext     []byte         `json:"-"`
	KeyID          string         `json:"-"`
}

type DirectoryEntry struct {
	UserID         identifiers.ID `json:"user_id"`
	FirstName      string         `json:"first_name"`
	LastName       string         `json:"last_name"`
	Email          string         `json:"email"`
	Phone          *string        `json:"phone,omitempty"`
	JobTitle       string         `json:"job_title,omitempty"`
	Department     string         `json:"department,omitempty"`
	PhotoAvailable bool           `json:"photo_available"`
}

type ActivityEntry struct {
	ID           identifiers.ID  `json:"id"`
	PropertyID   *identifiers.ID `json:"property_id,omitempty"`
	ActorID      string          `json:"actor_id"`
	Action       string          `json:"action"`
	ResourceType string          `json:"resource_type"`
	ResourceID   *string         `json:"resource_id,omitempty"`
	Outcome      string          `json:"outcome"`
	OccurredAt   time.Time       `json:"occurred_at"`
}

type Service struct {
	repository Repository
	db         database.Querier
	users      *users.Service
	keyring    Keyring
	clock      func() time.Time
	generateID func() (identifiers.ID, error)
}

type ServiceConfig struct {
	Repository  Repository
	Database    database.Querier
	Users       *users.Service
	Keyring     Keyring
	Clock       func() time.Time
	IDGenerator func() (identifiers.ID, error)
}

func NewService(cfg ServiceConfig) (*Service, error) {
	if cfg.Repository == nil || cfg.Database == nil || cfg.Users == nil {
		return nil, errors.New("staff profile repository, database, and users service are required")
	}
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	if cfg.IDGenerator == nil {
		cfg.IDGenerator = identifiers.New
	}
	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,
		users:      cfg.Users,
		keyring:    cfg.Keyring,
		clock:      cfg.Clock,
		generateID: cfg.IDGenerator,
	}, nil
}

func (s *Service) List(
	ctx context.Context,
	organizationID identifiers.ID,
	page pagination.Params,
) ([]DirectoryEntry, pagination.Meta, error) {
	if err := s.validateOrganizationID(organizationID); err != nil {
		return nil, pagination.Meta{}, err
	}
	return s.repository.ListDirectory(ctx, s.db, organizationID, page)
}

func (s *Service) ListActivity(
	ctx context.Context,
	organizationID,
	userID identifiers.ID,
	page pagination.Params,
) ([]ActivityEntry, pagination.Meta, error) {
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return nil, pagination.Meta{}, err
	}
	return s.repository.ListActivity(ctx, s.db, organizationID, userID, page)
}

func (s *Service) Get(
	ctx context.Context,
	organizationID,
	userID identifiers.ID,
) (*StaffProfile, error) {
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return nil, err
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	record, err := s.repository.GetProfile(ctx, s.db, organizationID, userID)
	if errors.Is(err, ErrProfileNotFound) {
		now := s.clock().UTC()
		record = &StaffProfile{
			OrganizationID:   organizationID,
			UserID:           userID,
			Email:            user.Email,
			FirstName:        user.FirstName,
			LastName:         user.LastName,
			Phone:            user.Phone,
			EmploymentStatus: "ACTIVE",
			CreatedAt:        now,
			UpdatedAt:        now,
		}
	} else if err != nil {
		return nil, err
	}
	assignments, err := s.repository.ListAssignments(ctx, s.db, organizationID, userID)
	if err != nil {
		return nil, err
	}
	record.Assignments = assignments
	record.Email = user.Email
	record.FirstName = user.FirstName
	record.LastName = user.LastName
	record.Phone = user.Phone
	return record, nil
}

func (s *Service) Save(
	ctx context.Context,
	organizationID,
	userID identifiers.ID,
	input ProfileInput,
) (*StaffProfile, error) {
	current, err := s.Get(ctx, organizationID, userID)
	if err != nil {
		return nil, err
	}
	input.EmployeeNumber = strings.TrimSpace(input.EmployeeNumber)
	input.JobTitle = strings.TrimSpace(input.JobTitle)
	input.Department = strings.TrimSpace(input.Department)
	input.EmploymentType = strings.TrimSpace(input.EmploymentType)
	input.EmploymentStatus = strings.ToUpper(strings.TrimSpace(input.EmploymentStatus))
	if input.EmploymentStatus == "" {
		input.EmploymentStatus = "ACTIVE"
	}
	if len(input.EmployeeNumber) > 100 || len(input.JobTitle) > 160 ||
		len(input.Department) > 120 || len(input.EmploymentType) > 40 {
		return nil, apperrors.InvalidArgument("staff profile field exceeds its maximum length")
	}
	if input.EmploymentStatus != "ACTIVE" && input.EmploymentStatus != "ON_LEAVE" &&
		input.EmploymentStatus != "ENDED" {
		return nil, apperrors.InvalidArgument("employment status must be ACTIVE, ON_LEAVE, or ENDED")
	}
	now := s.clock().UTC()
	var hiredOn *string
	if input.HiredOn != nil && !input.HiredOn.IsZero() {
		value := input.HiredOn.UTC().Format("2006-01-02")
		hiredOn = &value
	}
	record := &StaffProfile{
		OrganizationID:   organizationID,
		UserID:           userID,
		EmployeeNumber:   input.EmployeeNumber,
		JobTitle:         input.JobTitle,
		Department:       input.Department,
		EmploymentType:   input.EmploymentType,
		EmploymentStatus: input.EmploymentStatus,
		HiredOn:          hiredOn,
		CreatedAt:        current.CreatedAt,
		UpdatedAt:        now,
	}
	if err := s.repository.UpsertProfile(ctx, s.db, record); err != nil {
		return nil, err
	}
	return s.Get(ctx, organizationID, userID)
}

func (s *Service) GetSensitive(
	ctx context.Context,
	organizationID,
	userID identifiers.ID,
) (SensitiveProfile, error) {
	if err := s.requireKeyring(); err != nil {
		return SensitiveProfile{}, err
	}
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return SensitiveProfile{}, err
	}
	ciphertext, keyID, err := s.repository.GetSensitive(ctx, s.db, organizationID, userID)
	if errors.Is(err, ErrSensitiveNotFound) {
		return SensitiveProfile{}, nil
	}
	if err != nil {
		return SensitiveProfile{}, err
	}
	plaintext, err := s.keyring.Decrypt(keyID, ciphertext, staffAAD(organizationID, userID, "sensitive"))
	if err != nil {
		return SensitiveProfile{}, err
	}
	var result SensitiveProfile
	if err := json.Unmarshal(plaintext, &result); err != nil {
		return SensitiveProfile{}, fmt.Errorf("decode encrypted staff profile: %w", err)
	}
	return result, nil
}

func (s *Service) SaveSensitive(
	ctx context.Context,
	organizationID,
	userID identifiers.ID,
	input SensitiveProfile,
) error {
	if err := s.requireKeyring(); err != nil {
		return err
	}
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return err
	}
	input.HomeAddress = strings.TrimSpace(input.HomeAddress)
	input.EmergencyContact.Name = strings.TrimSpace(input.EmergencyContact.Name)
	input.EmergencyContact.Relationship = strings.TrimSpace(input.EmergencyContact.Relationship)
	input.EmergencyContact.Phone = strings.TrimSpace(input.EmergencyContact.Phone)
	input.EmergencyContact.Email = strings.ToLower(strings.TrimSpace(input.EmergencyContact.Email))
	input.GovernmentID.DocumentType = strings.ToUpper(strings.TrimSpace(input.GovernmentID.DocumentType))
	input.GovernmentID.Number = strings.ToUpper(strings.TrimSpace(input.GovernmentID.Number))
	input.GovernmentID.CountryCode = strings.ToUpper(strings.TrimSpace(input.GovernmentID.CountryCode))
	if len(input.HomeAddress) > 1000 || len(input.EmergencyContact.Name) > 160 ||
		len(input.EmergencyContact.Relationship) > 80 || len(input.EmergencyContact.Phone) > 64 ||
		len(input.EmergencyContact.Email) > 320 || len(input.GovernmentID.Number) > 100 ||
		len(input.GovernmentID.CountryCode) > 2 {
		return apperrors.InvalidArgument("sensitive staff profile field exceeds its maximum length")
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("encode sensitive staff profile: %w", err)
	}
	ciphertext, keyID, err := s.keyring.Encrypt(encoded, staffAAD(organizationID, userID, "sensitive"))
	if err != nil {
		return err
	}
	if err := s.ensureProfileRow(ctx, organizationID, userID); err != nil {
		return err
	}
	return s.repository.SaveSensitive(ctx, s.db, organizationID, userID, ciphertext, keyID, s.clock().UTC())
}

func (s *Service) UploadPhoto(
	ctx context.Context,
	organizationID,
	userID identifiers.ID,
	content []byte,
	providedType string,
) (PhotoMetadata, error) {
	if err := s.requireKeyring(); err != nil {
		return PhotoMetadata{}, err
	}
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return PhotoMetadata{}, err
	}
	if len(content) == 0 || len(content) > MaxPhotoBytes {
		return PhotoMetadata{}, apperrors.InvalidArgument("staff photo must be between 1 byte and 5 MiB")
	}
	contentType := http.DetectContentType(content)
	if !allowedPhotoType(contentType) || providedType != "" && contentType != providedType {
		return PhotoMetadata{}, apperrors.InvalidArgument("staff photo must be a JPEG, PNG, or WebP image")
	}
	ciphertext, keyID, err := s.keyring.Encrypt(content, staffAAD(organizationID, userID, "photo"))
	if err != nil {
		return PhotoMetadata{}, err
	}
	if err := s.ensureProfileRow(ctx, organizationID, userID); err != nil {
		return PhotoMetadata{}, err
	}
	now := s.clock().UTC()
	if err := s.repository.SavePhoto(ctx, s.db, &StaffProfile{
		OrganizationID:  organizationID,
		UserID:          userID,
		Photo:           &PhotoMetadata{ContentType: contentType, SizeBytes: len(content), UpdatedAt: now},
		photoCiphertext: ciphertext,
		photoKeyID:      keyID,
	}); err != nil {
		return PhotoMetadata{}, err
	}
	return PhotoMetadata{ContentType: contentType, SizeBytes: len(content), UpdatedAt: now}, nil
}

func (s *Service) GetPhoto(
	ctx context.Context,
	organizationID,
	userID identifiers.ID,
) (*StaffPhoto, error) {
	if err := s.requireKeyring(); err != nil {
		return nil, err
	}
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return nil, err
	}
	record, err := s.repository.GetPhoto(ctx, s.db, organizationID, userID)
	if err != nil {
		if errors.Is(err, ErrPhotoNotFound) {
			return nil, apperrors.NotFound("staff profile photo", userID.String())
		}
		return nil, err
	}
	content, err := s.keyring.Decrypt(record.keyID, record.ciphertext, staffAAD(organizationID, userID, "photo"))
	if err != nil {
		return nil, err
	}
	return &StaffPhoto{Content: content, ContentType: record.ContentType}, nil
}

func (s *Service) DeletePhoto(ctx context.Context, organizationID, userID identifiers.ID) error {
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return err
	}
	err := s.repository.DeletePhoto(ctx, s.db, organizationID, userID)
	if errors.Is(err, ErrPhotoNotFound) {
		return apperrors.NotFound("staff profile photo", userID.String())
	}
	return err
}

func (s *Service) ListDocuments(ctx context.Context, organizationID, userID identifiers.ID) ([]StaffDocument, error) {
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return nil, err
	}
	return s.repository.ListDocuments(ctx, s.db, organizationID, userID)
}

func (s *Service) UploadDocument(
	ctx context.Context,
	organizationID,
	userID,
	uploaderID identifiers.ID,
	documentType,
	fileName,
	contentType string,
	content []byte,
	expiresOn *time.Time,
) (*StaffDocument, error) {
	if err := s.requireKeyring(); err != nil {
		return nil, err
	}
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return nil, err
	}
	documentType = strings.ToUpper(strings.TrimSpace(documentType))
	if documentType != "IDENTITY" && documentType != "CONTRACT" &&
		documentType != "CERTIFICATION" && documentType != "OTHER" {
		return nil, apperrors.InvalidArgument("document type must be IDENTITY, CONTRACT, CERTIFICATION, or OTHER")
	}
	fileName = filepath.Base(strings.TrimSpace(fileName))
	if fileName == "" || len(fileName) > 255 {
		return nil, apperrors.InvalidArgument("document filename is required and must be 255 characters or fewer")
	}
	if len(content) == 0 || len(content) > MaxDocumentBytes {
		return nil, apperrors.InvalidArgument("staff document must be between 1 byte and 10 MiB")
	}
	detectedType := http.DetectContentType(content)
	if !allowedDocumentType(detectedType) || contentType != "" && detectedType != contentType {
		return nil, apperrors.InvalidArgument("staff document must be a PDF, JPEG, or PNG with matching content type")
	}
	ciphertext, keyID, err := s.keyring.Encrypt(content, staffAAD(organizationID, userID, "document"))
	if err != nil {
		return nil, err
	}
	if err := s.ensureProfileRow(ctx, organizationID, userID); err != nil {
		return nil, err
	}
	id, err := s.generateID()
	if err != nil {
		return nil, fmt.Errorf("generate staff document ID: %w", err)
	}
	record := &StaffDocument{
		ID:             id,
		OrganizationID: organizationID,
		UserID:         userID,
		DocumentType:   documentType,
		FileName:       fileName,
		ContentType:    detectedType,
		SizeBytes:      len(content),
		UploadedBy:     uploaderID,
		ExpiresOn:      expiresOn,
		UploadedAt:     s.clock().UTC(),
		Ciphertext:     ciphertext,
		KeyID:          keyID,
	}
	if err := s.repository.CreateDocument(ctx, s.db, record); err != nil {
		return nil, err
	}
	return record, nil
}

func (s *Service) GetDocument(
	ctx context.Context,
	organizationID,
	userID,
	documentID identifiers.ID,
) (*StaffPhoto, *StaffDocument, error) {
	if err := s.requireKeyring(); err != nil {
		return nil, nil, err
	}
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return nil, nil, err
	}
	record, err := s.repository.GetDocument(ctx, s.db, organizationID, userID, documentID)
	if err != nil {
		if errors.Is(err, ErrDocumentNotFound) {
			return nil, nil, apperrors.NotFound("staff profile document", documentID.String())
		}
		return nil, nil, err
	}
	content, err := s.keyring.Decrypt(record.KeyID, record.Ciphertext, staffAAD(organizationID, userID, "document"))
	if err != nil {
		return nil, nil, err
	}
	return &StaffPhoto{Content: content, ContentType: record.ContentType}, record, nil
}

func (s *Service) DeleteDocument(ctx context.Context, organizationID, userID, documentID identifiers.ID) error {
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return err
	}
	err := s.repository.DeleteDocument(ctx, s.db, organizationID, userID, documentID)
	if errors.Is(err, ErrDocumentNotFound) {
		return apperrors.NotFound("staff profile document", documentID.String())
	}
	return err
}

func (s *Service) ensureProfileRow(ctx context.Context, organizationID, userID identifiers.ID) error {
	if err := s.requireOrganizationStaff(ctx, organizationID, userID); err != nil {
		return err
	}
	now := s.clock().UTC()
	return s.repository.EnsureProfile(ctx, s.db, organizationID, userID, now)
}

func (s *Service) requireOrganizationStaff(ctx context.Context, organizationID, userID identifiers.ID) error {
	if err := s.validateOrganizationID(organizationID); err != nil {
		return err
	}
	if userID.IsZero() {
		return apperrors.InvalidArgument("staff user ID is required")
	}
	found, err := s.repository.HasOrganizationStaff(ctx, s.db, organizationID, userID)
	if err != nil {
		return err
	}
	if !found {
		return apperrors.NotFound("staff profile", userID.String())
	}
	return nil
}

func (s *Service) validateOrganizationID(id identifiers.ID) error {
	if id.IsZero() {
		return apperrors.InvalidArgument("organization ID is required")
	}
	return nil
}

func (s *Service) requireKeyring() error {
	if s.keyring == nil || strings.TrimSpace(s.keyring.ActiveKeyID()) == "" {
		return apperrors.Unavailable("staff sensitive-data encryption key is not configured")
	}
	return nil
}

func staffAAD(organizationID, userID identifiers.ID, purpose string) []byte {
	return []byte("gcirh:staff-profile:v1:" + organizationID.String() + ":" + userID.String() + ":" + purpose)
}

func allowedPhotoType(value string) bool {
	return value == "image/jpeg" || value == "image/png" || value == "image/webp"
}

func allowedDocumentType(value string) bool {
	return value == "application/pdf" || value == "image/jpeg" || value == "image/png"
}

var ErrProfileNotFound = errors.New("staff profile not found")
var ErrSensitiveNotFound = errors.New("staff sensitive profile not found")
var ErrPhotoNotFound = errors.New("staff profile photo not found")
var ErrDocumentNotFound = errors.New("staff profile document not found")

// encrypted fields are persisted by the PostgreSQL repository, never exposed in JSON.
type profileEncryptedFields struct {
	photoCiphertext []byte
	photoKeyID      string
}
