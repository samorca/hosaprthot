package main

import (
	"context"
	"errors"

	"github.com/samorca/gcirh/internal/billing"
	"github.com/samorca/gcirh/internal/guests"
	"github.com/samorca/gcirh/internal/housekeeping"
	"github.com/samorca/gcirh/internal/maintenance"
	"github.com/samorca/gcirh/internal/payments"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/reservations"
	"github.com/samorca/gcirh/internal/rooms"
	"github.com/samorca/gcirh/internal/stays"
)

type roomServiceAdapter struct {
	service *rooms.Service
}

func (a roomServiceAdapter) GetRoomForStay(
	ctx context.Context,
	propertyID identifiers.ID,
	roomID identifiers.ID,
) (*stays.RoomSnapshot, error) {
	room, err := a.service.GetRoom(
		ctx,
		propertyID,
		roomID,
	)
	if err != nil {
		return nil, err
	}

	return &stays.RoomSnapshot{
		ID:             room.ID,
		PropertyID:     room.PropertyID,
		RoomTypeID:     room.RoomTypeID,
		Active:         room.IsActive(),
		OccupancyReady: room.IsOperationallyAvailable(),
	}, nil
}

func (a roomServiceAdapter) GetRoomForHousekeeping(
	ctx context.Context,
	propertyID identifiers.ID,
	roomID identifiers.ID,
) (*housekeeping.RoomSnapshot, error) {
	room, err := a.service.GetRoom(
		ctx,
		propertyID,
		roomID,
	)
	if err != nil {
		return nil, err
	}

	return &housekeeping.RoomSnapshot{
		ID:         room.ID,
		PropertyID: room.PropertyID,
		Active:     room.IsActive(),
	}, nil
}

func (a roomServiceAdapter) GetRoomForMaintenance(
	ctx context.Context,
	propertyID identifiers.ID,
	roomID identifiers.ID,
) (*maintenance.RoomSnapshot, error) {
	room, err := a.service.GetRoom(
		ctx,
		propertyID,
		roomID,
	)
	if err != nil {
		return nil, err
	}

	return &maintenance.RoomSnapshot{
		ID:         room.ID,
		PropertyID: room.PropertyID,
		Active:     room.IsActive(),
	}, nil
}

type stayServiceAdapter struct {
	service *stays.Service
}

func (a stayServiceAdapter) GetStayForHousekeeping(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
) (*housekeeping.StaySnapshot, error) {
	stay, err := a.service.Get(
		ctx,
		propertyID,
		stayID,
	)
	if err != nil {
		return nil, err
	}
	if stay.RoomID == nil {
		return nil, errors.New("stay has no assigned room")
	}

	return &housekeeping.StaySnapshot{
		ID:         stay.ID,
		PropertyID: stay.PropertyID,
		RoomID:     *stay.RoomID,
		CheckedOut: stay.IsCheckedOut(),
	}, nil
}

func (a stayServiceAdapter) GetStayForMaintenance(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
) (*maintenance.StaySnapshot, error) {
	stay, err := a.service.Get(
		ctx,
		propertyID,
		stayID,
	)
	if err != nil {
		return nil, err
	}
	if stay.RoomID == nil {
		return nil, errors.New("stay has no assigned room")
	}

	return &maintenance.StaySnapshot{
		ID:         stay.ID,
		PropertyID: stay.PropertyID,
		RoomID:     *stay.RoomID,
	}, nil
}

func (a stayServiceAdapter) GetStayForBilling(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
) (*billing.StaySnapshot, error) {
	stay, err := a.service.Get(
		ctx,
		propertyID,
		stayID,
	)
	if err != nil {
		return nil, err
	}

	return &billing.StaySnapshot{
		ID:            stay.ID,
		PropertyID:    stay.PropertyID,
		ReservationID: stay.ReservationID,
		GuestID:       stay.GuestID,
	}, nil
}

type billingDomainAdapter struct {
	reservations *reservations.Service
	guests       *guests.Service
	billing      *billing.Service
}

func (a billingDomainAdapter) GetReservationForBilling(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) (*billing.ReservationSnapshot, error) {
	reservation, err := a.reservations.Get(
		ctx,
		propertyID,
		reservationID,
	)
	if err != nil {
		return nil, err
	}

	return &billing.ReservationSnapshot{
		ID:         reservation.ID,
		PropertyID: reservation.PropertyID,
	}, nil
}

func (a billingDomainAdapter) GetGuestForBilling(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) (*billing.GuestSnapshot, error) {
	guest, err := a.guests.Get(
		ctx,
		propertyID,
		guestID,
	)
	if err != nil {
		return nil, err
	}

	return &billing.GuestSnapshot{
		ID:         guest.ID,
		PropertyID: guest.PropertyID,
	}, nil
}

func (a billingDomainAdapter) GetGuestForPayments(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) (*payments.GuestSnapshot, error) {
	guest, err := a.guests.Get(
		ctx,
		propertyID,
		guestID,
	)
	if err != nil {
		return nil, err
	}

	return &payments.GuestSnapshot{
		ID:         guest.ID,
		PropertyID: guest.PropertyID,
	}, nil
}

func (a billingDomainAdapter) GetInvoiceForPayment(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) (*payments.InvoiceSnapshot, error) {
	invoice, err := a.billing.GetInvoice(
		ctx,
		propertyID,
		invoiceID,
	)
	if err != nil {
		return nil, err
	}

	return &payments.InvoiceSnapshot{
		ID:           invoice.ID,
		PropertyID:   invoice.PropertyID,
		Currency:     invoice.Currency,
		BalanceMinor: invoice.BalanceMinor,
		Payable:      invoice.Status.IsIssued() && invoice.BalanceMinor > 0,
	}, nil
}

func (a billingDomainAdapter) AllocatePayment(
	ctx context.Context,
	propertyID identifiers.ID,
	allocation payments.BillingAllocation,
) error {
	_, err := a.billing.AllocatePayment(
		ctx,
		propertyID,
		billing.PaymentAllocation{
			InvoiceID:   allocation.InvoiceID,
			AmountMinor: allocation.AmountMinor,
		},
	)
	return err
}

var (
	_ stays.CheckInRoomReader   = roomServiceAdapter{}
	_ housekeeping.RoomReader   = roomServiceAdapter{}
	_ maintenance.RoomReader    = roomServiceAdapter{}
	_ housekeeping.StayReader   = stayServiceAdapter{}
	_ maintenance.StayReader    = stayServiceAdapter{}
	_ billing.StayReader        = stayServiceAdapter{}
	_ billing.ReservationReader = billingDomainAdapter{}
	_ billing.GuestReader       = billingDomainAdapter{}
	_ payments.GuestReader      = billingDomainAdapter{}
	_ payments.BillingReader    = billingDomainAdapter{}
	_ payments.BillingWriter    = billingDomainAdapter{}
)
