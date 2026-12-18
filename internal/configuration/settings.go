package configuration

import (
	"fmt"
	"net/mail"
	"strings"
)

type Settings struct {
	Reservation        *ReservationSettings        `json:"reservation,omitempty"`
	Tax                *TaxSettings                `json:"tax,omitempty"`
	GuestCommunication *GuestCommunicationSettings `json:"guest_communication,omitempty"`
	Housekeeping       *HousekeepingSettings       `json:"housekeeping,omitempty"`
}

type ReservationSettings struct {
	ConfirmationRequired    *bool   `json:"confirmation_required,omitempty"`
	CancellationWindowHours *int    `json:"cancellation_window_hours,omitempty"`
	CancellationPolicy      *string `json:"cancellation_policy,omitempty"`
}

type TaxSettings struct {
	Enabled          *bool `json:"enabled,omitempty"`
	RateBasisPoints  *int  `json:"rate_basis_points,omitempty"`
	PricesIncludeTax *bool `json:"prices_include_tax,omitempty"`
}

type GuestCommunicationSettings struct {
	ConfirmationEmailEnabled *bool   `json:"confirmation_email_enabled,omitempty"`
	PreArrivalHours          *int    `json:"pre_arrival_hours,omitempty"`
	SenderName               *string `json:"sender_name,omitempty"`
	ReplyToEmail             *string `json:"reply_to_email,omitempty"`
}

type HousekeepingSettings struct {
	CheckoutCleanRequired     *bool     `json:"checkout_clean_required,omitempty"`
	StayoverCleanIntervalDays *int      `json:"stayover_clean_interval_days,omitempty"`
	InspectionRequired        *bool     `json:"inspection_required,omitempty"`
	Standards                 *[]string `json:"standards,omitempty"`
}

type Resolved struct {
	Settings Settings          `json:"settings"`
	Sources  map[string]string `json:"sources"`
}

func Validate(settings Settings) error {
	if settings.Reservation != nil {
		if value := settings.Reservation.CancellationWindowHours; value != nil &&
			(*value < 0 || *value > 8760) {
			return fmt.Errorf("reservation.cancellation_window_hours must be between 0 and 8760")
		}
		if value := settings.Reservation.CancellationPolicy; value != nil && len(*value) > 4000 {
			return fmt.Errorf("reservation.cancellation_policy must be 4000 characters or fewer")
		}
	}
	if settings.Tax != nil {
		if value := settings.Tax.RateBasisPoints; value != nil &&
			(*value < 0 || *value > 10000) {
			return fmt.Errorf("tax.rate_basis_points must be between 0 and 10000")
		}
	}
	if settings.GuestCommunication != nil {
		if value := settings.GuestCommunication.PreArrivalHours; value != nil &&
			(*value < 0 || *value > 8760) {
			return fmt.Errorf("guest_communication.pre_arrival_hours must be between 0 and 8760")
		}
		if value := settings.GuestCommunication.SenderName; value != nil && len(*value) > 200 {
			return fmt.Errorf("guest_communication.sender_name must be 200 characters or fewer")
		}
		if value := settings.GuestCommunication.ReplyToEmail; value != nil && *value != "" {
			address, err := mail.ParseAddress(*value)
			if err != nil || address.Address != *value || len(*value) > 254 {
				return fmt.Errorf("guest_communication.reply_to_email must be a valid email address")
			}
		}
	}
	if settings.Housekeeping != nil {
		if value := settings.Housekeeping.StayoverCleanIntervalDays; value != nil &&
			(*value < 0 || *value > 365) {
			return fmt.Errorf("housekeeping.stayover_clean_interval_days must be between 0 and 365")
		}
		if value := settings.Housekeeping.Standards; value != nil {
			if len(*value) > 100 {
				return fmt.Errorf("housekeeping.standards must contain no more than 100 items")
			}
			for i, standard := range *value {
				if len(standard) == 0 || len(standard) > 500 {
					return fmt.Errorf("housekeeping.standards[%d] must be between 1 and 500 characters", i)
				}
			}
		}
	}
	return nil
}

