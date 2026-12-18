package guests

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxGuestFirstNameLength = 120
	maxGuestLastNameLength  = 120

	maxGuestEmailLength = 320
	maxGuestPhoneLength = 64

	maxGuestLanguageLength = 16

	maxGuestNotesLength = 10000

	maxGuestSearchLength = 255
)

// -------------------------------------------------------------------------
// Creation
// -------------------------------------------------------------------------

// ValidateCreateInput validates caller-supplied guest creation data.
//
// The caller should normalize the input with NormalizeCreateInput before this
// function is called.
func ValidateCreateInput(
	input CreateInput,
) error {
	var v validation.Validator

	validateName(
		&v,
		"first_name",
		input.FirstName,
		maxGuestFirstNameLength,
	)

	validateName(
		&v,
		"last_name",
		input.LastName,
		maxGuestLastNameLength,
	)

	validateEmail(
		&v,
		input.Email,
	)

	validatePhone(
		&v,
		input.Phone,
	)

	validatePreferredLanguage(
		&v,
		input.PreferredLanguage,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxGuestNotesLength,
	)

	return v.Error()
}

// ValidateNewGuest validates the fully materialized guest creation model.
func ValidateNewGuest(
	input NewGuest,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateName(
		&v,
		"first_name",
		input.FirstName,
		maxGuestFirstNameLength,
	)

	validateName(
		&v,
		"last_name",
		input.LastName,
		maxGuestLastNameLength,
	)

	validateEmail(
		&v,
		input.Email,
	)

	validatePhone(
		&v,
		input.Phone,
	)

	validatePreferredLanguage(
		&v,
		input.PreferredLanguage,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxGuestNotesLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Updates
// -------------------------------------------------------------------------

// ValidateUpdateInput validates caller-supplied profile replacement data.
func ValidateUpdateInput(
	input UpdateInput,
) error {
	var v validation.Validator

	validateName(
		&v,
		"first_name",
		input.FirstName,
		maxGuestFirstNameLength,
	)

	validateName(
		&v,
		"last_name",
		input.LastName,
		maxGuestLastNameLength,
	)

	validateEmail(
		&v,
		input.Email,
	)

	validatePhone(
		&v,
		input.Phone,
	)

	validatePreferredLanguage(
		&v,
		input.PreferredLanguage,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxGuestNotesLength,
	)

	return v.Error()
}

// ValidateUpdateGuest validates the persistence update model.
func ValidateUpdateGuest(
	input UpdateGuest,
) error {
	var v validation.Validator

	validateName(
		&v,
		"first_name",
		input.FirstName,
		maxGuestFirstNameLength,
	)

	validateName(
		&v,
		"last_name",
		input.LastName,
		maxGuestLastNameLength,
	)

	validateEmail(
		&v,
		input.Email,
	)

	validatePhone(
		&v,
		input.Phone,
	)

	validatePreferredLanguage(
		&v,
		input.PreferredLanguage,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxGuestNotesLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Guest
// -------------------------------------------------------------------------

// ValidateGuest validates a fully materialized guest profile.
//
// This can be used defensively when reading or constructing an aggregate.
func ValidateGuest(
	guest Guest,
) error {
	var v validation.Validator

	v.Check(
		!guest.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!guest.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateName(
		&v,
		"first_name",
		guest.FirstName,
		maxGuestFirstNameLength,
	)

	validateName(
		&v,
		"last_name",
		guest.LastName,
		maxGuestLastNameLength,
	)

	validateEmail(
		&v,
		guest.Email,
	)

	validatePhone(
		&v,
		guest.Phone,
	)

	validatePreferredLanguage(
		&v,
		guest.PreferredLanguage,
	)

	validateOptionalText(
		&v,
		"notes",
		guest.Notes,
		maxGuestNotesLength,
	)

	validateLifecycle(
		&v,
		guest,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// List Filters
// -------------------------------------------------------------------------

// ValidateListFilter validates guest-directory filters.
//
// The caller should normalize the filter with NormalizeListFilter first.
func ValidateListFilter(
	filter ListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	if filter.Email != nil {
		validateEmail(
			&v,
			filter.Email,
		)
	}

	if filter.Phone != nil {
		validatePhone(
			&v,
			filter.Phone,
		)
	}

	if filter.PreferredLanguage != nil {
		validatePreferredLanguage(
			&v,
			filter.PreferredLanguage,
		)
	}

	search := strings.TrimSpace(
		filter.Search,
	)

	if search != "" {
		v.MaxLength(
			"search",
			search,
			maxGuestSearchLength,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Identity
// -------------------------------------------------------------------------

func validateName(
	v *validation.Validator,
	field string,
	value string,
	maximum int,
) {
	value = NormalizeName(value)

	v.Required(
		field,
		value,
	)

	if value == "" {
		return
	}

	v.MaxLength(
		field,
		value,
		maximum,
	)

	if !utf8.ValidString(value) {
		v.Add(
			field,
			"must contain valid UTF-8 text",
		)
	}
}

// -------------------------------------------------------------------------
// Email
// -------------------------------------------------------------------------

// ValidateEmail validates one optional guest email.
func ValidateEmail(
	value *string,
) error {
	var v validation.Validator

	validateEmail(
		&v,
		value,
	)

	return v.Error()
}

func validateEmail(
	v *validation.Validator,
	value *string,
) {
	if value == nil {
		return
	}

	email := NormalizeEmail(
		*value,
	)

	if email == "" {
		return
	}

	v.MaxLength(
		"email",
		email,
		maxGuestEmailLength,
	)

	address, err := mail.ParseAddress(email)
	if err != nil {
		v.Add(
			"email",
			"must be a valid email address",
		)

		return
	}

	// Profile email fields should contain an address, not a display-name
	// mailbox such as "Samuel <samuel@example.com>".
	if NormalizeEmail(address.Address) != email {
		v.Add(
			"email",
			"must contain an email address without a display name",
		)
	}
}

// -------------------------------------------------------------------------
// Phone
// -------------------------------------------------------------------------

// ValidatePhone validates one optional guest phone value.
//
// Telephone number interpretation remains deliberately conservative. We do not
// infer country codes or rewrite national telephone formats here.
func ValidatePhone(
	value *string,
) error {
	var v validation.Validator

	validatePhone(
		&v,
		value,
	)

	return v.Error()
}

func validatePhone(
	v *validation.Validator,
	value *string,
) {
	if value == nil {
		return
	}

	phone := NormalizePhone(
		*value,
	)

	if phone == "" {
		return
	}

	v.MaxLength(
		"phone",
		phone,
		maxGuestPhoneLength,
	)

	if !utf8.ValidString(phone) {
		v.Add(
			"phone",
			"must contain valid UTF-8 text",
		)
	}
}

// -------------------------------------------------------------------------
// Preferred Language
// -------------------------------------------------------------------------

func validatePreferredLanguage(
	v *validation.Validator,
	value *string,
) {
	if value == nil {
		return
	}

	language := NormalizeLanguage(
		*value,
	)

	if language == "" {
		return
	}

	v.MaxLength(
		"preferred_language",
		language,
		maxGuestLanguageLength,
	)

	if !utf8.ValidString(language) {
		v.Add(
			"preferred_language",
			"must contain valid UTF-8 text",
		)

		return
	}

	// The initial storage contract intentionally does not claim full BCP 47
	// validation. It does reject whitespace because language identifiers used
	// by the application should remain one compact value.
	if strings.ContainsAny(
		language,
		" \t\r\n",
	) {
		v.Add(
			"preferred_language",
			"must not contain whitespace",
		)
	}
}

// -------------------------------------------------------------------------
// Lifecycle
// -------------------------------------------------------------------------

func validateLifecycle(
	v *validation.Validator,
	guest Guest,
) {
	if guest.DeletedAt != nil &&
		guest.DeactivatedAt == nil {
		v.Add(
			"deleted_at",
			"guest must be deactivated before deletion",
		)
	}
}

// -------------------------------------------------------------------------
// Optional Text
// -------------------------------------------------------------------------

func validateOptionalText(
	v *validation.Validator,
	field string,
	value *string,
	maximum int,
) {
	if value == nil {
		return
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return
	}

	v.MaxLength(
		field,
		normalized,
		maximum,
	)

	if !utf8.ValidString(normalized) {
		v.Add(
			field,
			"must contain valid UTF-8 text",
		)
	}
}

// -------------------------------------------------------------------------
// Contact Identity
// -------------------------------------------------------------------------

// ValidateContactIdentity validates normalized fields that may participate in
// profile matching.
func ValidateContactIdentity(
	identity ContactIdentity,
) error {
	var v validation.Validator

	validateEmail(
		&v,
		identity.Email,
	)

	validatePhone(
		&v,
		identity.Phone,
	)

	if identity.Email == nil &&
		identity.Phone == nil {
		v.Add(
			"contact",
			"at least one contact identifier is required",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Property-Scoped Lookup
// -------------------------------------------------------------------------

// ValidateLookup validates identifiers required for a property-scoped guest
// retrieval.
func ValidateLookup(
	propertyID identifiers.ID,
	guestID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!guestID.IsZero(),
		"guest_id",
		"is required",
	)

	return v.Error()
}
