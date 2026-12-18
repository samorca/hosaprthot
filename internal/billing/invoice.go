package billing

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// InvoiceTransactionManager executes invoice workflows inside one database
// transaction.
type InvoiceTransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(database.Querier) error,
	) error
}

// InvoiceClock returns the current time.
type InvoiceClock func() time.Time

// InvoiceCoordinatorConfig contains dependencies for authoritative invoice
// calculations and lifecycle operations.
type InvoiceCoordinatorConfig struct {
	Repository Repository

	Transactions InvoiceTransactionManager

	Clock InvoiceClock
}

// InvoiceCoordinator manages transactional invoice operations.
type InvoiceCoordinator struct {
	repository Repository

	transactions InvoiceTransactionManager

	clock InvoiceClock
}

// NewInvoiceCoordinator creates the invoice workflow coordinator.
func NewInvoiceCoordinator(
	cfg InvoiceCoordinatorConfig,
) (*InvoiceCoordinator, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"billing repository must not be nil",
		)
	}

	if cfg.Transactions == nil {
		return nil, errors.New(
			"billing transaction manager must not be nil",
		)
	}

	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}

	return &InvoiceCoordinator{
		repository: cfg.Repository,

		transactions: cfg.Transactions,

		clock: clock,
	}, nil
}

// -------------------------------------------------------------------------
// Total Calculation
// -------------------------------------------------------------------------

// CalculateTotals calculates authoritative invoice billing totals.
//
// Rules:
//
//   - CHARGE lines contribute their amount, discount, and tax.
//   - ADJUSTMENT lines currently follow the same line arithmetic.
//   - DISCOUNT invoice adjustments increase invoice discount.
//   - CREDIT adjustments increase invoice discount.
//   - DEBIT adjustments increase invoice subtotal.
//
// The existing paid amount is preserved.
func CalculateTotals(
	invoice Invoice,
	lineItems []LineItem,
	adjustments []Adjustment,
) (Totals, error) {
	var subtotal int64
	var discount int64
	var tax int64

	for _, item := range lineItems {
		if item.IsDeleted() {
			continue
		}

		if err := ValidateLineItem(
			item,
		); err != nil {
			return Totals{}, err
		}

		var err error

		subtotal, err = safeAddMinor(
			subtotal,
			item.AmountMinor,
		)
		if err != nil {
			return Totals{}, err
		}

		discount, err = safeAddMinor(
			discount,
			item.DiscountMinor,
		)
		if err != nil {
			return Totals{}, err
		}

		tax, err = safeAddMinor(
			tax,
			item.TaxMinor,
		)
		if err != nil {
			return Totals{}, err
		}
	}

	for _, adjustment := range adjustments {
		if adjustment.IsDeleted() {
			continue
		}

		if err := ValidateAdjustment(
			adjustment,
		); err != nil {
			return Totals{}, err
		}

		var err error

		switch adjustment.Type {
		case AdjustmentTypeDiscount,
			AdjustmentTypeCredit:
			discount, err = safeAddMinor(
				discount,
				adjustment.AmountMinor,
			)

		case AdjustmentTypeDebit:
			subtotal, err = safeAddMinor(
				subtotal,
				adjustment.AmountMinor,
			)

		default:
			return Totals{},
				ErrInvalidAdjustmentType(
					adjustment.Type,
				)
		}

		if err != nil {
			return Totals{}, err
		}
	}

	if discount > subtotal {
		return Totals{},
			ErrDiscountExceedsSubtotal(
				subtotal,
				discount,
			)
	}

	total, err := safeSubtractMinor(
		subtotal,
		discount,
	)
	if err != nil {
		return Totals{}, err
	}

	total, err = safeAddMinor(
		total,
		tax,
	)
	if err != nil {
		return Totals{}, err
	}

	if invoice.PaidMinor > total {
		return Totals{},
			ErrPaymentExceedsTotal(
				invoice.ID,
				total,
				invoice.PaidMinor,
			)
	}

	balance, err := safeSubtractMinor(
		total,
		invoice.PaidMinor,
	)
	if err != nil {
		return Totals{}, err
	}

	totals := Totals{
		SubtotalMinor: subtotal,
		DiscountMinor: discount,
		TaxMinor:      tax,
		TotalMinor:    total,

		PaidMinor: invoice.PaidMinor,

		BalanceMinor: balance,
	}

	if err := ValidateTotals(totals); err != nil {
		return Totals{}, err
	}

	return totals, nil
}

// -------------------------------------------------------------------------
// Recalculation
// -------------------------------------------------------------------------

