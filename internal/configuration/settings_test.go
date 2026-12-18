package configuration

import "testing"

func TestResolveAppliesOrganizationBrandAndPropertyPrecedencePerField(t *testing.T) {
	organizationConfirmation := true
	brandConfirmation := false
	orgTaxEnabled := true
	orgTaxRate := 1500
	brandTaxRate := 1700
	propertyTaxEnabled := false
	organization := Settings{
		Reservation: &ReservationSettings{
			ConfirmationRequired: &organizationConfirmation,
		},
		Tax: &TaxSettings{
			Enabled:         &orgTaxEnabled,
			RateBasisPoints: &orgTaxRate,
		},
	}
	brand := Settings{
		Reservation: &ReservationSettings{
			ConfirmationRequired: &brandConfirmation,
		},
		Tax: &TaxSettings{RateBasisPoints: &brandTaxRate},
	}
	property := Settings{
		Tax: &TaxSettings{Enabled: &propertyTaxEnabled},
	}

	resolved := Resolve(organization, brand, property)
	if resolved.Settings.Reservation == nil ||
		resolved.Settings.Reservation.ConfirmationRequired == nil ||
		*resolved.Settings.Reservation.ConfirmationRequired {
		t.Fatal("brand should override organization reservation setting")
	}
	if resolved.Settings.Tax == nil ||
		resolved.Settings.Tax.Enabled == nil ||
		*resolved.Settings.Tax.Enabled {
		t.Fatal("property should override inherited tax setting")
	}
	if resolved.Settings.Tax.RateBasisPoints == nil ||
		*resolved.Settings.Tax.RateBasisPoints != brandTaxRate {
		t.Fatal("brand should override only the tax rate while retaining sibling settings")
	}
	if resolved.Sources["reservation.confirmation_required"] != "brand" ||
		resolved.Sources["tax.enabled"] != "property" ||
		resolved.Sources["tax.rate_basis_points"] != "brand" {
		t.Fatalf("unexpected configuration sources: %#v", resolved.Sources)
	}
}

func TestValidateRejectsInvalidTaxAndCommunicationSettings(t *testing.T) {
	rate := 10001
	email := "not-an-email"
	err := Validate(Settings{
		Tax: &TaxSettings{RateBasisPoints: &rate},
		GuestCommunication: &GuestCommunicationSettings{
			ReplyToEmail: &email,
		},
	})
	if err == nil {
		t.Fatal("Validate() accepted invalid tax and email configuration")
	}
}
