package properties

import (
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxPropertyNameLength        = 200
	maxPropertySlugLength        = 200
	maxPropertyDescriptionLength = 5000

	maxPropertyEmailLength   = 320
	maxPropertyPhoneLength   = 32
	maxPropertyWebsiteLength = 2048

	maxAddressLineLength = 200
	maxCityLength        = 120
	maxRegionLength      = 120
	maxPostalCodeLength  = 32

	maxTimezoneLength = 100

	maxPolicyLength = 10000

	maxAmenityNameLength        = 120
	maxAmenityCodeLength        = 100
	maxAmenityDescriptionLength = 2000

	maxImageObjectKeyLength = 2048
	maxImageAltTextLength   = 250

	maximumGuestAge = 120
)

var (
	propertySlugPattern = regexp.MustCompile(
		`^[a-z0-9]+(?:-[a-z0-9]+)*$`,
	)

	currencyPattern = regexp.MustCompile(
		`^[A-Z]{3}$`,
	)

	countryCodePattern = regexp.MustCompile(
		`^[A-Z]{2}$`,
	)

	amenityCodePattern = regexp.MustCompile(
		`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`,
	)

	phonePattern = regexp.MustCompile(
		`^\+?[0-9][0-9 ()-]*$`,
	)
)

// ValidateNewProperty validates a property before creation.
func ValidateNewProperty(
	input NewProperty,
) error {
	var v validation.Validator

	validatePropertyID(
		&v,
		input.ID,
	)

	validatePropertyName(
		&v,
		input.Name,
	)

	validatePropertySlug(
		&v,
		input.Slug,
	)

	validateDescription(
		&v,
		input.Description,
	)

	validateStatus(
		&v,
		input.Status,
	)

	validateContact(
		&v,
		input.Contact,
	)

	validateAddress(
		&v,
		input.Address,
	)

	validateTimezone(
		&v,
		input.Timezone,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	validateOperatingTimes(
		&v,
		input.CheckInTime,
		input.CheckOutTime,
	)

	validatePolicies(
		&v,
		input.Policies,
	)

	validateMinimumGuestAge(
		&v,
		input.MinimumGuestAge,
	)

	return v.Error()
}

// ValidateUpdateProperty validates mutable property configuration.
func ValidateUpdateProperty(
	input UpdateProperty,
) error {
	var v validation.Validator

	validatePropertyName(
		&v,
		input.Name,
	)

	validatePropertySlug(
		&v,
		input.Slug,
	)

	validateDescription(
		&v,
		input.Description,
	)

	validateContact(
		&v,
		input.Contact,
	)

	validateAddress(
		&v,
		input.Address,
	)

	validateTimezone(
		&v,
		input.Timezone,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	validateOperatingTimes(
		&v,
		input.CheckInTime,
		input.CheckOutTime,
	)

	validatePolicies(
		&v,
		input.Policies,
	)

	validateMinimumGuestAge(
		&v,
		input.MinimumGuestAge,
	)

	return v.Error()
}

// ValidateStatus validates a property lifecycle status.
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

// ValidateNewAmenity validates a property amenity before creation.
func ValidateNewAmenity(
	input NewAmenity,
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

	validateAmenityName(
		&v,
		input.Name,
	)

	validateAmenityCode(
		&v,
		input.Code,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxAmenityDescriptionLength,
	)

	return v.Error()
}

// ValidateUpdateAmenity validates mutable amenity information.
func ValidateUpdateAmenity(
	input UpdateAmenity,
) error {
	var v validation.Validator

	validateAmenityName(
		&v,
		input.Name,
	)

	validateAmenityCode(
		&v,
		input.Code,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxAmenityDescriptionLength,
	)

	return v.Error()
}

// ValidateNewImage validates property-image metadata before persistence.
func ValidateNewImage(
	input NewImage,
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

	validateImageObjectKey(
		&v,
		input.ObjectKey,
	)

	validateImageAltText(
		&v,
		input.AltText,
	)

	v.NonNegative(
		"sort_order",
		input.SortOrder,
	)

	return v.Error()
}

// ValidateUpdateImage validates mutable property-image metadata.
func ValidateUpdateImage(
	input UpdateImage,
) error {
	var v validation.Validator

	validateImageAltText(
		&v,
		input.AltText,
	)

	v.NonNegative(
		"sort_order",
		input.SortOrder,
	)

	return v.Error()
}

func validatePropertyID(
	v *validation.Validator,
	id interface {
		IsZero() bool
	},
) {
	v.Check(
		!id.IsZero(),
		"id",
		"is required",
	)
}

func validatePropertyName(
	v *validation.Validator,
	name string,
) {
	name = strings.TrimSpace(name)

	v.Required(
		"name",
		name,
	)

	if name == "" {
		return
	}

	v.MaxLength(
		"name",
		name,
		maxPropertyNameLength,
	)
}

func validatePropertySlug(
	v *validation.Validator,
	slug string,
) {
	slug = NormalizeSlug(slug)

	v.Required(
		"slug",
		slug,
	)

	if slug == "" {
		return
	}

	v.MaxLength(
		"slug",
		slug,
		maxPropertySlugLength,
	)

	v.Matches(
		"slug",
		slug,
		propertySlugPattern,
		"must contain lowercase letters, numbers, and single hyphen separators only",
	)
}

func validateDescription(
	v *validation.Validator,
	description *string,
) {
	validateOptionalText(
		v,
		"description",
		description,
		maxPropertyDescriptionLength,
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

func validateContact(
	v *validation.Validator,
	contact Contact,
) {
	if contact.Email != nil {
		email := strings.TrimSpace(
			*contact.Email,
		)

		if email != "" {
			v.MaxLength(
				"email",
				email,
				maxPropertyEmailLength,
			)

			v.Email(
				"email",
				email,
			)
		}
	}

	if contact.Phone != nil {
		phone := strings.TrimSpace(
			*contact.Phone,
		)

		if phone != "" {
			v.MaxLength(
				"phone",
				phone,
				maxPropertyPhoneLength,
			)

			v.Matches(
				"phone",
				phone,
				phonePattern,
				"must be a valid phone number",
			)
		}
	}

	if contact.WebsiteURL != nil {
		website := strings.TrimSpace(
			*contact.WebsiteURL,
		)

		if website != "" {
			v.MaxLength(
				"website_url",
				website,
				maxPropertyWebsiteLength,
			)

			if !validHTTPURL(website) {
				v.Add(
					"website_url",
					"must be a valid http or https URL",
				)
			}
		}
	}
}

func validateAddress(
	v *validation.Validator,
	address Address,
) {
	validateOptionalFieldLength(
		v,
		"address_line1",
		address.Line1,
		maxAddressLineLength,
	)

	validateOptionalFieldLength(
		v,
		"address_line2",
		address.Line2,
		maxAddressLineLength,
	)

	validateOptionalFieldLength(
		v,
		"city",
		address.City,
		maxCityLength,
	)

	validateOptionalFieldLength(
		v,
		"region",
		address.Region,
		maxRegionLength,
	)

	validateOptionalFieldLength(
		v,
		"postal_code",
		address.PostalCode,
		maxPostalCodeLength,
	)

	if address.CountryCode != nil {
		countryCode := NormalizeCountryCode(
			*address.CountryCode,
		)

		if countryCode != "" {
			v.Matches(
				"country_code",
				countryCode,
				countryCodePattern,
				"must be a two-letter country code",
			)
		}
	}
}

func validateTimezone(
	v *validation.Validator,
	timezone string,
) {
	timezone = strings.TrimSpace(timezone)

	v.Required(
		"timezone",
		timezone,
	)

	if timezone == "" {
		return
	}

	v.MaxLength(
		"timezone",
		timezone,
		maxTimezoneLength,
	)

	if _, err := time.LoadLocation(
		timezone,
	); err != nil {
		v.Add(
			"timezone",
			"must be a valid IANA timezone",
		)
	}
}

func validateCurrency(
	v *validation.Validator,
	currency string,
) {
	currency = NormalizeCurrency(currency)

	v.Required(
		"currency",
		currency,
	)

	if currency == "" {
		return
	}

	v.Matches(
		"currency",
		currency,
		currencyPattern,
		"must be a three-letter uppercase currency code",
	)
}

func validateOperatingTimes(
	v *validation.Validator,
	checkIn time.Time,
	checkOut time.Time,
) {
	if checkIn.IsZero() {
		v.Add(
			"check_in_time",
			"is required",
		)
	}

	if checkOut.IsZero() {
		v.Add(
			"check_out_time",
			"is required",
		)
	}

	// We do not enforce check-in < check-out here.
	//
	// These are independent wall-clock times on hotel operating days. A hotel
	// could legitimately configure policies that cross midnight, so ordering
	// alone is not a universally valid invariant.
}

func validatePolicies(
	v *validation.Validator,
	policies Policies,
) {
	validateOptionalText(
		v,
		"check_in_policy",
		policies.CheckIn,
		maxPolicyLength,
	)

	validateOptionalText(
		v,
		"check_out_policy",
		policies.CheckOut,
		maxPolicyLength,
	)

	validateOptionalText(
		v,
		"cancellation_policy",
		policies.Cancellation,
		maxPolicyLength,
	)
}

func validateMinimumGuestAge(
	v *validation.Validator,
	age *int,
) {
	if age == nil {
		return
	}

	v.IntBetween(
		"minimum_guest_age",
		*age,
		0,
		maximumGuestAge,
	)
}

func validateAmenityName(
	v *validation.Validator,
	name string,
) {
	name = strings.TrimSpace(name)

	v.Required(
		"name",
		name,
	)

	if name == "" {
		return
	}

	v.MaxLength(
		"name",
		name,
		maxAmenityNameLength,
	)
}

func validateAmenityCode(
	v *validation.Validator,
	code string,
) {
	code = NormalizeAmenityCode(code)

	v.Required(
		"code",
		code,
	)

	if code == "" {
		return
	}

	v.MaxLength(
		"code",
		code,
		maxAmenityCodeLength,
	)

	v.Matches(
		"code",
		code,
		amenityCodePattern,
		"must contain lowercase letters, numbers, dots, underscores, or hyphen separators",
	)
}

func validateImageObjectKey(
	v *validation.Validator,
	objectKey string,
) {
	objectKey = strings.TrimSpace(
		objectKey,
	)

	v.Required(
		"object_key",
		objectKey,
	)

	if objectKey == "" {
		return
	}

	v.MaxLength(
		"object_key",
		objectKey,
		maxImageObjectKeyLength,
	)
}

func validateImageAltText(
	v *validation.Validator,
	altText *string,
) {
	validateOptionalFieldLength(
		v,
		"alt_text",
		altText,
		maxImageAltTextLength,
	)
}

func validateOptionalText(
	v *validation.Validator,
	field string,
	value *string,
	maximum int,
) {
	validateOptionalFieldLength(
		v,
		field,
		value,
		maximum,
	)
}

func validateOptionalFieldLength(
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
}

func validHTTPURL(
	value string,
) bool {
	parsed, err := url.ParseRequestURI(
		value,
	)
	if err != nil {
		return false
	}

	if parsed.Scheme != "http" &&
		parsed.Scheme != "https" {
		return false
	}

	return parsed.Host != ""
}