// Recalculate locks a DRAFT invoice, reads all of its current billing
// structure, calculates totals, and persists the result.
func (c *InvoiceCoordinator) Recalculate(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) (*Invoice, error) {
	if err := c.ensureReady(); err != nil {
		return nil, err
	}

	var updated *Invoice

	err := c.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			invoice, err :=
				c.repository.GetInvoiceForUpdate(
					ctx,
					tx,
					propertyID,
					invoiceID,
				)
			if err != nil {
				return err
			}

			if err := requireDraftInvoice(
				invoice,
			); err != nil {
				return err
			}

			totals, err :=
				c.calculateInvoiceTotals(
					ctx,
					tx,
					invoice,
				)
			if err != nil {
				return err
			}

			if err := c.repository.UpdateInvoiceTotals(
				ctx,
				tx,
				propertyID,
				invoiceID,
				totals,
				c.now(),
			); err != nil {
				return err
			}

			updated, err =
				c.repository.GetInvoiceByPropertyAndID(
					ctx,
					tx,
					propertyID,
					invoiceID,
				)
			if err != nil {
				return err
			}

			return ValidateInvoice(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrInvoiceUpdatePersistence(
			errors.New(
				"invoice recalculation completed without an invoice result",
			),
		)
	}

	return updated, nil
}

// -------------------------------------------------------------------------
// Issuance
// -------------------------------------------------------------------------

// Issue locks and recalculates a DRAFT invoice before transitioning it to
// ISSUED.
func (c *InvoiceCoordinator) Issue(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	input IssueInvoiceInput,
) (*Invoice, error) {
	if err := c.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeIssueInvoiceInput(
		input,
	)

	if err := ValidateIssueInvoiceInput(
		input,
	); err != nil {
		return nil, err
	}

	var issued *Invoice

	err := c.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			invoice, err :=
				c.repository.GetInvoiceForUpdate(
					ctx,
					tx,
					propertyID,
					invoiceID,
				)
			if err != nil {
				return err
			}

			if invoice.IsDeleted() {
				return ErrInvoiceDeleted(
					invoiceID,
				)
			}

			switch invoice.Status {
			case InvoiceStatusDraft:
				// Continue.

			case InvoiceStatusIssued,
				InvoiceStatusPartiallyPaid,
				InvoiceStatusPaid:
				return ErrInvoiceAlreadyIssued(
					invoiceID,
				)

			case InvoiceStatusVoid:
				return ErrInvoiceAlreadyVoid(
					invoiceID,
				)

			default:
				return ErrInvalidInvoiceTransition(
					invoice.Status,
					InvoiceStatusIssued,
				)
			}

			lineItems, err :=
				c.repository.ListAllLineItems(
					ctx,
					tx,
					propertyID,
					invoiceID,
				)
			if err != nil {
				return err
			}

			if len(lineItems) == 0 {
				return ErrInvoiceHasNoLineItems(
					invoiceID,
				)
			}

			adjustments, err :=
				c.repository.ListAllAdjustments(
					ctx,
					tx,
					propertyID,
					invoiceID,
				)
			if err != nil {
				return err
			}

			totals, err := CalculateTotals(
				*invoice,
				lineItems,
				adjustments,
			)
			if err != nil {
				return err
			}

			if totals.TotalMinor <= 0 {
				return ErrInvoiceTotalInvalid(
					invoiceID,
					totals.TotalMinor,
				)
			}

			now := c.now()

			dueAt := cloneTimePointer(
				input.DueAt,
			)

			if dueAt == nil {
				dueAt = cloneTimePointer(
					invoice.DueAt,
				)
			}

			if dueAt != nil &&
				dueAt.Before(now) {
				return ErrInvoiceUpdatePersistence(
					errors.New(
						"invoice due time cannot be before issue time",
					),
				)
			}

			if err := c.repository.UpdateInvoiceTotals(
				ctx,
				tx,
				propertyID,
				invoiceID,
				totals,
				now,
			); err != nil {
				return err
			}

			issueInput := input
			issueInput.DueAt = dueAt

			if err := c.repository.IssueInvoice(
				ctx,
				tx,
				propertyID,
				invoiceID,
				issueInput,
				now,
			); err != nil {
				return err
			}

			issued, err =
				c.repository.GetInvoiceByPropertyAndID(
					ctx,
					tx,
					propertyID,
					invoiceID,
				)
			if err != nil {
				return err
			}

			return ValidateInvoice(*issued)
		},
	)
	if err != nil {
		return nil, err
	}

	if issued == nil {
		return nil, ErrInvoiceUpdatePersistence(
			errors.New(
				"invoice issuance completed without an invoice result",
			),
		)
	}

	return issued, nil
}

// -------------------------------------------------------------------------
// Voiding
// -------------------------------------------------------------------------