func Normalize(settings Settings) Settings {
	result := settings
	if settings.Reservation != nil {
		value := *settings.Reservation
		value.CancellationPolicy = normalizeStringPointer(value.CancellationPolicy)
		result.Reservation = &value
	}
	if settings.GuestCommunication != nil {
		value := *settings.GuestCommunication
		value.SenderName = normalizeStringPointer(value.SenderName)
		value.ReplyToEmail = normalizeStringPointer(value.ReplyToEmail)
		if value.ReplyToEmail != nil {
			normalized := strings.ToLower(*value.ReplyToEmail)
			value.ReplyToEmail = &normalized
		}
		result.GuestCommunication = &value
	}
	if settings.Housekeeping != nil {
		value := *settings.Housekeeping
		if value.Standards != nil {
			items := make([]string, len(*value.Standards))
			for i, item := range *value.Standards {
				items[i] = strings.TrimSpace(item)
			}
			value.Standards = &items
		}
		result.Housekeeping = &value
	}
	return result
}

func Resolve(organization, brand, property Settings) Resolved {
	result := Settings{}
	sources := make(map[string]string)
	overlay(&result, organization, "organization", sources)
	overlay(&result, brand, "brand", sources)
	overlay(&result, property, "property", sources)
	return Resolved{Settings: result, Sources: sources}
}

func overlay(target *Settings, source Settings, sourceName string, sources map[string]string) {
	if source.Reservation != nil {
		if target.Reservation == nil {
			target.Reservation = &ReservationSettings{}
		}
		assign(&target.Reservation.ConfirmationRequired, source.Reservation.ConfirmationRequired, "reservation.confirmation_required", sourceName, sources)
		assign(&target.Reservation.CancellationWindowHours, source.Reservation.CancellationWindowHours, "reservation.cancellation_window_hours", sourceName, sources)
		assign(&target.Reservation.CancellationPolicy, source.Reservation.CancellationPolicy, "reservation.cancellation_policy", sourceName, sources)
	}
	if source.Tax != nil {
		if target.Tax == nil {
			target.Tax = &TaxSettings{}
		}
		assign(&target.Tax.Enabled, source.Tax.Enabled, "tax.enabled", sourceName, sources)
		assign(&target.Tax.RateBasisPoints, source.Tax.RateBasisPoints, "tax.rate_basis_points", sourceName, sources)
		assign(&target.Tax.PricesIncludeTax, source.Tax.PricesIncludeTax, "tax.prices_include_tax", sourceName, sources)
	}
	if source.GuestCommunication != nil {
		if target.GuestCommunication == nil {
			target.GuestCommunication = &GuestCommunicationSettings{}
		}
		assign(&target.GuestCommunication.ConfirmationEmailEnabled, source.GuestCommunication.ConfirmationEmailEnabled, "guest_communication.confirmation_email_enabled", sourceName, sources)
		assign(&target.GuestCommunication.PreArrivalHours, source.GuestCommunication.PreArrivalHours, "guest_communication.pre_arrival_hours", sourceName, sources)
		assign(&target.GuestCommunication.SenderName, source.GuestCommunication.SenderName, "guest_communication.sender_name", sourceName, sources)
		assign(&target.GuestCommunication.ReplyToEmail, source.GuestCommunication.ReplyToEmail, "guest_communication.reply_to_email", sourceName, sources)
	}
	if source.Housekeeping != nil {
		if target.Housekeeping == nil {
			target.Housekeeping = &HousekeepingSettings{}
		}
		assign(&target.Housekeeping.CheckoutCleanRequired, source.Housekeeping.CheckoutCleanRequired, "housekeeping.checkout_clean_required", sourceName, sources)
		assign(&target.Housekeeping.StayoverCleanIntervalDays, source.Housekeeping.StayoverCleanIntervalDays, "housekeeping.stayover_clean_interval_days", sourceName, sources)
		assign(&target.Housekeeping.InspectionRequired, source.Housekeeping.InspectionRequired, "housekeeping.inspection_required", sourceName, sources)
		assign(&target.Housekeeping.Standards, source.Housekeeping.Standards, "housekeeping.standards", sourceName, sources)
	}
}

func assign[T any](target **T, value *T, field, sourceName string, sources map[string]string) {
	if value == nil {
		return
	}
	copied := *value
	*target = &copied
	sources[field] = sourceName
}

func normalizeStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	normalized := strings.TrimSpace(*value)
	return &normalized
}
