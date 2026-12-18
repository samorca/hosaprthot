package organizations

import (
	"time"

	"github.com/samorca/gcirh/internal/configuration"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

type Role string

const (
	RoleOwner                  Role = "ORGANIZATION_OWNER"
	RoleAdmin                  Role = "GROUP_ADMIN"
	RoleRegionalManager        Role = "REGIONAL_MANAGER"
	RoleFinanceManager         Role = "FINANCE_MANAGER"
	RoleOperationsManager      Role = "OPERATIONS_MANAGER"
	RoleAnalyst                Role = "REPORTING_ANALYST"
	RoleCEO                    Role = "CEO"
	RoleBranchManager          Role = "BRANCH_MANAGER"
	RoleReceptionSupervisor    Role = "RECEPTION_SUPERVISOR"
	RoleReceptionist           Role = "RECEPTIONIST"
	RoleHousekeepingSupervisor Role = "HOUSEKEEPING_SUPERVISOR"
	RoleHousekeeper            Role = "HOUSEKEEPER"
	RoleMaintenanceSupervisor  Role = "MAINTENANCE_SUPERVISOR"
	RoleMaintenanceStaff       Role = "MAINTENANCE_STAFF"
	RolePropertyStaff          Role = "PROPERTY_STAFF"
	RoleFrontOfficeManager     Role = "FRONT_OFFICE_MANAGER"
	RoleComplianceStaff        Role = "COMPLIANCE_STAFF"
)

type Organization struct {
	ID                  string                 `json:"id"`
	Name                string                 `json:"name"`
	Slug                string                 `json:"slug"`
	LegalName           string                 `json:"legal_name,omitempty"`
	Description         string                 `json:"description,omitempty"`
	ContactEmail        string                 `json:"contact_email,omitempty"`
	ContactPhone        string                 `json:"contact_phone,omitempty"`
	WebsiteURL          string                 `json:"website_url,omitempty"`
	LogoObjectKey       string                 `json:"logo_object_key,omitempty"`
	DefaultTimezone     string                 `json:"default_timezone,omitempty"`
	DefaultCurrency     string                 `json:"default_currency,omitempty"`
	DefaultLocale       string                 `json:"default_locale,omitempty"`
	DefaultCheckInTime  string                 `json:"default_check_in_time,omitempty"`
	DefaultCheckOutTime string                 `json:"default_check_out_time,omitempty"`
	PrimaryColor        string                 `json:"primary_color,omitempty"`
	Configuration       configuration.Settings `json:"configuration"`
	Status              string                 `json:"status"`
	PropertyCount       int64                  `json:"property_count"`
	ActivePropertyCount int64                  `json:"active_property_count"`
	MemberCount         int64                  `json:"member_count"`
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
}

type OrganizationInput struct {
	Name                string                 `json:"name"`
	Slug                string                 `json:"slug"`
	LegalName           string                 `json:"legal_name"`
	Description         string                 `json:"description"`
	ContactEmail        string                 `json:"contact_email"`
	ContactPhone        string                 `json:"contact_phone"`
	WebsiteURL          string                 `json:"website_url"`
	LogoObjectKey       string                 `json:"logo_object_key"`
	DefaultTimezone     string                 `json:"default_timezone"`
	DefaultCurrency     string                 `json:"default_currency"`
	DefaultLocale       string                 `json:"default_locale"`
	DefaultCheckInTime  string                 `json:"default_check_in_time"`
	DefaultCheckOutTime string                 `json:"default_check_out_time"`
	PrimaryColor        string                 `json:"primary_color"`
	Configuration       configuration.Settings `json:"configuration"`
}

type PropertySummary struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Status      string    `json:"status"`
	City        string    `json:"city,omitempty"`
	CountryCode string    `json:"country_code,omitempty"`
	BrandID     string    `json:"brand_id,omitempty"`
	BrandName   string    `json:"brand_name,omitempty"`
	Timezone    string    `json:"timezone"`
	Currency    string    `json:"currency"`
	CreatedAt   time.Time `json:"created_at"`
}

type BranchCreateInput struct {
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Timezone     string `json:"timezone"`
	Currency     string `json:"currency"`
	City         string `json:"city"`
	CountryCode  string `json:"country_code"`
	CheckInTime  string `json:"check_in_time"`
	CheckOutTime string `json:"check_out_time"`
	BrandID      string `json:"brand_id"`
}

type Member struct {
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type MemberInput struct {
	Email  string `json:"email"`
	UserID string `json:"user_id,omitempty"`
	Role   Role   `json:"role"`
}

type PropertyPage struct {
	Items []PropertySummary `json:"items"`
	Meta  pagination.Meta   `json:"meta"`
}