// Void transitions an eligible unpaid invoice to VOID.
func (c *InvoiceCoordinator) Void(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	input VoidInvoiceInput,
) (*Invoice, error) {
	if err := c.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeVoidInvoiceInput(input)

	if err := ValidateVoidInvoiceInput(
		input,
	); err != nil {
		return nil, err
	}

	var voided *Invoice

	err := c.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			invoice, err :=
				c.repository.GetInvoiceForUpdate(
					ctx,
					tx,
					propertyID,
					invoiceID,
				)
			if err != nil {
				return err
			}

			if invoice.IsDeleted() {
				return ErrInvoiceDeleted(
					invoiceID,
				)
			}

			if invoice.Status == InvoiceStatusVoid {
				return ErrInvoiceAlreadyVoid(
					invoiceID,
				)
			}

			if invoice.Status == InvoiceStatusPaid ||
				invoice.Status ==
					InvoiceStatusPartiallyPaid ||
				invoice.PaidMinor > 0 {
				return ErrInvoiceCannotVoidPaid(
					invoiceID,
				)
			}

			if !invoice.Status.CanVoid() {
				return ErrInvalidInvoiceTransition(
					invoice.Status,
					InvoiceStatusVoid,
				)
			}

			if err := c.repository.VoidInvoice(
				ctx,
				tx,
				propertyID,
				invoiceID,
				input,
				c.now(),
			); err != nil {
				return err
			}

			voided, err =
				c.repository.GetInvoiceByPropertyAndID(
					ctx,
					tx,
					propertyID,
					invoiceID,
				)
			if err != nil {
				return err
			}

			return ValidateInvoice(*voided)
		},
	)
	if err != nil {
		return nil, err
	}

	if voided == nil {
		return nil, ErrInvoiceUpdatePersistence(
			errors.New(
				"invoice void completed without an invoice result",
			),
		)
	}

	return voided, nil
}

// -------------------------------------------------------------------------
// Payment Allocation
// -------------------------------------------------------------------------

// AllocatePayment applies an authoritative payment allocation from the
// payments domain to the billing projection.
//
// This method does not create or modify payment-provider records.
func (c *InvoiceCoordinator) AllocatePayment(
	ctx context.Context,
	propertyID identifiers.ID,
	allocation PaymentAllocation,
) (*Invoice, error) {
	if err := c.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidatePaymentAllocation(
		allocation,
	); err != nil {
		return nil, err
	}

	var updated *Invoice

	err := c.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			invoice, err :=
				c.repository.GetInvoiceForUpdate(
					ctx,
					tx,
					propertyID,
					allocation.InvoiceID,
				)
			if err != nil {
				return err
			}

			if invoice.IsDeleted() {
				return ErrInvoiceDeleted(
					invoice.ID,
				)
			}

			switch invoice.Status {
			case InvoiceStatusDraft:
				return ErrCannotAllocatePaymentToDraft(
					invoice.ID,
				)

			case InvoiceStatusVoid:
				return ErrCannotAllocatePaymentToVoid(
					invoice.ID,
				)

			case InvoiceStatusPaid:
				return ErrInvoiceAlreadyPaid(
					invoice.ID,
				)

			case InvoiceStatusIssued,
				InvoiceStatusPartiallyPaid:
				// Continue.

			default:
				return ErrInvalidInvoiceTransition(
					invoice.Status,
					invoice.Status,
				)
			}

			newPaid, err := safeAddMinor(
				invoice.PaidMinor,
				allocation.AmountMinor,
			)
			if err != nil {
				return err
			}

			if newPaid > invoice.TotalMinor {
				return ErrPaymentExceedsTotal(
					invoice.ID,
					invoice.TotalMinor,
					newPaid,
				)
			}

			newBalance, err :=
				safeSubtractMinor(
					invoice.TotalMinor,
					newPaid,
				)
			if err != nil {
				return err
			}

			status :=
				InvoiceStatusPartiallyPaid

			if newBalance == 0 {
				status = InvoiceStatusPaid
			}

			if err := c.repository.AllocatePayment(
				ctx,
				tx,
				propertyID,
				invoice.ID,
				allocation,
				status,
				newPaid,
				newBalance,
				c.now(),
			); err != nil {
				return err
			}

			updated, err =
				c.repository.GetInvoiceByPropertyAndID(
					ctx,
					tx,
					propertyID,
					invoice.ID,
				)
			if err != nil {
				return err
			}

			return ValidateInvoice(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrInvoiceUpdatePersistence(
			errors.New(
				"payment allocation completed without an invoice result",
			),
		)
	}

	return updated, nil
}

// -------------------------------------------------------------------------
// Structural Mutation
// -------------------------------------------------------------------------

