package organizations

import (
	"context"
	"errors"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/configuration"
	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/properties"
)

var (
	slugPattern         = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	currencyPattern     = regexp.MustCompile(`^[A-Z]{3}$`)
	primaryColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
)

type Service struct {
	repository   Repository
	db           database.Querier
	transactions database.TransactionManager
	properties   *properties.Service
}

type ServiceConfig struct {
	Repository   Repository
	Database     database.Querier
	Transactions database.TransactionManager
	Properties   *properties.Service
}

func NewService(cfg ServiceConfig) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New("organizations repository must not be nil")
	}
	if cfg.Database == nil {
		return nil, errors.New("organizations database must not be nil")
	}
	if cfg.Transactions == nil {
		return nil, errors.New("organizations transaction manager must not be nil")
	}
	if cfg.Properties == nil {
		return nil, errors.New("properties service must not be nil")
	}
	return &Service{
		repository:   cfg.Repository,
		db:           cfg.Database,
		transactions: cfg.Transactions,
		properties:   cfg.Properties,
	}, nil
}

func (s *Service) Create(
	ctx context.Context,
	ownerID identifiers.ID,
	input OrganizationInput,
) (*Organization, error) {
	input = normalizeInput(input)
	if err := validateInput(input); err != nil {
		return nil, err
	}

	organizationID, err := newOrganizationID()
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation("organizations.create")
	}
	organization := organizationFromInput(organizationID, input)
	organization.Status = "ACTIVE"
	now := time.Now().UTC()
	organization.CreatedAt = now
	organization.UpdatedAt = now

	err = s.transactions.WithinTransaction(ctx, func(tx database.Querier) error {
		if err := s.repository.Create(ctx, tx, organization); err != nil {
			return translateRepositoryError(err, "create organization")
		}
		if err := s.repository.AddMember(
			ctx,
			tx,
			organizationID,
			ownerID.String(),
			RoleOwner,
		); err != nil {
			return translateRepositoryError(err, "assign organization owner")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, organizationID)
}

func (s *Service) ListForUser(
	ctx context.Context,
	userID identifiers.ID,
) ([]Organization, error) {
	items, err := s.repository.ListForUser(ctx, s.db, userID.String())
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation("organizations.list")
	}
	return items, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Organization, error) {
	if _, err := identifiers.Parse(id); err != nil {
		return nil, apperrors.InvalidArgument("invalid organization identifier")
	}
	item, err := s.repository.Get(ctx, s.db, id)
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation("organizations.get")
	}
	if item == nil {
		return nil, apperrors.NotFound("organization", id)
	}
	return item, nil
}

func (s *Service) Update(
	ctx context.Context,
	id string,
	input OrganizationInput,
) (*Organization, error) {
	if _, err := identifiers.Parse(id); err != nil {
		return nil, apperrors.InvalidArgument("invalid organization identifier")
	}
	if _, err := s.Get(ctx, id); err != nil {
		return nil, err
	}
	input = normalizeInput(input)
	if err := validateInput(input); err != nil {
		return nil, err
	}
	if err := s.repository.Update(ctx, s.db, id, input, time.Now().UTC()); err != nil {
		return nil, translateRepositoryError(err, "update organization")
	}
	return s.Get(ctx, id)
}

func (s *Service) ListProperties(
	ctx context.Context,
	id string,
	page pagination.Params,
) (PropertyPage, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return PropertyPage{}, err
	}
	items, total, err := s.repository.ListProperties(ctx, s.db, id, page)
	if err != nil {
		return PropertyPage{}, apperrors.Internal(err).WithOperation(
			"organizations.properties.list",
		)
	}
	return PropertyPage{
		Items: items,
		Meta:  pagination.NewMeta(page, total),
	}, nil
}

