package validation

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
)

// Errors contains field-level validation failures.
//
// A field can contain multiple validation messages, although most application
// validation should prefer one clear message per violated rule.
//
// Example:
//
//	{
//	    "check_in": {"must be before check_out"},
//	    "adults":   {"must be at least 1"},
//	}
type Errors map[string][]string

// Validator accumulates validation errors.
//
// The zero value is ready to use:
//
//	var v validation.Validator
//
//	v.Required("name", input.Name)
//	v.MinLength("name", input.Name, 2)
//
//	if err := v.Error(); err != nil {
//	    return err
//	}
type Validator struct {
	errors Errors
}

// Add records a validation failure for a field.
func (v *Validator) Add(
	field string,
	message string,
) {
	field = strings.TrimSpace(field)
	message = strings.TrimSpace(message)

	if field == "" || message == "" {
		return
	}

	v.ensure()

	// Avoid duplicate messages for the same field.
	for _, existing := range v.errors[field] {
		if existing == message {
			return
		}
	}

	v.errors[field] = append(
		v.errors[field],
		message,
	)
}

// AddIf records a validation error when condition is true.
func (v *Validator) AddIf(
	condition bool,
	field string,
	message string,
) {
	if condition {
		v.Add(field, message)
	}
}

// Check records an error when valid is false.
//
// This is useful for domain-specific rules that do not justify adding another
// generic helper to this package.
func (v *Validator) Check(
	valid bool,
	field string,
	message string,
) {
	if !valid {
		v.Add(field, message)
	}
}

// Required validates that a string contains a non-whitespace value.
func (v *Validator) Required(
	field string,
	value string,
) {
	if strings.TrimSpace(value) == "" {
		v.Add(
			field,
			"is required",
		)
	}
}

// MinLength validates the minimum number of Unicode characters in a string.
func (v *Validator) MinLength(
	field string,
	value string,
	minimum int,
) {
	if minimum < 0 {
		minimum = 0
	}

	if utf8.RuneCountInString(value) < minimum {
		v.Add(
			field,
			fmt.Sprintf(
				"must be at least %d characters",
				minimum,
			),
		)
	}
}

// MaxLength validates the maximum number of Unicode characters in a string.
func (v *Validator) MaxLength(
	field string,
	value string,
	maximum int,
) {
	if maximum < 0 {
		maximum = 0
	}

	if utf8.RuneCountInString(value) > maximum {
		v.Add(
			field,
			fmt.Sprintf(
				"must be at most %d characters",
				maximum,
			),
		)
	}
}

// LengthBetween validates a string's Unicode length.
//
// Empty values are not automatically considered invalid. Use Required when a
// field must be present.
func (v *Validator) LengthBetween(
	field string,
	value string,
	minimum int,
	maximum int,
) {
	length := utf8.RuneCountInString(value)

	if length < minimum || length > maximum {
		v.Add(
			field,
			fmt.Sprintf(
				"must be between %d and %d characters",
				minimum,
				maximum,
			),
		)
	}
}

// Email validates a non-empty email address.
//
// Empty values are ignored so optional email fields remain optional. Combine
// this with Required when an email address is mandatory.
func (v *Validator) Email(
	field string,
	value string,
) {
	value = strings.TrimSpace(value)

	if value == "" {
		return
	}

	address, err := mail.ParseAddress(value)
	if err != nil || !strings.EqualFold(address.Address, value) {
		v.Add(
			field,
			"must be a valid email address",
		)
	}
}

// OneOf validates that value is one of the permitted values.
//
// Comparison is case-sensitive because enum values should generally use
// canonical domain representations such as CONFIRMED or CHECKED_IN.
func (v *Validator) OneOf(
	field string,
	value string,
	allowed ...string,
) {
	for _, candidate := range allowed {
		if value == candidate {
			return
		}
	}

	v.Add(
		field,
		"contains an unsupported value",
	)
}

// Matches validates a string against a compiled regular expression.
//
// Empty strings are ignored. Combine with Required if the field is mandatory.
func (v *Validator) Matches(
	field string,
	value string,
	pattern *regexp.Regexp,
	message string,
) {
	if value == "" || pattern == nil {
		return
	}

	if !pattern.MatchString(value) {
		v.Add(
			field,
			message,
		)
	}
}

// IntMin validates that an integer is at least minimum.
func (v *Validator) IntMin(
	field string,
	value int,
	minimum int,
) {
	if value < minimum {
		v.Add(
			field,
			fmt.Sprintf(
				"must be at least %d",
				minimum,
			),
		)
	}
}

// IntMax validates that an integer is at most maximum.
func (v *Validator) IntMax(
	field string,
	value int,
	maximum int,
) {
	if value > maximum {
		v.Add(
			field,
			fmt.Sprintf(
				"must be at most %d",
				maximum,
			),
		)
	}
}

// IntBetween validates that an integer is within the inclusive range.
func (v *Validator) IntBetween(
	field string,
	value int,
	minimum int,
	maximum int,
) {
	if value < minimum || value > maximum {
		v.Add(
			field,
			fmt.Sprintf(
				"must be between %d and %d",
				minimum,
				maximum,
			),
		)
	}
}

// Int64Min validates that an int64 is at least minimum.
//
// This is useful for monetary minor units, counters, and similar values.
func (v *Validator) Int64Min(
	field string,
	value int64,
	minimum int64,
) {
	if value < minimum {
		v.Add(
			field,
			fmt.Sprintf(
				"must be at least %d",
				minimum,
			),
		)
	}
}

// Positive validates that an integer is greater than zero.
func (v *Validator) Positive(
	field string,
	value int,
) {
	if value <= 0 {
		v.Add(
			field,
			"must be greater than zero",
		)
	}
}

// NonNegative validates that an integer is zero or greater.
func (v *Validator) NonNegative(
	field string,
	value int,
) {
	if value < 0 {
		v.Add(
			field,
			"must not be negative",
		)
	}
}

// HasErrors reports whether validation failures have been recorded.
func (v *Validator) HasErrors() bool {
	return v != nil && len(v.errors) > 0
}

// Errors returns a defensive copy of the validation failures.
//
// Callers cannot mutate the Validator's internal state through the returned
// value.
func (v *Validator) Errors() Errors {
	if v == nil || len(v.errors) == 0 {
		return nil
	}

	result := make(
		Errors,
		len(v.errors),
	)

	for field, messages := range v.errors {
		result[field] = append(
			[]string(nil),
			messages...,
		)
	}

	return result
}

// Error converts accumulated validation failures into the platform's
// application error model.
//
// It returns nil when validation has succeeded.
func (v *Validator) Error() error {
	if !v.HasErrors() {
		return nil
	}

	details := make(
		map[string]any,
		len(v.errors),
	)

	for field, messages := range v.errors {
		if len(messages) == 1 {
			details[field] = messages[0]
			continue
		}

		details[field] = append(
			[]string(nil),
			messages...,
		)
	}

	return apperrors.ValidationFailed(
		"request validation failed",
		details,
	)
}

// Reset removes all accumulated errors.
//
// Validators are cheap to create, so most code should simply create a new
// Validator. Reset exists for the few cases where controlled reuse is useful.
func (v *Validator) Reset() {
	if v == nil {
		return
	}

	v.errors = nil
}

func (v *Validator) ensure() {
	if v.errors == nil {
		v.errors = make(Errors)
	}
}