// MutateDraft executes a structural invoice mutation while holding the invoice
// row lock, then recalculates its totals.
//
// This is used by the service for line-item and adjustment creation, updates,
// and deletions.
func (c *InvoiceCoordinator) MutateDraft(
	ctx context.Context,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	mutation func(
		database.Querier,
		*Invoice,
		time.Time,
	) error,
) (*Invoice, error) {
	if err := c.ensureReady(); err != nil {
		return nil, err
	}

	if mutation == nil {
		return nil, errors.New(
			"billing draft mutation must not be nil",
		)
	}

	var updated *Invoice

	err := c.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			invoice, err :=
				c.repository.GetInvoiceForUpdate(
					ctx,
					tx,
					propertyID,
					invoiceID,
				)
			if err != nil {
				return err
			}

			if err := requireDraftInvoice(
				invoice,
			); err != nil {
				return err
			}

			now := c.now()

			if err := mutation(
				tx,
				invoice,
				now,
			); err != nil {
				return err
			}

			totals, err :=
				c.calculateInvoiceTotals(
					ctx,
					tx,
					invoice,
				)
			if err != nil {
				return err
			}

			if err := c.repository.UpdateInvoiceTotals(
				ctx,
				tx,
				propertyID,
				invoiceID,
				totals,
				now,
			); err != nil {
				return err
			}

			updated, err =
				c.repository.GetInvoiceByPropertyAndID(
					ctx,
					tx,
					propertyID,
					invoiceID,
				)
			if err != nil {
				return err
			}

			return ValidateInvoice(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrInvoiceUpdatePersistence(
			errors.New(
				"draft mutation completed without an invoice result",
			),
		)
	}

	return updated, nil
}

// -------------------------------------------------------------------------
// Internal Calculation
// -------------------------------------------------------------------------

func (c *InvoiceCoordinator) calculateInvoiceTotals(
	ctx context.Context,
	tx database.Querier,
	invoice *Invoice,
) (Totals, error) {
	if invoice == nil {
		return Totals{},
			ErrInvoiceUpdatePersistence(
				errors.New(
					"invoice must not be nil",
				),
			)
	}

	lineItems, err :=
		c.repository.ListAllLineItems(
			ctx,
			tx,
			invoice.PropertyID,
			invoice.ID,
		)
	if err != nil {
		return Totals{}, err
	}

	adjustments, err :=
		c.repository.ListAllAdjustments(
			ctx,
			tx,
			invoice.PropertyID,
			invoice.ID,
		)
	if err != nil {
		return Totals{}, err
	}

	return CalculateTotals(
		*invoice,
		lineItems,
		adjustments,
	)
}

// -------------------------------------------------------------------------
// Draft Guard
// -------------------------------------------------------------------------

func requireDraftInvoice(
	invoice *Invoice,
) error {
	if invoice == nil {
		return ErrInvoiceUpdatePersistence(
			errors.New(
				"invoice must not be nil",
			),
		)
	}

	if invoice.IsDeleted() {
		return ErrInvoiceDeleted(invoice.ID)
	}

	if invoice.Status != InvoiceStatusDraft {
		return ErrInvoiceNotDraft(
			invoice.ID,
			invoice.Status,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Safe Minor-Unit Arithmetic
// -------------------------------------------------------------------------

func safeAddMinor(
	left int64,
	right int64,
) (int64, error) {
	if right > 0 &&
		left > math.MaxInt64-right {
		return 0, ErrInvoiceUpdatePersistence(
			errors.New(
				"billing amount overflow",
			),
		)
	}

	if right < 0 &&
		left < math.MinInt64-right {
		return 0, ErrInvoiceUpdatePersistence(
			errors.New(
				"billing amount underflow",
			),
		)
	}

	return left + right, nil
}

func safeSubtractMinor(
	left int64,
	right int64,
) (int64, error) {
	if right == math.MinInt64 {
		if left >= 0 {
			return 0, ErrInvoiceUpdatePersistence(
				errors.New(
					"billing amount overflow",
				),
			)
		}

		return left - right, nil
	}

	return safeAddMinor(
		left,
		-right,
	)
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (c *InvoiceCoordinator) ensureReady() error {
	if c == nil {
		return errors.New(
			"billing invoice coordinator is not initialized",
		)
	}

	if c.repository == nil {
		return errors.New(
			"billing repository is not initialized",
		)
	}

	if c.transactions == nil {
		return errors.New(
			"billing transaction manager is not initialized",
		)
	}

	if c.clock == nil {
		return errors.New(
			"billing clock is not initialized",
		)
	}

	return nil
}

func (c *InvoiceCoordinator) now() time.Time {
	return c.clock().UTC()
}
