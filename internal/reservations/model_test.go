package reservations

import (
	"strings"
	"testing"
)

func TestValidateGuestTravelCountries(t *testing.T) {
	from := "South Africa"
	to := "Botswana"

	if err := ValidateGuest(Guest{
		FirstName:         "Amina",
		LastName:          "Guest",
		TravelFromCountry: &from,
		TravelToCountry:   &to,
	}); err != nil {
		t.Fatalf("valid guest travel countries were rejected: %v", err)
	}

	tooLong := strings.Repeat("x", maxGuestCountryLength+1)

	if err := ValidateGuest(Guest{
		FirstName:         "Amina",
		LastName:          "Guest",
		TravelFromCountry: &tooLong,
	}); err == nil {
		t.Fatal("expected an overlong travel country to be rejected")
	}
}
