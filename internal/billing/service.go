package billing

import (
	"context"
	"errors"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Clock returns the current time.
type Clock func() time.Time

// IDGenerator creates billing-domain identifiers.
type IDGenerator func() (identifiers.ID, error)

// TransactionManager executes a callback inside one database transaction.
type TransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(database.Querier) error,
	) error
}

// ReservationReader supplies the reservation identity required by billing.
type ReservationReader interface {
	GetReservationForBilling(
		ctx context.Context,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
	) (*ReservationSnapshot, error)
}

// ReservationSnapshot contains reservation information required to validate an
// invoice relationship.
type ReservationSnapshot struct {
	ID identifiers.ID

	PropertyID identifiers.ID
}

// StayReader supplies the stay identity required by billing.
type StayReader interface {
	GetStayForBilling(
		ctx context.Context,
		propertyID identifiers.ID,
		stayID identifiers.ID,
	) (*StaySnapshot, error)
}

// StaySnapshot contains stay information required to validate invoice
// relationships.
type StaySnapshot struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	ReservationID identifiers.ID

	GuestID *identifiers.ID
}

// GuestReader supplies the optional reusable guest-profile identity required
// by billing.
type GuestReader interface {
	GetGuestForBilling(
		ctx context.Context,
		propertyID identifiers.ID,
		guestID identifiers.ID,
	) (*GuestSnapshot, error)
}

// GuestSnapshot contains guest information required by billing.
type GuestSnapshot struct {
	ID identifiers.ID

	PropertyID identifiers.ID
}

// ServiceConfig contains billing service dependencies.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Transactions TransactionManager

	Reservations ReservationReader
	Stays        StayReader
	Guests       GuestReader

	Clock       Clock
	IDGenerator IDGenerator
}

// Service coordinates invoice, line-item, adjustment, and payment-allocation
// workflows.
type Service struct {
	repository Repository
	db         database.Querier

	transactions TransactionManager

	reservations ReservationReader
	stays        StayReader
	guests       GuestReader

	invoices *InvoiceCoordinator

	clock      Clock
	generateID IDGenerator
}

// NewService creates the billing service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"billing repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"billing database must not be nil",
		)
	}

	if cfg.Transactions == nil {
		return nil, errors.New(
			"billing transaction manager must not be nil",
		)
	}

	if cfg.Reservations == nil {
		return nil, errors.New(
			"billing reservation reader must not be nil",
		)
	}

	if cfg.Stays == nil {
		return nil, errors.New(
			"billing stay reader must not be nil",
		)
	}

	if cfg.Guests == nil {
		return nil, errors.New(
			"billing guest reader must not be nil",
		)
	}

	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}

	generateID := cfg.IDGenerator
	if generateID == nil {
		generateID = identifiers.New
	}

	coordinator, err := NewInvoiceCoordinator(
		InvoiceCoordinatorConfig{
			Repository: cfg.Repository,

			Transactions: cfg.Transactions,

			Clock: InvoiceClock(clock),
		},
	)
	if err != nil {
		return nil, err
	}

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		transactions: cfg.Transactions,

		reservations: cfg.Reservations,

		stays:  cfg.Stays,
		guests: cfg.Guests,

		invoices: coordinator,

		clock:      clock,
		generateID: generateID,
	}, nil
}

// -------------------------------------------------------------------------
// Invoice Creation
// -------------------------------------------------------------------------

