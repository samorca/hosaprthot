package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/demo"
	"github.com/samorca/gcirh/internal/notifications"
	"github.com/samorca/gcirh/internal/payments"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/properties"
	"github.com/samorca/gcirh/internal/reservations"
)

type reservationPaymentWorkflow struct {
	db           database.Querier
	reservations *reservations.Service
	payments     *payments.Service
}

func (w reservationPaymentWorkflow) StartPublicCheckout(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) (reservations.PublicCheckoutResult, error) {
	isDemo, err := demo.IsShowcase(ctx, w.db, propertyID)
	if err != nil {
		return reservations.PublicCheckoutResult{}, err
	}
	if isDemo {
		reservation, err := w.reservations.Get(ctx, propertyID, reservationID)
		if err != nil {
			return reservations.PublicCheckoutResult{}, err
		}
		key := "demo-reservation-payment:" + reservation.ID.String()
		description := "Simulated demo payment for reservation " + reservation.ConfirmationCode
		provider := "DEMO"
		reference := reservation.ID.String()
		payment, err := w.payments.CreatePayment(ctx, propertyID, payments.CreatePaymentInput{
			ReservationID: &reservation.ID, Method: payments.MethodCard,
			Currency: reservation.Currency, AmountMinor: reservation.AccommodationTotal.MinorUnits,
			IdempotencyKey: &key, Description: &description,
		})
		if err != nil {
			return reservations.PublicCheckoutResult{}, err
		}
		if payment.Status == payments.StatusPending {
			payment, err = w.payments.StartPayment(ctx, propertyID, payment.ID, payments.StartPaymentInput{
				Provider: &provider, ProviderPaymentID: &reference,
			})
			if err != nil {
				return reservations.PublicCheckoutResult{}, err
			}
		}
		if payment.Status == payments.StatusProcessing {
			payment, err = w.payments.SucceedPayment(ctx, propertyID, payment.ID, payments.SucceedPaymentInput{
				Provider: &provider, ProviderPaymentID: &reference,
			})
			if err != nil {
				return reservations.PublicCheckoutResult{}, err
			}
		}
		if payment.Status != payments.StatusSucceeded {
			return reservations.PublicCheckoutResult{}, fmt.Errorf("simulated payment has status %s", payment.Status)
		}
		if reservation.Status != reservations.StatusConfirmed {
			if _, err := w.reservations.Confirm(ctx, propertyID, reservationID); err != nil {
				return reservations.PublicCheckoutResult{}, err
			}
		}
		return reservations.PublicCheckoutResult{Status: "simulated"}, nil
	}

	payment, _, err := w.CreateReservationPaymentLink(ctx, propertyID, reservationID, "PAYSTACK", "")
	if err != nil {
		return reservations.PublicCheckoutResult{}, err
	}
	if payment.CheckoutURL == nil {
		return reservations.PublicCheckoutResult{}, errors.New("payment provider did not return a checkout URL")
	}
	checkoutURL, err := url.Parse(*payment.CheckoutURL)
	if err != nil || checkoutURL.Scheme != "https" || checkoutURL.Host == "" || checkoutURL.User != nil {
		return reservations.PublicCheckoutResult{}, errors.New("payment provider returned an invalid checkout URL")
	}
	return reservations.PublicCheckoutResult{Status: "redirect", CheckoutURL: checkoutURL.String()}, nil
}

