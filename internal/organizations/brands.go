package organizations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/configuration"
	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/properties"
	"github.com/samorca/gcirh/internal/reporting"
)

type BrandStandard struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

type BrandPolicies struct {
	CheckInTime     string `json:"check_in_time"`
	CheckOutTime    string `json:"check_out_time"`
	CheckIn         string `json:"check_in"`
	CheckOut        string `json:"check_out"`
	Cancellation    string `json:"cancellation"`
	MinimumGuestAge *int   `json:"minimum_guest_age,omitempty"`
}

type Brand struct {
	ID             string                 `json:"id"`
	OrganizationID string                 `json:"organization_id"`
	Name           string                 `json:"name"`
	Slug           string                 `json:"slug"`
	Description    string                 `json:"description,omitempty"`
	LogoObjectKey  string                 `json:"logo_object_key,omitempty"`
	PrimaryColor   string                 `json:"primary_color,omitempty"`
	Standards      []BrandStandard        `json:"standards"`
	Policies       BrandPolicies          `json:"policies"`
	Configuration  configuration.Settings `json:"configuration"`
	Status         string                 `json:"status"`
	PropertyCount  int64                  `json:"property_count"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type BrandInput struct {
	Name          string                 `json:"name"`
	Slug          string                 `json:"slug"`
	Description   string                 `json:"description"`
	LogoObjectKey string                 `json:"logo_object_key"`
	PrimaryColor  string                 `json:"primary_color"`
	Standards     []BrandStandard        `json:"standards"`
	Policies      BrandPolicies          `json:"policies"`
	Configuration configuration.Settings `json:"configuration"`
	Status        string                 `json:"status"`
}

type BrandReport struct {
	BrandID             string                       `json:"brand_id"`
	BrandName           string                       `json:"brand_name"`
	Period              reporting.Period             `json:"period"`
	PropertyCount       int64                        `json:"property_count"`
	ActivePropertyCount int64                        `json:"active_property_count"`
	Reservations        reporting.ReservationSummary `json:"reservations"`
	Stays               reporting.StaySummary        `json:"stays"`
	Rooms               BrandRoomSummary             `json:"rooms"`
}

type BrandRoomSummary struct {
	Total      int64 `json:"total"`
	Available  int64 `json:"available"`
	Occupied   int64 `json:"occupied"`
	Dirty      int64 `json:"dirty"`
	OutOfOrder int64 `json:"out_of_order"`
}

type BrandFinancialReport struct {
	BrandID   string                     `json:"brand_id"`
	BrandName string                     `json:"brand_name"`
	Period    reporting.Period           `json:"period"`
	Invoices  []reporting.InvoiceSummary `json:"invoices"`
}

type brandRepository interface {
	ListBrands(context.Context, database.Querier, string) ([]Brand, error)
	GetBrand(context.Context, database.Querier, string, string) (*Brand, error)
	CreateBrand(context.Context, database.Querier, string, BrandInput, string, time.Time) error
	UpdateBrand(context.Context, database.Querier, string, string, BrandInput, time.Time) error
	AssignPropertyToBrand(context.Context, database.Querier, string, string, string) error
	UnassignPropertyFromBrand(context.Context, database.Querier, string, string, string) (bool, error)
	BrandReport(context.Context, database.Querier, string, string, reporting.Period) (BrandReport, error)
	BrandFinancialReport(context.Context, database.Querier, string, string, reporting.Period) (BrandFinancialReport, error)
}

var (
	brandStandardCodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	errBrandAlreadyExists    = errors.New("brand slug already exists")
	errBrandPropertyConflict = errors.New("property already has a brand")
	errBrandNotFound         = errors.New("brand or organization property not found")
)

func (s *Service) ListBrands(ctx context.Context, organizationID string) ([]Brand, error) {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return nil, err
	}
	repository, err := s.brandRepository()
	if err != nil {
		return nil, err
	}
	items, err := repository.ListBrands(ctx, s.db, organizationID)
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation("organizations.brands.list")
	}
	return items, nil
}

func (s *Service) GetBrand(ctx context.Context, organizationID, brandID string) (*Brand, error) {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return nil, err
	}
	if _, err := identifiers.Parse(brandID); err != nil {
		return nil, apperrors.InvalidArgument("invalid brand identifier")
	}
	repository, err := s.brandRepository()
	if err != nil {
		return nil, err
	}
	item, err := repository.GetBrand(ctx, s.db, organizationID, brandID)
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation("organizations.brands.get")
	}
	if item == nil {
		return nil, apperrors.NotFound("brand", brandID)
	}
	return item, nil
}

func (s *Service) CreateBrand(ctx context.Context, organizationID string, input BrandInput) (*Brand, error) {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return nil, err
	}
	input = normalizeBrandInput(input)
	if err := validateBrandInput(input); err != nil {
		return nil, err
	}
	id, err := identifiers.New()
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation("organizations.brands.create")
	}
	repository, err := s.brandRepository()
	if err != nil {
		return nil, err
	}
	if err := repository.CreateBrand(ctx, s.db, organizationID, input, id.String(), time.Now().UTC()); err != nil {
		return nil, translateBrandRepositoryError(err, "create brand")
	}
	return s.GetBrand(ctx, organizationID, id.String())
}

func (s *Service) UpdateBrand(ctx context.Context, organizationID, brandID string, input BrandInput) (*Brand, error) {
	if _, err := s.GetBrand(ctx, organizationID, brandID); err != nil {
		return nil, err
	}
	input = normalizeBrandInput(input)
	if err := validateBrandInput(input); err != nil {
		return nil, err
	}
	repository, err := s.brandRepository()
	if err != nil {
		return nil, err
	}
	if err := repository.UpdateBrand(ctx, s.db, organizationID, brandID, input, time.Now().UTC()); err != nil {
		return nil, translateBrandRepositoryError(err, "update brand")
	}
	return s.GetBrand(ctx, organizationID, brandID)
}

func (s *Service) AssignPropertyToBrand(ctx context.Context, organizationID, brandID, propertyID string) error {
	if _, err := s.GetBrand(ctx, organizationID, brandID); err != nil {
		return err
	}
	if _, err := identifiers.Parse(propertyID); err != nil {
		return apperrors.InvalidArgument("invalid property identifier")
	}
	repository, err := s.brandRepository()
	if err != nil {
		return err
	}
	if err := repository.AssignPropertyToBrand(ctx, s.db, organizationID, brandID, propertyID); err != nil {
		return translateBrandRepositoryError(err, "assign property to brand")
	}
	return nil
}

func (s *Service) UnassignPropertyFromBrand(ctx context.Context, organizationID, brandID, propertyID string) error {
	if _, err := s.GetBrand(ctx, organizationID, brandID); err != nil {
		return err
	}
	if _, err := identifiers.Parse(propertyID); err != nil {
		return apperrors.InvalidArgument("invalid property identifier")
	}
	repository, err := s.brandRepository()
	if err != nil {
		return err
	}
	removed, err := repository.UnassignPropertyFromBrand(ctx, s.db, organizationID, brandID, propertyID)
	if err != nil {
		return apperrors.Internal(err).WithOperation("organizations.brands.properties.remove")
	}
	if !removed {
		return apperrors.NotFound("brand property", propertyID)
	}
	return nil
}

func (s *Service) GetBrandReport(ctx context.Context, organizationID, brandID string, period reporting.Period) (BrandReport, error) {
	if _, err := s.GetBrand(ctx, organizationID, brandID); err != nil {
		return BrandReport{}, err
	}
	if err := reporting.ValidateDefaultReportPeriod(period); err != nil {
		return BrandReport{}, err
	}
	repository, err := s.brandRepository()
	if err != nil {
		return BrandReport{}, err
	}
	result, err := repository.BrandReport(ctx, s.db, organizationID, brandID, period.Normalize())
	if err != nil {
		return BrandReport{}, apperrors.Internal(err).WithOperation("organizations.brands.report")
	}
	return result, nil
}

func (s *Service) GetBrandFinancialReport(ctx context.Context, organizationID, brandID string, period reporting.Period) (BrandFinancialReport, error) {
	if _, err := s.GetBrand(ctx, organizationID, brandID); err != nil {
		return BrandFinancialReport{}, err
	}
	if err := reporting.ValidateDefaultReportPeriod(period); err != nil {
		return BrandFinancialReport{}, err
	}
	repository, err := s.brandRepository()
	if err != nil {
		return BrandFinancialReport{}, err
	}
	result, err := repository.BrandFinancialReport(ctx, s.db, organizationID, brandID, period.Normalize())
	if err != nil {
		return BrandFinancialReport{}, apperrors.Internal(err).WithOperation("organizations.brands.financial_report")
	}
	return result, nil
}

func (s *Service) brandRepository() (brandRepository, error) {
	repository, ok := s.repository.(brandRepository)
	if !ok {
		return nil, apperrors.Internal(errors.New("brand repository is not configured")).
			WithOperation("organizations.brands")
	}
	return repository, nil
}

func normalizeBrandInput(input BrandInput) BrandInput {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.ToLower(strings.TrimSpace(input.Slug))
	input.Description = strings.TrimSpace(input.Description)
	input.LogoObjectKey = strings.TrimSpace(input.LogoObjectKey)
	input.PrimaryColor = strings.TrimSpace(input.PrimaryColor)
	input.Status = strings.ToUpper(strings.TrimSpace(input.Status))
	if input.Status == "" {
		input.Status = "ACTIVE"
	}
	if input.Standards == nil {
		input.Standards = []BrandStandard{}
	}
	for i := range input.Standards {
		input.Standards[i].Code = strings.ToLower(strings.TrimSpace(input.Standards[i].Code))
		input.Standards[i].Name = strings.TrimSpace(input.Standards[i].Name)
		input.Standards[i].Description = strings.TrimSpace(input.Standards[i].Description)
	}
	input.Policies.CheckInTime = strings.TrimSpace(input.Policies.CheckInTime)
	input.Policies.CheckOutTime = strings.TrimSpace(input.Policies.CheckOutTime)
	input.Policies.CheckIn = strings.TrimSpace(input.Policies.CheckIn)
	input.Policies.CheckOut = strings.TrimSpace(input.Policies.CheckOut)
	input.Policies.Cancellation = strings.TrimSpace(input.Policies.Cancellation)
	input.Configuration = configuration.Normalize(input.Configuration)
	return input
}

func validateBrandInput(input BrandInput) error {
	details := make(map[string]any)
	if input.Name == "" || len(input.Name) > 200 {
		details["name"] = "must be between 1 and 200 characters"
	}
	if !slugPattern.MatchString(input.Slug) || len(input.Slug) > 200 {
		details["slug"] = "must contain lowercase letters, numbers, and hyphens"
	}
	if len(input.Description) > 4000 {
		details["description"] = "must be 4000 characters or fewer"
	}
	if len(input.LogoObjectKey) > 512 {
		details["logo_object_key"] = "must be 512 characters or fewer"
	}
	if input.PrimaryColor != "" && !primaryColorPattern.MatchString(input.PrimaryColor) {
		details["primary_color"] = "must be a six-digit hexadecimal color"
	}
	if input.Status != "ACTIVE" && input.Status != "INACTIVE" {
		details["status"] = "must be ACTIVE or INACTIVE"
	}
	if len(input.Standards) > 100 {
		details["standards"] = "must contain no more than 100 standards"
	}
	standardJSON, err := json.Marshal(input.Standards)
	if err != nil || len(standardJSON) > 96*1024 {
		details["standards"] = "must not exceed 96 KiB when encoded"
	}
	seenCodes := make(map[string]struct{}, len(input.Standards))
	for i, standard := range input.Standards {
		if !brandStandardCodePattern.MatchString(standard.Code) {
			details[fmt.Sprintf("standards[%d].code", i)] = "must be a unique lowercase identifier"
		} else if _, exists := seenCodes[standard.Code]; exists {
			details[fmt.Sprintf("standards[%d].code", i)] = "must be unique"
		}
		seenCodes[standard.Code] = struct{}{}
		if standard.Name == "" || len(standard.Name) > 200 {
			details[fmt.Sprintf("standards[%d].name", i)] = "must be between 1 and 200 characters"
		}
		if len(standard.Description) > 2000 {
			details[fmt.Sprintf("standards[%d].description", i)] = "must be 2000 characters or fewer"
		}
	}
	for field, value := range map[string]string{
		"check_in_time":  input.Policies.CheckInTime,
		"check_out_time": input.Policies.CheckOutTime,
	} {
		if value != "" {
			if _, err := time.Parse("15:04", value); err != nil {
				details["policies."+field] = "must use HH:MM 24-hour time"
			}
		}
	}
	for field, value := range map[string]string{
		"check_in":     input.Policies.CheckIn,
		"check_out":    input.Policies.CheckOut,
		"cancellation": input.Policies.Cancellation,
	} {
		if len(value) > 4000 {
			details["policies."+field] = "must be 4000 characters or fewer"
		}
	}
	if input.Policies.MinimumGuestAge != nil &&
		(*input.Policies.MinimumGuestAge < 0 || *input.Policies.MinimumGuestAge > 120) {
		details["policies.minimum_guest_age"] = "must be between 0 and 120"
	}
	if err := configuration.Validate(input.Configuration); err != nil {
		details["configuration"] = err.Error()
	}
	if len(details) > 0 {
		return apperrors.ValidationFailed("brand settings are invalid", details)
	}
	return nil
}

func brandPoliciesForProperty(policies BrandPolicies) properties.Policies {
	return properties.Policies{
		CheckIn:      optionalString(policies.CheckIn),
		CheckOut:     optionalString(policies.CheckOut),
		Cancellation: optionalString(policies.Cancellation),
	}
}

func translateBrandRepositoryError(err error, operation string) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, errBrandAlreadyExists):
		return apperrors.AlreadyExists("brand slug")
	case errors.Is(err, errBrandPropertyConflict):
		return apperrors.Conflict(err.Error())
	case errors.Is(err, errBrandNotFound):
		return apperrors.NotFound("brand or organization property", "")
	default:
		return apperrors.Internal(err).WithOperation(operation)
	}
}
