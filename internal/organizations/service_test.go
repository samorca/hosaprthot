package organizations

import (
	"testing"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
)

func TestValidateInputRequiresValidNameAndSlug(t *testing.T) {
	tests := []struct {
		name  string
		input OrganizationInput
	}{
		{
			name: "missing name",
			input: OrganizationInput{
				Slug: "gold-crown",
			},
		},
		{
			name: "invalid slug",
			input: OrganizationInput{
				Name: "Gold Crown",
				Slug: "Gold Crown!",
			},
		},
		{
			name: "invalid organization defaults",
			input: OrganizationInput{
				Name:                "Gold Crown",
				Slug:                "gold-crown",
				DefaultCurrency:     "R",
				DefaultCheckInTime:  "25:90",
				DefaultCheckOutTime: "noon",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateInput(normalizeInput(test.input))
			if !apperrors.IsCode(err, apperrors.CodeValidationFailed) {
				t.Fatalf("error = %v, want validation failure", err)
			}
		})
	}
}

func TestValidateInputAcceptsOptionalOrganizationDefaults(t *testing.T) {
	err := validateInput(normalizeInput(OrganizationInput{
		Name: "Gold Crown Intl",
		Slug: "gold-crown-intl",
	}))
	if err != nil {
		t.Fatalf("validateInput() error = %v", err)
	}
}

func TestScopedRolesAreValidatedByScope(t *testing.T) {
	for _, role := range []Role{
		RoleOwner,
		RoleAdmin,
		RoleRegionalManager,
		RoleFinanceManager,
		RoleOperationsManager,
		RoleAnalyst,
		RoleCEO,
	} {
		if !validRole(role) {
			t.Errorf("validRole(%q) = false", role)
		}
		if validPropertyRole(role) {
			t.Errorf("validPropertyRole(%q) = true", role)
		}
	}

	for _, role := range []Role{
		RoleBranchManager,
		RoleFrontOfficeManager,
		RoleComplianceStaff,
		RoleReceptionSupervisor,
		RoleReceptionist,
		RoleHousekeepingSupervisor,
		RoleHousekeeper,
		RoleMaintenanceSupervisor,
		RoleMaintenanceStaff,
		RolePropertyStaff,
	} {
		if !validPropertyRole(role) {
			t.Errorf("validPropertyRole(%q) = false", role)
		}
		if validRole(role) {
			t.Errorf("validRole(%q) = true", role)
		}
	}
}

func TestValidateBrandInput(t *testing.T) {
	tests := []struct {
		name    string
		input   BrandInput
		wantErr bool
	}{
		{
			name: "valid brand",
			input: BrandInput{
				Name:   "Gold Crown",
				Slug:   "gold-crown",
				Status: "ACTIVE",
				Standards: []BrandStandard{{
					Code:        "guest-welcome",
					Name:        "Guest welcome",
					Description: "Greet guests on arrival.",
					Required:    true,
				}},
				Policies: BrandPolicies{
					CheckInTime:  "14:00",
					CheckOutTime: "11:00",
				},
			},
		},
		{
			name: "duplicate standards and invalid policies",
			input: BrandInput{
				Name:   "Gold Crown",
				Slug:   "gold-crown",
				Status: "ACTIVE",
				Standards: []BrandStandard{
					{Code: "guest-welcome", Name: "Welcome"},
					{Code: "guest-welcome", Name: "Welcome again"},
				},
				Policies: BrandPolicies{
					CheckInTime:     "25:90",
					MinimumGuestAge: intPointer(-1),
				},
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateBrandInput(normalizeBrandInput(test.input))
			if test.wantErr && !apperrors.IsCode(err, apperrors.CodeValidationFailed) {
				t.Fatalf("error = %v, want validation failure", err)
			}
			if !test.wantErr && err != nil {
				t.Fatalf("validateBrandInput() error = %v", err)
			}
		})
	}
}

func intPointer(value int) *int {
	return &value
}
