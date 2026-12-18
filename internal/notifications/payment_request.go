package notifications

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/payments"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

func (s *Service) EnqueuePaymentRequest(
	ctx context.Context,
	payment *payments.Payment,
	email string,
) error {
	if payment == nil {
		return errors.New("payment is required")
	}

	if payment.CheckoutURL == nil ||
		strings.TrimSpace(*payment.CheckoutURL) == "" {
		return errors.New("payment checkout URL is required")
	}
	email = strings.TrimSpace(email)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return errors.New("valid payment recipient email is required")
	}

	subject := "Complete your hotel payment"
	body := fmt.Sprintf(
		"Please complete your payment using the secure link below:\n\n%s\n\nPayment reference: %s\n",
		strings.TrimSpace(*payment.CheckoutURL),
		payment.ID.String(),
	)
	idempotencyKey := "payment-request:" + payment.ID.String()

	_, err = s.CreateNotification(
		ctx,
		CreateNotificationInput{
			PropertyID: &payment.PropertyID,
			Channel:    ChannelEmail,
			Recipient: Recipient{
				Address: email,
			},
			Message: RenderedMessage{
				Subject:  &subject,
				TextBody: body,
			},
			Resource: &Resource{
				Type: "payment",
				ID:   payment.ID.String(),
			},
			IdempotencyKey: &idempotencyKey,
			Metadata: Metadata{
				"event":      "payment_request",
				"payment_id": payment.ID.String(),
			},
		},
	)
	return err
}

func (s *Service) EnqueueReservationConfirmation(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	confirmationCode string,
	email string,
) error {
	email = strings.TrimSpace(email)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return errors.New("valid reservation confirmation email is required")
	}
	subject := "Your hotel reservation is confirmed"
	body := fmt.Sprintf(
		"Your reservation is confirmed.\n\nConfirmation code: %s\n",
		strings.TrimSpace(confirmationCode),
	)
	idempotencyKey := "reservation-confirmation:" + reservationID.String()
	_, err = s.CreateNotification(ctx, CreateNotificationInput{
		PropertyID: &propertyID,
		Channel:    ChannelEmail,
		Recipient:  Recipient{Address: email},
		Message: RenderedMessage{
			Subject:  &subject,
			TextBody: body,
		},
		Resource: &Resource{
			Type: "reservation",
			ID:   reservationID.String(),
		},
		IdempotencyKey: &idempotencyKey,
		Metadata: Metadata{
			"event":          "reservation_confirmed",
			"reservation_id": reservationID.String(),
		},
	})
	return err
}

func (s *Service) EnqueueReservationReminder(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	confirmationCode string,
	email string,
	checkIn time.Time,
	scheduledAt time.Time,
) error {
	return s.enqueueReservationCommunication(
		ctx,
		propertyID,
		reservationID,
		email,
		"reservation_reminder",
		"Your upcoming hotel stay",
		fmt.Sprintf(
			"Reminder: your reservation %s is scheduled to check in on %s.\n",
			strings.TrimSpace(confirmationCode),
			checkIn.Format("Monday, 02 January 2006 at 15:04 MST"),
		),
		scheduledAt,
	)
}

func (s *Service) EnqueueCheckInCommunication(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	confirmationCode string,
	email string,
	checkIn time.Time,
	scheduledAt time.Time,
) error {
	return s.enqueueReservationCommunication(
		ctx,
		propertyID,
		reservationID,
		email,
		"reservation_check_in",
		"Your hotel check-in information",
		fmt.Sprintf(
			"We look forward to welcoming you. Your reservation %s is scheduled to check in on %s.\n",
			strings.TrimSpace(confirmationCode),
			checkIn.Format("Monday, 02 January 2006 at 15:04 MST"),
		),
		scheduledAt,
	)
}

func (s *Service) enqueueReservationCommunication(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	email string,
	event string,
	subject string,
	body string,
	scheduledAt time.Time,
) error {
	email = strings.TrimSpace(email)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return errors.New("valid reservation communication email is required")
	}
	idempotencyKey := event + ":" + reservationID.String()
	_, err = s.CreateNotification(ctx, CreateNotificationInput{
		PropertyID: &propertyID,
		Channel:    ChannelEmail,
		Recipient:  Recipient{Address: email},
		Message: RenderedMessage{
			Subject:  &subject,
			TextBody: body,
		},
		Resource: &Resource{
			Type: "reservation",
			ID:   reservationID.String(),
		},
		IdempotencyKey: &idempotencyKey,
		Metadata: Metadata{
			"event":          event,
			"reservation_id": reservationID.String(),
		},
		ScheduledAt: scheduledAt,
	})
	return err
}