func (w reservationPaymentWorkflow) CreateReservationPaymentLink(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	provider string,
	customerEmail string,
) (*payments.Payment, string, error) {
	reservation, err := w.reservations.Get(ctx, propertyID, reservationID)
	if err != nil {
		return nil, "", err
	}
	if !reservation.IsPending() {
		return nil, "", fmt.Errorf("reservation %s is not pending", reservationID.String())
	}
	if reservation.HoldExpiresAt != nil &&
		!reservation.HoldExpiresAt.After(time.Now().UTC()) {
		return nil, "", errors.New("reservation payment hold has expired")
	}
	customerEmail = strings.TrimSpace(customerEmail)
	if customerEmail == "" && reservation.Guest.Email != nil {
		customerEmail = strings.TrimSpace(*reservation.Guest.Email)
	}
	if customerEmail == "" {
		return nil, "", errors.New("reservation guest email is required for payment")
	}

	if err := demo.RequireExternalServicesAllowed(ctx, w.db, propertyID); err != nil {
		return nil, "", err
	}

	idempotencyKey := "reservation-payment:" + reservation.ID.String()
	description := "Reservation " + reservation.ConfirmationCode
	payment, err := w.payments.CreatePayment(
		ctx,
		propertyID,
		payments.CreatePaymentInput{
			ReservationID:  &reservation.ID,
			Method:         payments.MethodCard,
			Currency:       reservation.Currency,
			AmountMinor:    reservation.AccommodationTotal.MinorUnits,
			IdempotencyKey: &idempotencyKey,
			Description:    &description,
		},
	)
	if err != nil {
		return nil, "", err
	}
	processed, err := w.payments.ProcessWithProviderOptions(
		ctx,
		propertyID,
		payment.ID,
		provider,
		nil,
		payments.ProviderCheckoutOptions{
			CustomerEmail: customerEmail,
		},
	)
	if err != nil {
		return nil, "", err
	}
	return processed, customerEmail, nil
}

type reservationPaymentConfirmer struct {
	service       *reservations.Service
	notifications *notifications.Service
	properties    *properties.Service
}

func (c reservationPaymentConfirmer) ConfirmPaymentReservation(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) error {
	reservation, err := c.service.Get(ctx, propertyID, reservationID)
	if err != nil {
		return err
	}
	if reservation.Status == reservations.StatusConfirmed {
		return c.enqueueConfirmation(ctx, *reservation)
	}
	if reservation.Status != reservations.StatusPending {
		return fmt.Errorf(
			"paid reservation %s cannot be confirmed from status %s",
			reservationID.String(),
			reservation.Status,
		)
	}
	if _, err := c.service.Confirm(ctx, propertyID, reservationID); err != nil {
		latest, readErr := c.service.Get(ctx, propertyID, reservationID)
		if readErr == nil && latest.Status == reservations.StatusConfirmed {
			return c.enqueueConfirmation(ctx, *latest)
		}
		return err
	}
	confirmed, err := c.service.Get(ctx, propertyID, reservationID)
	if err != nil {
		return err
	}
	return c.enqueueConfirmation(ctx, *confirmed)
}

func (c reservationPaymentConfirmer) enqueueConfirmation(
	ctx context.Context,
	reservation reservations.Reservation,
) error {
	if c.notifications == nil {
		return errors.New("reservation confirmation email service is not configured")
	}
	if reservation.Guest.Email == nil {
		return errors.New("reservation guest email is required for confirmation")
	}
	if err := c.notifications.EnqueueReservationConfirmation(
		ctx,
		reservation.PropertyID,
		reservation.ID,
		reservation.ConfirmationCode,
		*reservation.Guest.Email,
	); err != nil {
		return err
	}
	if c.properties == nil {
		return errors.New("property service is not configured for reservation communications")
	}
	property, err := c.properties.GetByID(ctx, reservation.PropertyID)
	if err != nil {
		return err
	}
	location, err := time.LoadLocation(property.Timezone)
	if err != nil {
		return fmt.Errorf("load property timezone: %w", err)
	}
	checkInDate := reservation.Stay.CheckIn.UTC()
	checkIn := time.Date(
		checkInDate.Year(),
		checkInDate.Month(),
		checkInDate.Day(),
		property.CheckInTime.Hour(),
		property.CheckInTime.Minute(),
		0,
		0,
		location,
	)
	return errors.Join(
		c.notifications.EnqueueReservationReminder(
			ctx,
			reservation.PropertyID,
			reservation.ID,
			reservation.ConfirmationCode,
			*reservation.Guest.Email,
			checkIn,
			checkIn.Add(-24*time.Hour).In(time.UTC),
		),
		c.notifications.EnqueueCheckInCommunication(
			ctx,
			reservation.PropertyID,
			reservation.ID,
			reservation.ConfirmationCode,
			*reservation.Guest.Email,
			checkIn,
			checkIn.Add(-2*time.Hour).In(time.UTC),
		),
	)
}
