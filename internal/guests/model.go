package guests

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// Guest represents a reusable customer profile belonging to one property.
//
// Reservations may reference this profile, but reservation guest/contact
// fields remain historical snapshots and are not derived dynamically from this
// record after booking creation.
type Guest struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	Email *string `json:"email,omitempty"`
	Phone *string `json:"phone,omitempty"`

	PreferredLanguage *string `json:"preferred_language,omitempty"`

	// Notes are operational/internal information and should not normally be
	// exposed through a guest-facing representation.
	Notes *string `json:"notes,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeactivatedAt *time.Time `json:"deactivated_at,omitempty"`
	DeletedAt     *time.Time `json:"-"`
}

// DisplayName returns the guest's normalized full name.
func (g Guest) DisplayName() string {
	return strings.TrimSpace(
		strings.TrimSpace(g.FirstName) +
			" " +
			strings.TrimSpace(g.LastName),
	)
}

// IsActive reports whether the guest profile is currently active.
func (g Guest) IsActive() bool {
	return g.DeactivatedAt == nil &&
		g.DeletedAt == nil
}

// IsDeactivated reports whether the profile has been administratively
// deactivated.
func (g Guest) IsDeactivated() bool {
	return g.DeactivatedAt != nil
}

// IsDeleted reports whether the guest profile has been soft deleted.
func (g Guest) IsDeleted() bool {
	return g.DeletedAt != nil
}

// HasEmail reports whether the profile contains a usable normalized email
// address.
func (g Guest) HasEmail() bool {
	return g.Email != nil &&
		NormalizeEmail(*g.Email) != ""
}

// HasPhone reports whether the profile contains a nonblank phone number.
func (g Guest) HasPhone() bool {
	return g.Phone != nil &&
		strings.TrimSpace(*g.Phone) != ""
}

// -------------------------------------------------------------------------
// Creation
// -------------------------------------------------------------------------

// NewGuest contains values required to create a persisted guest profile.
type NewGuest struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	FirstName string
	LastName  string

	Email *string
	Phone *string

	PreferredLanguage *string

	Notes *string
}

// CreateInput contains caller-supplied guest profile data.
//
// ID, property identity, and persistence timestamps are controlled by the
// service rather than supplied by HTTP clients.
type CreateInput struct {
	FirstName string
	LastName  string

	Email *string
	Phone *string

	PreferredLanguage *string

	Notes *string
}

// -------------------------------------------------------------------------
// Updates
// -------------------------------------------------------------------------

// UpdateGuest contains the mutable profile values passed to persistence.
type UpdateGuest struct {
	FirstName string
	LastName  string

	Email *string
	Phone *string

	PreferredLanguage *string

	Notes *string
}

// UpdateInput contains caller-supplied profile updates.
//
// The initial guest API uses replacement semantics for these mutable profile
// fields. A future PATCH contract can model field presence separately.
type UpdateInput struct {
	FirstName string
	LastName  string

	Email *string
	Phone *string

	PreferredLanguage *string

	Notes *string
}

// -------------------------------------------------------------------------
// List / Search
// -------------------------------------------------------------------------

// ListFilter controls guest directory queries.
type ListFilter struct {
	PropertyID identifiers.ID

	Email *string
	Phone *string

	PreferredLanguage *string

	// Search can match guest identity/contact fields according to repository
	// implementation.
	Search string

	IncludeDeactivated bool
	IncludeDeleted     bool
}

// -------------------------------------------------------------------------
// Public / Guest-Safe Representation
// -------------------------------------------------------------------------

// PublicGuest contains profile information suitable for a guest-facing
// authenticated context.
//
// Internal notes and administrative lifecycle metadata are deliberately
// excluded.
type PublicGuest struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	Email *string `json:"email,omitempty"`
	Phone *string `json:"phone,omitempty"`

	PreferredLanguage *string `json:"preferred_language,omitempty"`
}

// Public converts a guest profile into its guest-safe representation.
func (g Guest) Public() PublicGuest {
	return PublicGuest{
		ID: g.ID,

		PropertyID: g.PropertyID,

		FirstName: g.FirstName,
		LastName:  g.LastName,

		Email: cloneStringPointer(
			g.Email,
		),

		Phone: cloneStringPointer(
			g.Phone,
		),

		PreferredLanguage: cloneStringPointer(
			g.PreferredLanguage,
		),
	}
}

// -------------------------------------------------------------------------
// Reservation Snapshot
// -------------------------------------------------------------------------

// Snapshot contains guest identity/contact information suitable for copying
// into another domain such as reservations.
//
// A snapshot deliberately contains values rather than retaining a dependency
// on future mutations to the Guest record.
type Snapshot struct {
	GuestID identifiers.ID `json:"guest_id"`

	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	Email *string `json:"email,omitempty"`
	Phone *string `json:"phone,omitempty"`
}

// Snapshot returns a defensive guest identity/contact snapshot.
func (g Guest) Snapshot() Snapshot {
	return Snapshot{
		GuestID: g.ID,

		FirstName: g.FirstName,
		LastName:  g.LastName,

		Email: cloneStringPointer(
			g.Email,
		),

		Phone: cloneStringPointer(
			g.Phone,
		),
	}
}

// -------------------------------------------------------------------------
// Matching
// -------------------------------------------------------------------------

// ContactIdentity describes normalized contact identifiers that may be used
// for profile matching.
//
// It does not by itself establish that two people are the same guest. The
// service owns any matching policy.
type ContactIdentity struct {
	Email *string
	Phone *string
}

// ContactIdentity returns normalized contact information for matching.
func (g Guest) ContactIdentity() ContactIdentity {
	var email *string

	if g.Email != nil {
		value := NormalizeEmail(
			*g.Email,
		)

		if value != "" {
			email = &value
		}
	}

	var phone *string

	if g.Phone != nil {
		value := NormalizePhone(
			*g.Phone,
		)

		if value != "" {
			phone = &value
		}
	}

	return ContactIdentity{
		Email: email,
		Phone: phone,
	}
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

// NormalizeName trims surrounding whitespace.
//
// Name case is preserved because capitalization is display information.
func NormalizeName(
	value string,
) string {
	return strings.TrimSpace(value)
}

// NormalizeEmail returns the canonical email representation used by guest
// lookups.
//
// Full address validation belongs in validation.go.
func NormalizeEmail(
	value string,
) string {
	return strings.ToLower(
		strings.TrimSpace(value),
	)
}

// NormalizePhone performs conservative phone normalization.
//
// We remove surrounding whitespace but deliberately do not guess country
// codes, rewrite national formats, or otherwise reinterpret a guest's number.
// More advanced telephone normalization can be introduced later with an
// explicit property/country-aware policy.
func NormalizePhone(
	value string,
) string {
	return strings.TrimSpace(value)
}

// NormalizeLanguage normalizes the optional preferred-language value.
//
// Case is preserved because validation may later adopt a structured language
// tag policy. The current database contract only requires a nonblank value.
func NormalizeLanguage(
	value string,
) string {
	return strings.TrimSpace(value)
}

// NormalizeOptionalString trims optional values and converts blank strings to
// nil.
func NormalizeOptionalString(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return &normalized
}

// NormalizeOptionalEmail normalizes an optional email and converts blank
// values to nil.
func NormalizeOptionalEmail(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized := NormalizeEmail(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return &normalized
}

// NormalizeOptionalPhone normalizes an optional phone number and converts
// blank values to nil.
func NormalizeOptionalPhone(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized := NormalizePhone(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return &normalized
}

// NormalizeOptionalLanguage normalizes an optional preferred-language value.
func NormalizeOptionalLanguage(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized := NormalizeLanguage(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return &normalized
}

// NormalizeCreateInput returns canonical guest creation data.
func NormalizeCreateInput(
	input CreateInput,
) CreateInput {
	input.FirstName = NormalizeName(
		input.FirstName,
	)

	input.LastName = NormalizeName(
		input.LastName,
	)

	input.Email = NormalizeOptionalEmail(
		input.Email,
	)

	input.Phone = NormalizeOptionalPhone(
		input.Phone,
	)

	input.PreferredLanguage =
		NormalizeOptionalLanguage(
			input.PreferredLanguage,
		)

	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeUpdateInput returns canonical mutable guest profile data.
func NormalizeUpdateInput(
	input UpdateInput,
) UpdateInput {
	input.FirstName = NormalizeName(
		input.FirstName,
	)

	input.LastName = NormalizeName(
		input.LastName,
	)

	input.Email = NormalizeOptionalEmail(
		input.Email,
	)

	input.Phone = NormalizeOptionalPhone(
		input.Phone,
	)

	input.PreferredLanguage =
		NormalizeOptionalLanguage(
			input.PreferredLanguage,
		)

	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeListFilter returns canonical guest search filters.
func NormalizeListFilter(
	filter ListFilter,
) ListFilter {
	if filter.Email != nil {
		email := NormalizeEmail(
			*filter.Email,
		)

		if email == "" {
			filter.Email = nil
		} else {
			filter.Email = &email
		}
	}

	if filter.Phone != nil {
		phone := NormalizePhone(
			*filter.Phone,
		)

		if phone == "" {
			filter.Phone = nil
		} else {
			filter.Phone = &phone
		}
	}

	if filter.PreferredLanguage != nil {
		language := NormalizeLanguage(
			*filter.PreferredLanguage,
		)

		if language == "" {
			filter.PreferredLanguage = nil
		} else {
			filter.PreferredLanguage =
				&language
		}
	}

	filter.Search = strings.TrimSpace(
		filter.Search,
	)

	return filter
}

// -------------------------------------------------------------------------
// Defensive Copy Helpers
// -------------------------------------------------------------------------

func cloneStringPointer(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneTimePointer(
	value *time.Time,
) *time.Time {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneIdentifierPointer(
	value *identifiers.ID,
) *identifiers.ID {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}