func (s *Service) CreateBranch(
	ctx context.Context,
	organizationID string,
	input BranchCreateInput,
) (PropertySummary, error) {
	organization, err := s.Get(ctx, organizationID)
	if err != nil {
		return PropertySummary{}, err
	}

	timezone := strings.TrimSpace(input.Timezone)
	if timezone == "" {
		timezone = organization.DefaultTimezone
	}
	currency := strings.TrimSpace(input.Currency)
	if currency == "" {
		currency = organization.DefaultCurrency
	}
	brandID := strings.TrimSpace(input.BrandID)
	var brand *Brand
	if brandID != "" {
		brand, err = s.GetBrand(ctx, organizationID, brandID)
		if err != nil {
			return PropertySummary{}, err
		}
		if brand.Status != "ACTIVE" {
			return PropertySummary{}, apperrors.Conflict(
				"new branches can only be assigned to an active brand",
			)
		}
	}
	checkInTime := strings.TrimSpace(input.CheckInTime)
	if checkInTime == "" && brand != nil && brand.Policies.CheckInTime != "" {
		checkInTime = brand.Policies.CheckInTime
	}
	if checkInTime == "" {
		checkInTime = organization.DefaultCheckInTime
	}
	checkIn, err := time.Parse("15:04", checkInTime)
	if err != nil {
		return PropertySummary{}, apperrors.ValidationFailed(
			"branch settings are invalid",
			map[string]any{"check_in_time": "must use HH:MM 24-hour time"},
		)
	}
	checkOutTime := strings.TrimSpace(input.CheckOutTime)
	if checkOutTime == "" && brand != nil && brand.Policies.CheckOutTime != "" {
		checkOutTime = brand.Policies.CheckOutTime
	}
	if checkOutTime == "" {
		checkOutTime = organization.DefaultCheckOutTime
	}
	checkOut, err := time.Parse("15:04", checkOutTime)
	if err != nil {
		return PropertySummary{}, apperrors.ValidationFailed(
			"branch settings are invalid",
			map[string]any{"check_out_time": "must use HH:MM 24-hour time"},
		)
	}
	city := strings.TrimSpace(input.City)
	countryCode := strings.TrimSpace(strings.ToUpper(input.CountryCode))
	createInput := properties.CreatePropertyInput{
		Name:   strings.TrimSpace(input.Name),
		Slug:   strings.TrimSpace(input.Slug),
		Status: properties.StatusInactive,
		Address: properties.Address{
			City:        optionalString(city),
			CountryCode: optionalString(countryCode),
		},
		Timezone:     timezone,
		Currency:     currency,
		CheckInTime:  checkIn,
		CheckOutTime: checkOut,
	}
	if brand != nil {
		createInput.Policies = brandPoliciesForProperty(brand.Policies)
		createInput.MinimumGuestAge = brand.Policies.MinimumGuestAge
	}
	var created *properties.Property
	if brandID != "" {
		created, err = s.properties.CreateInOrganizationWithBrand(
			ctx,
			organizationID,
			brandID,
			createInput,
		)
	} else {
		created, err = s.properties.CreateInOrganization(
			ctx,
			organizationID,
			createInput,
		)
	}
	if err != nil {
		return PropertySummary{}, err
	}
	brandName := ""
	if brand != nil {
		brandName = brand.Name
	}
	return PropertySummary{
		ID:          created.ID.String(),
		Name:        created.Name,
		Slug:        created.Slug,
		Status:      string(created.Status),
		City:        city,
		CountryCode: countryCode,
		BrandID:     brandID,
		BrandName:   brandName,
		Timezone:    created.Timezone,
		Currency:    created.Currency,
		CreatedAt:   created.CreatedAt,
	}, nil
}

func (s *Service) ListMembers(
	ctx context.Context,
	id string,
) ([]Member, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return nil, err
	}
	items, err := s.repository.ListMembers(ctx, s.db, id)
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation(
			"organizations.members.list",
		)
	}
	return items, nil
}

func (s *Service) ListPropertyMembers(
	ctx context.Context,
	organizationID string,
	propertyID string,
) ([]Member, error) {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return nil, err
	}
	property, err := identifiers.Parse(propertyID)
	if err != nil {
		return nil, apperrors.InvalidArgument("invalid property identifier")
	}
	items, err := s.repository.ListPropertyMembers(
		ctx,
		s.db,
		organizationID,
		property.String(),
	)
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation(
			"organizations.properties.members.list",
		)
	}
	return items, nil
}