// CreateInvoice creates a zero-total DRAFT invoice.
//
// Invoice structure is added separately through line items and adjustments.
func (s *Service) CreateInvoice(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateInvoiceInput,
) (*Invoice, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreateInvoiceInput(input)

	if err := ValidateCreateInvoiceInput(
		input,
	); err != nil {
		return nil, err
	}

	if err := s.validateInvoiceRelationships(
		ctx,
		propertyID,
		input.ReservationID,
		input.StayID,
		input.GuestID,
	); err != nil {
		return nil, err
	}

	exists, err := s.repository.ExistsInvoiceNumber(
		ctx,
		s.db,
		propertyID,
		input.Number,
		nil,
	)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrInvoiceNumberAlreadyExists(
			propertyID,
			input.Number,
		)
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrInvoiceCreatePersistence(
			err,
		)
	}

	now := s.now()

	invoice := &Invoice{
		ID: id,

		PropertyID: propertyID,

		ReservationID: cloneIdentifierPointer(
			input.ReservationID,
		),

		StayID: cloneIdentifierPointer(
			input.StayID,
		),

		GuestID: cloneIdentifierPointer(
			input.GuestID,
		),

		Number: input.Number,

		Status: InvoiceStatusDraft,

		Currency: input.Currency,

		SubtotalMinor: 0,
		DiscountMinor: 0,
		TaxMinor:      0,
		TotalMinor:    0,
		PaidMinor:     0,
		BalanceMinor:  0,

		Notes: cloneStringPointer(
			input.Notes,
		),

		DueAt: cloneTimePointer(
			input.DueAt,
		),

		CreatedAt: now,
		UpdatedAt: now,
	}

	newInvoice := NewInvoice{
		ID: invoice.ID,

		PropertyID: invoice.PropertyID,

		ReservationID: cloneIdentifierPointer(
			invoice.ReservationID,
		),

		StayID: cloneIdentifierPointer(
			invoice.StayID,
		),

		GuestID: cloneIdentifierPointer(
			invoice.GuestID,
		),

		Number: invoice.Number,

		Status: invoice.Status,

		Currency: invoice.Currency,

		Notes: cloneStringPointer(
			invoice.Notes,
		),

		DueAt: cloneTimePointer(
			invoice.DueAt,
		),
	}

	if err := ValidateNewInvoice(
		newInvoice,
	); err != nil {
		return nil, err
	}

	if err := ValidateInvoice(*invoice); err != nil {
		return nil, err
	}

	if err := s.repository.CreateInvoice(
		ctx,
		s.db,
		invoice,
	); err != nil {
		return nil, err
	}

	return invoice, nil
}

// -------------------------------------------------------------------------
// Invoice Retrieval
// -------------------------------------------------------------------------

func (s *Service) GetInvoice(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) (*Invoice, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateInvoiceLookup(
		propertyID,
		invoiceID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetInvoiceByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		invoiceID,
	)
}

// GetInvoiceView returns an invoice together with all active line items and
// adjustments.
func (s *Service) GetInvoiceView(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) (*InvoiceView, error) {
	invoice, err := s.GetInvoice(
		ctx,
		propertyID,
		invoiceID,
	)
	if err != nil {
		return nil, err
	}

	lineItems, err :=
		s.repository.ListAllLineItems(
			ctx,
			s.db,
			propertyID,
			invoiceID,
		)
	if err != nil {
		return nil, err
	}

	adjustments, err :=
		s.repository.ListAllAdjustments(
			ctx,
			s.db,
			propertyID,
			invoiceID,
		)
	if err != nil {
		return nil, err
	}

	return &InvoiceView{
		Invoice: *invoice,

		LineItems: lineItems,

		Adjustments: adjustments,
	}, nil
}

