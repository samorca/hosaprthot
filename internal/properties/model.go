package properties

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// Status represents the operational lifecycle of a hotel property.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// Valid reports whether status is supported by the property domain.
func (s Status) Valid() bool {
	switch s {
	case StatusActive,
		StatusInactive:
		return true
	default:
		return false
	}
}

// String returns the canonical status representation.
func (s Status) String() string {
	return string(s)
}

// ParseStatus normalizes an externally supplied property status.
func ParseStatus(
	value string,
) Status {
	return Status(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// Address represents the physical location of a property.
//
// Address fields remain optional at the domain-model level so a property can
// initially be configured progressively. Publication policy can later require
// a sufficiently complete address before the property becomes guest-visible.
type Address struct {
	Line1       *string `json:"line1,omitempty"`
	Line2       *string `json:"line2,omitempty"`
	City        *string `json:"city,omitempty"`
	Region      *string `json:"region,omitempty"`
	PostalCode  *string `json:"postal_code,omitempty"`
	CountryCode *string `json:"country_code,omitempty"`
}

// Contact contains public/operational property contact information.
type Contact struct {
	Email      *string `json:"email,omitempty"`
	Phone      *string `json:"phone,omitempty"`
	WebsiteURL *string `json:"website_url,omitempty"`
}

// Policies contains guest-facing policy summaries.
//
// Detailed pricing, cancellation penalties, deposit rules, and rate-plan
// restrictions belong to their respective domains rather than being encoded
// into these text fields.
type Policies struct {
	CheckIn      *string `json:"check_in,omitempty"`
	CheckOut     *string `json:"check_out,omitempty"`
	Cancellation *string `json:"cancellation,omitempty"`
}

// Property represents a hotel/property managed by GCIRH.
type Property struct {
	ID identifiers.ID `json:"id"`

	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description,omitempty"`

	Status Status `json:"status"`

	Contact Contact `json:"contact"`
	Address Address `json:"address"`

	// Timezone stores an IANA timezone identifier such as:
	//
	//	Africa/Johannesburg
	//	Europe/London
	//	America/New_York
	Timezone string `json:"timezone"`

	// Currency is the property's canonical three-letter currency code.
	Currency string `json:"currency"`

	// CheckInTime and CheckOutTime represent local wall-clock hotel operating
	// times.
	//
	// We retain time.Time internally because PostgreSQL's time type maps
	// naturally to temporal values, but only the clock portion is business
	// significant.
	CheckInTime  time.Time `json:"check_in_time"`
	CheckOutTime time.Time `json:"check_out_time"`

	Policies Policies `json:"policies"`

	MinimumGuestAge *int `json:"minimum_guest_age,omitempty"`

	PublicVisible bool `json:"public_visible"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeactivatedAt *time.Time `json:"deactivated_at,omitempty"`
	DeletedAt     *time.Time `json:"-"`
}

// IsActive reports whether the property is operationally active.
func (p Property) IsActive() bool {
	return p.Status == StatusActive &&
		p.DeactivatedAt == nil &&
		p.DeletedAt == nil
}

// IsDeactivated reports whether the property has been administratively
// deactivated.
func (p Property) IsDeactivated() bool {
	return p.DeactivatedAt != nil
}

// IsDeleted reports whether the property has been soft deleted.
func (p Property) IsDeleted() bool {
	return p.DeletedAt != nil
}

// IsPubliclyBookable reports the base property-level publication state.
//
// This does not imply that rooms are available. Availability, inventory,
// pricing, booking restrictions, and room status are evaluated by their owning
// domains.
func (p Property) IsPubliclyBookable() bool {
	return p.IsActive() &&
		p.PublicVisible
}

// Amenity represents a property-level amenity.
//
// Room-type amenities are deliberately separate and will belong to the rooms
// domain.
type Amenity struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Description *string `json:"description,omitempty"`

	PublicVisible bool `json:"public_visible"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Image represents metadata for a property image.
//
// The actual binary image should live in object storage. ObjectKey identifies
// the stored object.
type Image struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	ObjectKey string `json:"object_key"`

	AltText *string `json:"alt_text,omitempty"`

	SortOrder int `json:"sort_order"`

	IsCover bool `json:"is_cover"`

	PublicVisible bool `json:"public_visible"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewProperty contains values required to create a property.
type NewProperty struct {
	ID identifiers.ID

	Name        string
	Slug        string
	Description *string

	Status Status

	Contact Contact
	Address Address

	Timezone string
	Currency string

	CheckInTime  time.Time
	CheckOutTime time.Time

	Policies Policies

	MinimumGuestAge *int

	PublicVisible bool
}

// UpdateProperty contains general mutable property configuration.
//
// Operational state changes such as activation/deactivation and publication
// changes may use separate service methods where additional policy is needed.
type UpdateProperty struct {
	Name        string
	Slug        string
	Description *string

	Contact Contact
	Address Address

	Timezone string
	Currency string

	CheckInTime  time.Time
	CheckOutTime time.Time

	Policies Policies

	MinimumGuestAge *int
}

// NewAmenity contains values required to create a property amenity.
type NewAmenity struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	Name        string
	Code        string
	Description *string

	PublicVisible bool
}

// UpdateAmenity contains mutable property amenity fields.
type UpdateAmenity struct {
	Name        string
	Code        string
	Description *string

	PublicVisible bool
}

// NewImage contains metadata required to register a property image.
//
// Uploading the actual binary object belongs to the object-storage integration,
// not this model.
type NewImage struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	ObjectKey string

	AltText *string

	SortOrder int

	IsCover bool

	PublicVisible bool
}

// UpdateImage contains mutable property-image metadata.
type UpdateImage struct {
	AltText *string

	SortOrder int

	IsCover bool

	PublicVisible bool
}

// ListFilter contains filters supported by property directory operations.
type ListFilter struct {
	Status *Status

	Search string
	UserID identifiers.ID

	PublicOnly       bool
	OrganizationSlug string
	PropertySlug     string

	IncludeDeactivated bool
	IncludeDeleted     bool
}

// AmenityListFilter controls property-amenity listing.
type AmenityListFilter struct {
	PropertyID identifiers.ID

	PublicOnly bool
}

// ImageListFilter controls property-image listing.
type ImageListFilter struct {
	PropertyID identifiers.ID

	PublicOnly bool
}

// NormalizeSlug converts a property slug into canonical form.
//
// Validation still determines whether the normalized result is syntactically
// acceptable.
func NormalizeSlug(
	value string,
) string {
	value = strings.TrimSpace(
		value,
	)

	value = strings.ToLower(value)

	return value
}

// NormalizeCurrency returns the canonical uppercase currency representation.
func NormalizeCurrency(
	value string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(value),
	)
}

// NormalizeCountryCode returns the canonical uppercase country representation.
func NormalizeCountryCode(
	value string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(value),
	)
}

// NormalizeAmenityCode returns the canonical amenity code.
func NormalizeAmenityCode(
	value string,
) string {
	return strings.ToLower(
		strings.TrimSpace(value),
	)
}

// PublicProperty is the guest-facing representation of a property.
//
// Internal lifecycle metadata such as deletion timestamps is deliberately
// excluded.
type PublicProperty struct {
	ID identifiers.ID `json:"id"`

	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description,omitempty"`

	Contact Contact `json:"contact"`
	Address Address `json:"address"`

	Timezone string `json:"timezone"`
	Currency string `json:"currency"`

	CheckInTime  time.Time `json:"check_in_time"`
	CheckOutTime time.Time `json:"check_out_time"`

	Policies Policies `json:"policies"`

	MinimumGuestAge *int `json:"minimum_guest_age,omitempty"`

	Amenities []Amenity `json:"amenities,omitempty"`
	Images    []Image   `json:"images,omitempty"`
}

// Public converts the property into its guest-facing representation.
//
// Amenities and images are supplied independently because they are stored in
// separate tables and may be loaded only when needed.
func (p Property) Public(
	amenities []Amenity,
	images []Image,
) PublicProperty {
	return PublicProperty{
		ID: p.ID,

		Name: p.Name,
		Slug: p.Slug,
		Description: cloneStringPointer(
			p.Description,
		),

		Contact: cloneContact(
			p.Contact,
		),

		Address: cloneAddress(
			p.Address,
		),

		Timezone: p.Timezone,
		Currency: p.Currency,

		CheckInTime:  p.CheckInTime,
		CheckOutTime: p.CheckOutTime,

		Policies: clonePolicies(
			p.Policies,
		),

		MinimumGuestAge: cloneIntPointer(
			p.MinimumGuestAge,
		),

		Amenities: cloneAmenities(
			amenities,
		),

		Images: cloneImages(
			images,
		),
	}
}

func cloneContact(
	value Contact,
) Contact {
	return Contact{
		Email: cloneStringPointer(
			value.Email,
		),
		Phone: cloneStringPointer(
			value.Phone,
		),
		WebsiteURL: cloneStringPointer(
			value.WebsiteURL,
		),
	}
}

func cloneAddress(
	value Address,
) Address {
	return Address{
		Line1: cloneStringPointer(
			value.Line1,
		),
		Line2: cloneStringPointer(
			value.Line2,
		),
		City: cloneStringPointer(
			value.City,
		),
		Region: cloneStringPointer(
			value.Region,
		),
		PostalCode: cloneStringPointer(
			value.PostalCode,
		),
		CountryCode: cloneStringPointer(
			value.CountryCode,
		),
	}
}

func clonePolicies(
	value Policies,
) Policies {
	return Policies{
		CheckIn: cloneStringPointer(
			value.CheckIn,
		),
		CheckOut: cloneStringPointer(
			value.CheckOut,
		),
		Cancellation: cloneStringPointer(
			value.Cancellation,
		),
	}
}

func cloneAmenities(
	values []Amenity,
) []Amenity {
	if values == nil {
		return nil
	}

	result := make(
		[]Amenity,
		len(values),
	)

	for index := range values {
		result[index] = values[index]

		result[index].Description =
			cloneStringPointer(
				values[index].Description,
			)
	}

	return result
}

func cloneImages(
	values []Image,
) []Image {
	if values == nil {
		return nil
	}

	result := make(
		[]Image,
		len(values),
	)

	for index := range values {
		result[index] = values[index]

		result[index].AltText =
			cloneStringPointer(
				values[index].AltText,
			)
	}

	return result
}

func cloneStringPointer(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneIntPointer(
	value *int,
) *int {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}