func (s *Service) AddPropertyMember(
	ctx context.Context,
	organizationID string,
	propertyID string,
	userID string,
	role Role,
) error {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return err
	}
	property, err := identifiers.Parse(propertyID)
	if err != nil {
		return apperrors.InvalidArgument("invalid property identifier")
	}
	member, err := identifiers.Parse(userID)
	if err != nil {
		return apperrors.InvalidArgument("invalid user identifier")
	}
	if !validPropertyRole(role) {
		return apperrors.InvalidArgument("invalid property role")
	}
	if err := s.repository.AddPropertyMember(
		ctx,
		s.db,
		organizationID,
		property.String(),
		member.String(),
		role,
	); err != nil {
		return translateRepositoryError(err, "assign property access")
	}
	return nil
}

func (s *Service) SetPropertyMemberRole(
	ctx context.Context,
	organizationID string,
	propertyID string,
	userID string,
	role Role,
) error {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return err
	}
	property, err := identifiers.Parse(propertyID)
	if err != nil {
		return apperrors.InvalidArgument("invalid property identifier")
	}
	member, err := identifiers.Parse(userID)
	if err != nil {
		return apperrors.InvalidArgument("invalid user identifier")
	}
	if !validPropertyRole(role) {
		return apperrors.InvalidArgument("invalid property role")
	}
	changed, err := s.repository.SetPropertyMemberRole(
		ctx,
		s.db,
		organizationID,
		property.String(),
		member.String(),
		role,
	)
	if err != nil {
		return apperrors.Internal(err).WithOperation("organizations.properties.members.role.update")
	}
	if !changed {
		return apperrors.NotFound("property member", member.String())
	}
	return nil
}

func (s *Service) RemovePropertyMember(
	ctx context.Context,
	organizationID string,
	propertyID string,
	userID string,
) error {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return err
	}
	property, err := identifiers.Parse(propertyID)
	if err != nil {
		return apperrors.InvalidArgument("invalid property identifier")
	}
	member, err := identifiers.Parse(userID)
	if err != nil {
		return apperrors.InvalidArgument("invalid user identifier")
	}
	removed, err := s.repository.RemovePropertyMember(
		ctx,
		s.db,
		organizationID,
		property.String(),
		member.String(),
	)
	if err != nil {
		return apperrors.Internal(err).WithOperation(
			"organizations.properties.members.remove",
		)
	}
	if !removed {
		return apperrors.NotFound("property member", member.String())
	}
	return nil
}

func (s *Service) AddMember(
	ctx context.Context,
	organizationID string,
	input MemberInput,
) error {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return err
	}
	memberReference := strings.TrimSpace(input.Email)
	if memberReference == "" {
		memberID, err := identifiers.Parse(strings.TrimSpace(input.UserID))
		if err != nil {
			return apperrors.InvalidArgument("a valid user email or identifier is required")
		}
		memberReference = memberID.String()
	} else {
		address, err := mail.ParseAddress(memberReference)
		if err != nil || address.Address != memberReference {
			return apperrors.InvalidArgument("a valid user email is required")
		}
	}
	if !validRole(input.Role) {
		return apperrors.InvalidArgument("invalid organization role")
	}
	if err := s.repository.AddMember(
		ctx,
		s.db,
		organizationID,
		memberReference,
		input.Role,
	); err != nil {
		return translateRepositoryError(err, "add organization member")
	}
	return nil
}

func (s *Service) SetMemberRole(
	ctx context.Context,
	organizationID string,
	userID string,
	role Role,
) error {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return err
	}
	memberID, err := identifiers.Parse(userID)
	if err != nil {
		return apperrors.InvalidArgument("invalid user identifier")
	}
	if !validRole(role) {
		return apperrors.InvalidArgument("invalid organization role")
	}

	var changed bool
	err = s.transactions.WithinTransaction(ctx, func(tx database.Querier) error {
		if err := lockOrganization(ctx, tx, organizationID); err != nil {
			return err
		}
		var updateErr error
		changed, updateErr = s.repository.SetMemberRole(
			ctx,
			tx,
			organizationID,
			memberID.String(),
			role,
		)
		return updateErr
	})
	if err != nil {
		return apperrors.Internal(err).WithOperation("organizations.members.update")
	}
	if !changed {
		if _, err := s.repository.Get(ctx, s.db, organizationID); err != nil {
			return apperrors.Internal(err)
		}
		members, err := s.repository.ListMembers(ctx, s.db, organizationID)
		if err != nil {
			return apperrors.Internal(err)
		}
		for _, member := range members {
			if member.UserID == memberID.String() {
				return apperrors.Conflict("an organization must retain at least one owner")
			}
		}
		return apperrors.NotFound("organization member", memberID.String())
	}
	return nil
}