// ListInvoices returns invoices and pagination metadata.
func (s *Service) ListInvoices(
	ctx context.Context,
	filter InvoiceListFilter,
	page pagination.Params,
) ([]Invoice, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizeInvoiceListFilter(filter)

	if err := ValidateInvoiceListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	invoices, total, err :=
		s.repository.ListInvoices(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return invoices, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// Invoice Metadata
// -------------------------------------------------------------------------

func (s *Service) UpdateInvoice(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	input UpdateInvoiceInput,
) (*Invoice, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeUpdateInvoiceInput(input)

	if err := ValidateUpdateInvoiceInput(
		input,
	); err != nil {
		return nil, err
	}

	invoice, err :=
		s.repository.GetInvoiceByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			invoiceID,
		)
	if err != nil {
		return nil, err
	}

	if invoice.IsDeleted() {
		return nil, ErrInvoiceDeleted(invoiceID)
	}

	if invoice.Status.IsTerminal() {
		if invoice.Status == InvoiceStatusPaid {
			return nil, ErrInvoiceAlreadyPaid(
				invoiceID,
			)
		}

		return nil, ErrInvoiceAlreadyVoid(
			invoiceID,
		)
	}

	if input.GuestID != nil {
		if err := s.validateGuest(
			ctx,
			propertyID,
			*input.GuestID,
		); err != nil {
			return nil, err
		}
	}

	dueAt := cloneTimePointer(input.DueAt)

	if invoice.IssuedAt != nil &&
		dueAt != nil &&
		dueAt.Before(*invoice.IssuedAt) {
		return nil, ErrInvoiceUpdatePersistence(
			errors.New(
				"invoice due time cannot be before issue time",
			),
		)
	}

	update := UpdateInvoice{
		GuestID: cloneIdentifierPointer(
			input.GuestID,
		),

		Notes: cloneStringPointer(
			input.Notes,
		),

		DueAt: dueAt,
	}

	if err := ValidateUpdateInvoice(
		update,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateInvoice(
		ctx,
		s.db,
		propertyID,
		invoiceID,
		update,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetInvoiceByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		invoiceID,
	)
}

// -------------------------------------------------------------------------
// Invoice Lifecycle
// -------------------------------------------------------------------------

func (s *Service) RecalculateInvoice(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) (*Invoice, error) {
	if err := ValidateInvoiceLookup(
		propertyID,
		invoiceID,
	); err != nil {
		return nil, err
	}

	return s.invoices.Recalculate(
		ctx,
		propertyID,
		invoiceID,
	)
}

func (s *Service) IssueInvoice(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	input IssueInvoiceInput,
) (*Invoice, error) {
	if err := ValidateInvoiceLookup(
		propertyID,
		invoiceID,
	); err != nil {
		return nil, err
	}

	return s.invoices.Issue(
		ctx,
		propertyID,
		invoiceID,
		input,
	)
}

func (s *Service) VoidInvoice(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	input VoidInvoiceInput,
) (*Invoice, error) {
	if err := ValidateInvoiceLookup(
		propertyID,
		invoiceID,
	); err != nil {
		return nil, err
	}

	return s.invoices.Void(
		ctx,
		propertyID,
		invoiceID,
		input,
	)
}

func (s *Service) AllocatePayment(
	ctx context.Context,
	propertyID identifiers.ID,
	allocation PaymentAllocation,
) (*Invoice, error) {
	if propertyID.IsZero() {
		return nil, ErrInvoicePropertyMismatch()
	}

	return s.invoices.AllocatePayment(
		ctx,
		propertyID,
		allocation,
	)
}

func (s *Service) SoftDeleteInvoice(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if err := ValidateInvoiceLookup(
		propertyID,
		invoiceID,
	); err != nil {
		return err
	}

	invoice, err :=
		s.repository.GetInvoiceByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			invoiceID,
		)
	if err != nil {
		return err
	}

	if invoice.IsDeleted() {
		return ErrInvoiceDeleted(invoiceID)
	}

	if invoice.Status != InvoiceStatusDraft &&
		invoice.Status != InvoiceStatusVoid {
		return ErrInvalidInvoiceTransition(
			invoice.Status,
			InvoiceStatusVoid,
		)
	}

	return s.repository.SoftDeleteInvoice(
		ctx,
		s.db,
		propertyID,
		invoiceID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Line Item Creation
// -------------------------------------------------------------------------

func (s *Service) CreateLineItem(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	input CreateLineItemInput,
) (*InvoiceView, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreateLineItemInput(input)

	if input.Type == "" {
		input.Type = LineTypeCharge
	}

	if input.Quantity == "" {
		input.Quantity = "1"
	}

	if err := ValidateCreateLineItemInput(
		input,
	); err != nil {
		return nil, err
	}

	lineItemID, err := s.generateID()
	if err != nil {
		return nil, ErrLineItemCreatePersistence(
			err,
		)
	}

	_, err = s.invoices.MutateDraft(
		ctx,
		propertyID,
		invoiceID,
		func(
			tx database.Querier,
			invoice *Invoice,
			now time.Time,
		) error {
			item := &LineItem{
				ID: lineItemID,

				InvoiceID:  invoice.ID,
				PropertyID: invoice.PropertyID,

				Type: input.Type,

				Description: input.Description,

				Quantity: input.Quantity,

				UnitAmountMinor: input.UnitAmountMinor,

				AmountMinor: input.AmountMinor,

				DiscountMinor: input.DiscountMinor,

				TaxMinor: input.TaxMinor,

				TotalMinor: CalculateLineTotal(
					input.AmountMinor,
					input.DiscountMinor,
					input.TaxMinor,
				),

				SourceType: cloneStringPointer(
					input.SourceType,
				),

				SourceID: cloneStringPointer(
					input.SourceID,
				),

				ServiceDate: cloneTimePointer(
					input.ServiceDate,
				),

				CreatedAt: now,
				UpdatedAt: now,
			}

			if err := ValidateLineItem(
				*item,
			); err != nil {
				return err
			}

			return s.repository.CreateLineItem(
				ctx,
				tx,
				item,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return s.GetInvoiceView(
		ctx,
		propertyID,
		invoiceID,
	)
}

// -------------------------------------------------------------------------
// Line Item Retrieval / Listing
// -------------------------------------------------------------------------

func (s *Service) GetLineItem(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	lineItemID identifiers.ID,
) (*LineItem, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateLineItemLookup(
		propertyID,
		invoiceID,
		lineItemID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetLineItemByInvoiceAndID(
		ctx,
		s.db,
		propertyID,
		invoiceID,
		lineItemID,
	)
}

func (s *Service) ListLineItems(
	ctx context.Context,
	filter LineItemListFilter,
	page pagination.Params,
) ([]LineItem, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizeLineItemListFilter(filter)

	if err := ValidateLineItemListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	items, total, err :=
		s.repository.ListLineItems(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return items, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// Line Item Update / Deletion
// -------------------------------------------------------------------------

func (s *Service) UpdateLineItem(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	lineItemID identifiers.ID,
	input UpdateLineItemInput,
) (*InvoiceView, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeUpdateLineItemInput(input)

	if err := ValidateUpdateLineItemInput(
		input,
	); err != nil {
		return nil, err
	}

	_, err := s.invoices.MutateDraft(
		ctx,
		propertyID,
		invoiceID,
		func(
			tx database.Querier,
			invoice *Invoice,
			now time.Time,
		) error {
			item, err :=
				s.repository.GetLineItemByInvoiceAndID(
					ctx,
					tx,
					propertyID,
					invoice.ID,
					lineItemID,
				)
			if err != nil {
				return err
			}

			if item.IsDeleted() {
				return ErrLineItemDeleted(
					lineItemID,
				)
			}

			update := UpdateLineItem{
				Type: input.Type,

				Description: input.Description,

				Quantity: input.Quantity,

				UnitAmountMinor: input.UnitAmountMinor,

				AmountMinor: input.AmountMinor,

				DiscountMinor: input.DiscountMinor,

				TaxMinor: input.TaxMinor,

				TotalMinor: CalculateLineTotal(
					input.AmountMinor,
					input.DiscountMinor,
					input.TaxMinor,
				),

				SourceType: cloneStringPointer(
					input.SourceType,
				),

				SourceID: cloneStringPointer(
					input.SourceID,
				),

				ServiceDate: cloneTimePointer(
					input.ServiceDate,
				),
			}

			if err := ValidateUpdateLineItem(
				update,
			); err != nil {
				return err
			}

			return s.repository.UpdateLineItem(
				ctx,
				tx,
				propertyID,
				invoice.ID,
				lineItemID,
				update,
				now,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return s.GetInvoiceView(
		ctx,
		propertyID,
		invoiceID,
	)
}

func (s *Service) DeleteLineItem(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	lineItemID identifiers.ID,
) (*InvoiceView, error) {
	if err := ValidateLineItemLookup(
		propertyID,
		invoiceID,
		lineItemID,
	); err != nil {
		return nil, err
	}

	_, err := s.invoices.MutateDraft(
		ctx,
		propertyID,
		invoiceID,
		func(
			tx database.Querier,
			invoice *Invoice,
			now time.Time,
		) error {
			item, err :=
				s.repository.GetLineItemByInvoiceAndID(
					ctx,
					tx,
					propertyID,
					invoice.ID,
					lineItemID,
				)
			if err != nil {
				return err
			}

			if item.IsDeleted() {
				return ErrLineItemDeleted(
					lineItemID,
				)
			}

			return s.repository.SoftDeleteLineItem(
				ctx,
				tx,
				propertyID,
				invoice.ID,
				lineItemID,
				now,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return s.GetInvoiceView(
		ctx,
		propertyID,
		invoiceID,
	)
}

// -------------------------------------------------------------------------
// Adjustment Creation
// -------------------------------------------------------------------------

func (s *Service) CreateAdjustment(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	input CreateAdjustmentInput,
) (*InvoiceView, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreateAdjustmentInput(input)

	if err := ValidateCreateAdjustmentInput(
		input,
	); err != nil {
		return nil, err
	}

	adjustmentID, err := s.generateID()
	if err != nil {
		return nil, ErrAdjustmentCreatePersistence(
			err,
		)
	}

	_, err = s.invoices.MutateDraft(
		ctx,
		propertyID,
		invoiceID,
		func(
			tx database.Querier,
			invoice *Invoice,
			now time.Time,
		) error {
			adjustment := &Adjustment{
				ID: adjustmentID,

				InvoiceID:  invoice.ID,
				PropertyID: invoice.PropertyID,

				Type: input.Type,

				AmountMinor: input.AmountMinor,

				Reason: input.Reason,

				CreatedAt: now,
			}

			if err := ValidateAdjustment(
				*adjustment,
			); err != nil {
				return err
			}

			return s.repository.CreateAdjustment(
				ctx,
				tx,
				adjustment,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return s.GetInvoiceView(
		ctx,
		propertyID,
		invoiceID,
	)
}

// -------------------------------------------------------------------------
// Adjustment Retrieval / Listing
// -------------------------------------------------------------------------

func (s *Service) GetAdjustment(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	adjustmentID identifiers.ID,
) (*Adjustment, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateAdjustmentLookup(
		propertyID,
		invoiceID,
		adjustmentID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetAdjustmentByInvoiceAndID(
		ctx,
		s.db,
		propertyID,
		invoiceID,
		adjustmentID,
	)
}

func (s *Service) ListAdjustments(
	ctx context.Context,
	filter AdjustmentListFilter,
	page pagination.Params,
) ([]Adjustment, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizeAdjustmentListFilter(
		filter,
	)

	if err := ValidateAdjustmentListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	adjustments, total, err :=
		s.repository.ListAdjustments(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return adjustments, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// Adjustment Deletion
// -------------------------------------------------------------------------

func (s *Service) DeleteAdjustment(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	adjustmentID identifiers.ID,
) (*InvoiceView, error) {
	if err := ValidateAdjustmentLookup(
		propertyID,
		invoiceID,
		adjustmentID,
	); err != nil {
		return nil, err
	}

	_, err := s.invoices.MutateDraft(
		ctx,
		propertyID,
		invoiceID,
		func(
			tx database.Querier,
			invoice *Invoice,
			now time.Time,
		) error {
			adjustment, err :=
				s.repository.GetAdjustmentByInvoiceAndID(
					ctx,
					tx,
					propertyID,
					invoice.ID,
					adjustmentID,
				)
			if err != nil {
				return err
			}

			if adjustment.IsDeleted() {
				return ErrAdjustmentDeleted(
					adjustmentID,
				)
			}

			return s.repository.SoftDeleteAdjustment(
				ctx,
				tx,
				propertyID,
				invoice.ID,
				adjustmentID,
				now,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return s.GetInvoiceView(
		ctx,
		propertyID,
		invoiceID,
	)
}

// -------------------------------------------------------------------------
// Relationship Validation
// -------------------------------------------------------------------------

func (s *Service) validateInvoiceRelationships(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID *identifiers.ID,
	stayID *identifiers.ID,
	guestID *identifiers.ID,
) error {
	var reservation *ReservationSnapshot
	var stay *StaySnapshot

	if reservationID != nil {
		resolved, err :=
			s.reservations.GetReservationForBilling(
				ctx,
				propertyID,
				*reservationID,
			)
		if err != nil {
			return ErrInvoiceCreatePersistence(
				err,
			)
		}

		if resolved == nil ||
			resolved.ID != *reservationID ||
			resolved.PropertyID != propertyID {
			return ErrReservationPropertyMismatch()
		}

		reservation = resolved
	}

	if stayID != nil {
		resolved, err :=
			s.stays.GetStayForBilling(
				ctx,
				propertyID,
				*stayID,
			)
		if err != nil {
			return ErrInvoiceCreatePersistence(
				err,
			)
		}

		if resolved == nil ||
			resolved.ID != *stayID ||
			resolved.PropertyID != propertyID {
			return ErrStayPropertyMismatch()
		}

		stay = resolved
	}

	if reservation != nil &&
		stay != nil &&
		stay.ReservationID != reservation.ID {
		return ErrReservationStayMismatch(
			reservation.ID,
			stay.ID,
		)
	}

	if guestID != nil {
		if err := s.validateGuest(
			ctx,
			propertyID,
			*guestID,
		); err != nil {
			return err
		}

		if stay != nil &&
			stay.GuestID != nil &&
			!stay.GuestID.IsZero() &&
			*stay.GuestID != *guestID {
			return ErrGuestPropertyMismatch()
		}
	}

	return nil
}

func (s *Service) validateGuest(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) error {
	guest, err := s.guests.GetGuestForBilling(
		ctx,
		propertyID,
		guestID,
	)
	if err != nil {
		return ErrInvoiceCreatePersistence(err)
	}

	if guest == nil ||
		guest.ID != guestID ||
		guest.PropertyID != propertyID {
		return ErrGuestPropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"billing service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"billing repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"billing database is not initialized",
		)
	}

	if s.transactions == nil {
		return errors.New(
			"billing transaction manager is not initialized",
		)
	}

	if s.reservations == nil {
		return errors.New(
			"billing reservation reader is not initialized",
		)
	}

	if s.stays == nil {
		return errors.New(
			"billing stay reader is not initialized",
		)
	}

	if s.guests == nil {
		return errors.New(
			"billing guest reader is not initialized",
		)
	}

	if s.invoices == nil {
		return errors.New(
			"billing invoice coordinator is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"billing clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"billing identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
