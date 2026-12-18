package users

import (
	"regexp"
	"strings"

	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxUserEmailLength = 320

	minUserNameLength = 1
	maxUserNameLength = 100

	maxUserPhoneLength = 32

	// PasswordHash is intentionally given a generous upper bound because the
	// exact encoded size depends on the password hashing algorithm selected by
	// the authentication domain.
	maxPasswordHashLength = 1024
)

// phonePattern deliberately accepts an international-friendly subset without
// attempting to determine whether a telephone number actually exists.
//
// Canonical phone-number handling can later be introduced if the product
// requirements require country-aware validation/normalization.
var phonePattern = regexp.MustCompile(`^\+?[0-9][0-9 ()-]*$`)

// ValidateNewUser validates a user before persistence.
//
// PasswordHash is expected to already contain a securely generated password
// hash. Plaintext password validation belongs to the authentication domain.
func ValidateNewUser(
	input NewUser,
) error {
	var v validation.Validator

	validateID(
		&v,
		input,
	)

	validateEmail(
		&v,
		input.Email,
	)

	validatePasswordHash(
		&v,
		input.PasswordHash,
	)

	validateName(
		&v,
		"first_name",
		input.FirstName,
	)

	validateName(
		&v,
		"last_name",
		input.LastName,
	)

	validatePhone(
		&v,
		input.Phone,
	)

	validateStatus(
		&v,
		input.Status,
	)

	return v.Error()
}

// ValidateUpdateProfile validates mutable profile information.
//
// Account status and credentials are intentionally excluded because they use
// separate service operations.
func ValidateUpdateProfile(
	input UpdateProfile,
) error {
	var v validation.Validator

	validateName(
		&v,
		"first_name",
		input.FirstName,
	)

	validateName(
		&v,
		"last_name",
		input.LastName,
	)

	validatePhone(
		&v,
		input.Phone,
	)

	return v.Error()
}

// ValidateStatus validates an account status supplied to a lifecycle
// operation.
func ValidateStatus(
	status Status,
) error {
	var v validation.Validator

	validateStatus(
		&v,
		status,
	)

	return v.Error()
}

// ValidatePasswordHash validates a newly calculated password hash before it is
// written to the user record.
//
// This validates the storage value only. It does not validate password
// strength, password history, or the hashing algorithm.
func ValidatePasswordHash(
	passwordHash string,
) error {
	var v validation.Validator

	validatePasswordHash(
		&v,
		passwordHash,
	)

	return v.Error()
}

// ValidateEmail validates an email supplied to a users-domain operation.
func ValidateEmail(
	email string,
) error {
	var v validation.Validator

	validateEmail(
		&v,
		email,
	)

	return v.Error()
}

func validateID(
	v *validation.Validator,
	input NewUser,
) {
	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)
}

func validateEmail(
	v *validation.Validator,
	email string,
) {
	email = strings.TrimSpace(email)

	v.Required(
		"email",
		email,
	)

	if email == "" {
		return
	}

	v.MaxLength(
		"email",
		email,
		maxUserEmailLength,
	)

	v.Email(
		"email",
		email,
	)
}

func validatePasswordHash(
	v *validation.Validator,
	passwordHash string,
) {
	passwordHash = strings.TrimSpace(
		passwordHash,
	)

	v.Required(
		"password_hash",
		passwordHash,
	)

	if passwordHash == "" {
		return
	}

	v.MaxLength(
		"password_hash",
		passwordHash,
		maxPasswordHashLength,
	)
}

func validateName(
	v *validation.Validator,
	field string,
	value string,
) {
	value = strings.TrimSpace(value)

	v.Required(
		field,
		value,
	)

	if value == "" {
		return
	}

	v.LengthBetween(
		field,
		value,
		minUserNameLength,
		maxUserNameLength,
	)
}

func validatePhone(
	v *validation.Validator,
	phone *string,
) {
	if phone == nil {
		return
	}

	value := strings.TrimSpace(
		*phone,
	)

	// An explicitly empty phone number is treated the same as no phone number.
	// The repository normalizes it to NULL.
	if value == "" {
		return
	}

	v.MaxLength(
		"phone",
		value,
		maxUserPhoneLength,
	)

	v.Matches(
		"phone",
		value,
		phonePattern,
		"must be a valid phone number",
	)
}

func validateStatus(
	v *validation.Validator,
	status Status,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}