func (s *Service) RemoveMember(
	ctx context.Context,
	organizationID string,
	userID string,
) error {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return err
	}
	memberID, err := identifiers.Parse(userID)
	if err != nil {
		return apperrors.InvalidArgument("invalid user identifier")
	}
	var removed bool
	err = s.transactions.WithinTransaction(ctx, func(tx database.Querier) error {
		if err := lockOrganization(ctx, tx, organizationID); err != nil {
			return err
		}
		var removeErr error
		removed, removeErr = s.repository.RemoveMember(
			ctx,
			tx,
			organizationID,
			memberID.String(),
		)
		return removeErr
	})
	if err != nil {
		return apperrors.Internal(err).WithOperation("organizations.members.remove")
	}
	if !removed {
		members, err := s.repository.ListMembers(ctx, s.db, organizationID)
		if err != nil {
			return apperrors.Internal(err)
		}
		for _, member := range members {
			if member.UserID == memberID.String() {
				return apperrors.Conflict("an organization must retain at least one owner")
			}
		}
		return apperrors.NotFound("organization member", memberID.String())
	}
	return nil
}

func (s *Service) LinkProperty(
	ctx context.Context,
	organizationID string,
	propertyID string,
) error {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return err
	}
	property, err := identifiers.Parse(propertyID)
	if err != nil {
		return apperrors.InvalidArgument("invalid property identifier")
	}
	if err := s.repository.LinkProperty(
		ctx,
		s.db,
		organizationID,
		property.String(),
	); err != nil {
		return translateRepositoryError(err, "link property")
	}
	return nil
}

func (s *Service) UnlinkProperty(
	ctx context.Context,
	organizationID string,
	propertyID string,
) error {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return err
	}
	property, err := identifiers.Parse(propertyID)
	if err != nil {
		return apperrors.InvalidArgument("invalid property identifier")
	}
	var removed bool
	err = s.transactions.WithinTransaction(ctx, func(tx database.Querier) error {
		var unlinkErr error
		removed, unlinkErr = s.repository.UnlinkProperty(
			ctx,
			tx,
			organizationID,
			property.String(),
		)
		if unlinkErr != nil || !removed {
			return unlinkErr
		}
		return s.repository.ClearPropertyMembers(ctx, tx, property.String())
	})
	if err != nil {
		return apperrors.Internal(err).WithOperation("organizations.properties.unlink")
	}
	if !removed {
		return apperrors.NotFound("organization property", property.String())
	}
	return nil
}

func organizationFromInput(id string, input OrganizationInput) *Organization {
	return &Organization{
		ID:                  id,
		Name:                input.Name,
		Slug:                input.Slug,
		LegalName:           input.LegalName,
		Description:         input.Description,
		ContactEmail:        input.ContactEmail,
		ContactPhone:        input.ContactPhone,
		WebsiteURL:          input.WebsiteURL,
		LogoObjectKey:       input.LogoObjectKey,
		DefaultTimezone:     input.DefaultTimezone,
		DefaultCurrency:     input.DefaultCurrency,
		DefaultLocale:       input.DefaultLocale,
		DefaultCheckInTime:  input.DefaultCheckInTime,
		DefaultCheckOutTime: input.DefaultCheckOutTime,
		PrimaryColor:        input.PrimaryColor,
		Configuration:       input.Configuration,
	}
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func validateInput(input OrganizationInput) error {
	details := make(map[string]any)
	if input.Name == "" || len(input.Name) > 200 {
		details["name"] = "must be between 1 and 200 characters"
	}
	if !slugPattern.MatchString(input.Slug) || len(input.Slug) > 200 {
		details["slug"] = "must contain lowercase letters, numbers, and hyphens"
	}
	if len(input.LegalName) > 200 {
		details["legal_name"] = "must be 200 characters or fewer"
	}
	if input.ContactEmail != "" {
		address, err := mail.ParseAddress(input.ContactEmail)
		if err != nil || address.Address != input.ContactEmail || len(input.ContactEmail) > 254 {
			details["contact_email"] = "must be a valid email address"
		}
	}
	if len(input.ContactPhone) > 64 {
		details["contact_phone"] = "must be 64 characters or fewer"
	}
	if input.WebsiteURL != "" {
		parsed, err := url.ParseRequestURI(input.WebsiteURL)
		if err != nil ||
			parsed.Host == "" ||
			(parsed.Scheme != "https" && parsed.Scheme != "http") ||
			len(input.WebsiteURL) > 2048 {
			details["website_url"] = "must be a valid HTTP or HTTPS URL"
		}
	}
	if len(input.Description) > 4000 {
		details["description"] = "must be 4000 characters or fewer"
	}
	if len(input.LogoObjectKey) > 512 {
		details["logo_object_key"] = "must be 512 characters or fewer"
	}
	if input.DefaultTimezone != "" {
		if _, err := time.LoadLocation(input.DefaultTimezone); err != nil {
			details["default_timezone"] = "must be a valid IANA timezone"
		}
		if len(input.DefaultTimezone) > 100 {
			details["default_timezone"] = "must be 100 characters or fewer"
		}
	}
	if input.DefaultCurrency != "" && !currencyPattern.MatchString(input.DefaultCurrency) {
		details["default_currency"] = "must be a three-letter uppercase currency code"
	}
	if len(input.DefaultLocale) > 32 {
		details["default_locale"] = "must be 32 characters or fewer"
	}
	if input.DefaultCheckInTime != "" {
		if _, err := time.Parse("15:04", input.DefaultCheckInTime); err != nil {
			details["default_check_in_time"] = "must use HH:MM 24-hour time"
		}
	}
	if input.DefaultCheckOutTime != "" {
		if _, err := time.Parse("15:04", input.DefaultCheckOutTime); err != nil {
			details["default_check_out_time"] = "must use HH:MM 24-hour time"
		}
	}
	if input.PrimaryColor != "" && !primaryColorPattern.MatchString(input.PrimaryColor) {
		details["primary_color"] = "must be a six-digit hexadecimal color"
	}
	if err := configuration.Validate(input.Configuration); err != nil {
		details["configuration"] = err.Error()
	}
	if len(details) > 0 {
		return apperrors.ValidationFailed("organization settings are invalid", details)
	}
	return nil
}

func validRole(role Role) bool {
	switch role {
	case RoleOwner, RoleAdmin, RoleRegionalManager, RoleFinanceManager,
		RoleOperationsManager, RoleAnalyst, RoleCEO:
		return true
	default:
		return false
	}
}

func validPropertyRole(role Role) bool {
	switch role {
	case RoleBranchManager, RoleFrontOfficeManager, RoleComplianceStaff,
		RoleReceptionSupervisor, RoleReceptionist,
		RoleHousekeepingSupervisor, RoleHousekeeper,
		RoleMaintenanceSupervisor, RoleMaintenanceStaff, RolePropertyStaff:
		return true
	default:
		return false
	}
}

func lockOrganization(
	ctx context.Context,
	tx database.Querier,
	organizationID string,
) error {
	var id string
	if err := tx.QueryRow(
		ctx,
		`SELECT id FROM organizations WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`,
		organizationID,
	).Scan(&id); err != nil {
		return err
	}
	return nil
}

func translateRepositoryError(err error, operation string) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, errOrganizationAlreadyExists):
		return apperrors.AlreadyExists("organization")
	case errors.Is(err, errOrganizationMemberAlreadyExists):
		return apperrors.AlreadyExists("organization member")
	case errors.Is(err, errActiveUserNotFound):
		return apperrors.NotFound("active user", "")
	case errors.Is(err, errPropertyAlreadyOwned):
		return apperrors.Conflict(err.Error())
	case errors.Is(err, errOrganizationPropertyNotFound):
		return apperrors.NotFound("organization property", "")
	case errors.Is(err, errPropertyMemberNotFound):
		return apperrors.NotFound("property or organization member", "")
	default:
		return apperrors.Internal(err).WithOperation(operation)
	}
}
