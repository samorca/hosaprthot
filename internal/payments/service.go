package payments

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/demo"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Clock returns the current time.
type Clock func() time.Time

// IDGenerator creates payments-domain identifiers.
type IDGenerator func() (identifiers.ID, error)

// TransactionManager executes a callback inside one database transaction.
type TransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(database.Querier) error,
	) error
}

// GuestReader validates optional guest relationships.
type GuestReader interface {
	GetGuestForPayments(
		ctx context.Context,
		propertyID identifiers.ID,
		guestID identifiers.ID,
	) (*GuestSnapshot, error)
}

// GuestSnapshot contains the guest identity required by payments.
type GuestSnapshot struct {
	ID identifiers.ID

	PropertyID identifiers.ID
}

// BillingReader provides the invoice information required before creating an
// allocation.
type BillingReader interface {
	GetInvoiceForPayment(
		ctx context.Context,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
	) (*InvoiceSnapshot, error)
}

// InvoiceSnapshot contains the billing information required by payments.
type InvoiceSnapshot struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	Currency string

	BalanceMinor int64

	Payable bool
}

// BillingWriter projects a committed payment allocation into billing.
//
// This is not a provider operation. It updates billing's paid/balance
// projection after the payment allocation has been persisted.
type BillingWriter interface {
	AllocatePayment(
		ctx context.Context,
		propertyID identifiers.ID,
		allocation BillingAllocation,
	) error
}

// ServiceConfig contains payments service dependencies.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Transactions TransactionManager

	Providers ProviderRegistry

	Guests GuestReader

	BillingReader BillingReader
	BillingWriter BillingWriter

	Clock       Clock
	IDGenerator IDGenerator
}

// Service coordinates payment, allocation, provider, refund, and billing
// projection workflows.
type Service struct {
	repository Repository
	db         database.Querier

	transactions TransactionManager

	providers ProviderRegistry

	guests GuestReader

	billingReader BillingReader
	billingWriter BillingWriter

	clock      Clock
	generateID IDGenerator
}

// NewService creates the payments service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"payments repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"payments database must not be nil",
		)
	}

	if cfg.Transactions == nil {
		return nil, errors.New(
			"payments transaction manager must not be nil",
		)
	}

	if cfg.Providers == nil {
		return nil, errors.New(
			"payments provider registry must not be nil",
		)
	}

	if cfg.Guests == nil {
		return nil, errors.New(
			"payments guest reader must not be nil",
		)
	}

	if cfg.BillingReader == nil {
		return nil, errors.New(
			"payments billing reader must not be nil",
		)
	}

	if cfg.BillingWriter == nil {
		return nil, errors.New(
			"payments billing writer must not be nil",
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

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		transactions: cfg.Transactions,

		providers: cfg.Providers,

		guests: cfg.Guests,

		billingReader: cfg.BillingReader,

		billingWriter: cfg.BillingWriter,

		clock:      clock,
		generateID: generateID,
	}, nil
}

// -------------------------------------------------------------------------
// Payment Creation
// -------------------------------------------------------------------------

func (s *Service) CreatePayment(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreatePaymentInput,
) (*Payment, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreatePaymentInput(input)

	if err := ValidateCreatePaymentInput(
		input,
	); err != nil {
		return nil, err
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

	// Fast idempotency lookup.
	//
	// Database uniqueness remains authoritative if concurrent creation races.
	if input.IdempotencyKey != nil {
		existing, err :=
			s.repository.GetPaymentByIdempotencyKey(
				ctx,
				s.db,
				propertyID,
				*input.IdempotencyKey,
			)

		if err == nil && existing != nil {
			return existing, nil
		}
	}

	if input.Provider != nil &&
		input.ProviderPaymentID != nil {
		exists, err :=
			s.repository.ExistsProviderPayment(
				ctx,
				s.db,
				*input.Provider,
				*input.ProviderPaymentID,
				nil,
			)
		if err != nil {
			return nil, err
		}

		if exists {
			return nil,
				ErrProviderPaymentAlreadyExists(
					*input.Provider,
					*input.ProviderPaymentID,
				)
		}
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrPaymentCreatePersistence(
			err,
		)
	}

	now := s.now()

	payment := &Payment{
		ID: id,

		PropertyID: propertyID,

		GuestID: cloneIdentifierPointer(
			input.GuestID,
		),
		ReservationID: cloneIdentifierPointer(
			input.ReservationID,
		),

		Status: StatusPending,

		Method: input.Method,

		Currency: input.Currency,

		AmountMinor: input.AmountMinor,

		RefundedMinor: 0,

		NetMinor: input.AmountMinor,

		Provider: cloneStringPointer(
			input.Provider,
		),

		ProviderPaymentID: cloneStringPointer(
			input.ProviderPaymentID,
		),

		IdempotencyKey: cloneStringPointer(
			input.IdempotencyKey,
		),

		Description: cloneStringPointer(
			input.Description,
		),

		CreatedAt: now,
		UpdatedAt: now,
	}

	newPayment := NewPayment{
		ID: payment.ID,

		PropertyID: payment.PropertyID,

		GuestID: cloneIdentifierPointer(
			payment.GuestID,
		),

		Status: payment.Status,

		Method: payment.Method,

		Currency: payment.Currency,

		AmountMinor: payment.AmountMinor,

		RefundedMinor: payment.RefundedMinor,

		NetMinor: payment.NetMinor,

		Provider: cloneStringPointer(
			payment.Provider,
		),

		ProviderPaymentID: cloneStringPointer(
			payment.ProviderPaymentID,
		),

		IdempotencyKey: cloneStringPointer(
			payment.IdempotencyKey,
		),

		Description: cloneStringPointer(
			payment.Description,
		),
	}

	if err := ValidateNewPayment(
		newPayment,
	); err != nil {
		return nil, err
	}

	if err := ValidatePayment(
		*payment,
	); err != nil {
		return nil, err
	}

	if err := s.repository.CreatePayment(
		ctx,
		s.db,
		payment,
	); err != nil {
		return nil, err
	}

	return payment, nil
}

// -------------------------------------------------------------------------
// Payment Retrieval
// -------------------------------------------------------------------------

func (s *Service) GetPayment(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
) (*Payment, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidatePaymentLookup(
		propertyID,
		paymentID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetPaymentByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		paymentID,
	)
}

func (s *Service) GetPaymentView(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
) (*PaymentView, error) {
	payment, err := s.GetPayment(
		ctx,
		propertyID,
		paymentID,
	)
	if err != nil {
		return nil, err
	}

	allocations, err :=
		s.repository.ListAllAllocations(
			ctx,
			s.db,
			propertyID,
			paymentID,
		)
	if err != nil {
		return nil, err
	}

	refunds, err :=
		s.repository.ListAllRefunds(
			ctx,
			s.db,
			propertyID,
			paymentID,
		)
	if err != nil {
		return nil, err
	}

	return &PaymentView{
		Payment: *payment,

		Allocations: allocations,

		Refunds: refunds,
	}, nil
}

func (s *Service) ListPayments(
	ctx context.Context,
	filter PaymentListFilter,
	page pagination.Params,
) ([]Payment, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizePaymentListFilter(filter)

	if err := ValidatePaymentListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	payments, total, err :=
		s.repository.ListPayments(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return payments, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// Payment Metadata
// -------------------------------------------------------------------------

func (s *Service) UpdatePayment(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input UpdatePaymentInput,
) (*Payment, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeUpdatePaymentInput(input)

	if err := ValidateUpdatePaymentInput(
		input,
	); err != nil {
		return nil, err
	}

	payment, err :=
		s.repository.GetPaymentByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			paymentID,
		)
	if err != nil {
		return nil, err
	}

	if payment.IsDeleted() {
		return nil, ErrPaymentDeleted(paymentID)
	}

	update := UpdatePayment{
		Description: cloneStringPointer(
			input.Description,
		),
	}

	if err := ValidateUpdatePayment(
		update,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdatePayment(
		ctx,
		s.db,
		propertyID,
		paymentID,
		update,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetPaymentByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		paymentID,
	)
}

// -------------------------------------------------------------------------
// Local Payment Lifecycle
// -------------------------------------------------------------------------

func (s *Service) StartPayment(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input StartPaymentInput,
) (*Payment, error) {
	input = NormalizeStartPaymentInput(input)

	if err := ValidateStartPaymentInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionPayment(
		ctx,
		propertyID,
		paymentID,
		func(
			tx database.Querier,
			payment *Payment,
			now time.Time,
		) error {
			if payment.Status == StatusProcessing {
				return ErrPaymentAlreadyProcessing(
					paymentID,
				)
			}

			if !payment.Status.CanStart() {
				return ErrInvalidPaymentTransition(
					payment.Status,
					StatusProcessing,
				)
			}

			return s.repository.StartPayment(
				ctx,
				tx,
				propertyID,
				paymentID,
				input,
				now,
			)
		},
	)
}

func (s *Service) SucceedPayment(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input SucceedPaymentInput,
) (*Payment, error) {
	input = NormalizeSucceedPaymentInput(input)

	if err := ValidateSucceedPaymentInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionPayment(
		ctx,
		propertyID,
		paymentID,
		func(
			tx database.Querier,
			payment *Payment,
			now time.Time,
		) error {
			if payment.Status == StatusSucceeded {
				return ErrPaymentAlreadySucceeded(
					paymentID,
				)
			}

			if !payment.Status.CanSucceed() {
				return ErrPaymentNotProcessing(
					paymentID,
					payment.Status,
				)
			}

			return s.repository.SucceedPayment(
				ctx,
				tx,
				propertyID,
				paymentID,
				input,
				now,
			)
		},
	)
}

func (s *Service) FailPayment(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input FailPaymentInput,
) (*Payment, error) {
	input = NormalizeFailPaymentInput(input)

	if err := ValidateFailPaymentInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionPayment(
		ctx,
		propertyID,
		paymentID,
		func(
			tx database.Querier,
			payment *Payment,
			now time.Time,
		) error {
			if payment.Status == StatusFailed {
				return ErrPaymentAlreadyFailed(
					paymentID,
				)
			}

			if !payment.Status.CanFail() {
				return ErrInvalidPaymentTransition(
					payment.Status,
					StatusFailed,
				)
			}

			return s.repository.FailPayment(
				ctx,
				tx,
				propertyID,
				paymentID,
				input,
				now,
			)
		},
	)
}

func (s *Service) CancelPayment(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input CancelPaymentInput,
) (*Payment, error) {
	input = NormalizeCancelPaymentInput(input)

	if err := ValidateCancelPaymentInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionPayment(
		ctx,
		propertyID,
		paymentID,
		func(
			tx database.Querier,
			payment *Payment,
			now time.Time,
		) error {
			if payment.Status == StatusCancelled {
				return ErrPaymentAlreadyCancelled(
					paymentID,
				)
			}

			if !payment.Status.CanCancel() {
				return ErrPaymentCannotCancel(
					paymentID,
					payment.Status,
				)
			}

			return s.repository.CancelPayment(
				ctx,
				tx,
				propertyID,
				paymentID,
				input,
				now,
			)
		},
	)
}

// -------------------------------------------------------------------------
// Provider Payment Processing
// -------------------------------------------------------------------------

// ProcessWithProvider creates/starts a payment with the configured provider.
//
// The external provider call is deliberately performed outside the database
// transaction. Its normalized result is then reconciled locally.
func (s *Service) ProcessWithProvider(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	providerName string,
	paymentMethodRef *string,
) (*Payment, error) {
	return s.ProcessWithProviderOptions(
		ctx,
		propertyID,
		paymentID,
		providerName,
		paymentMethodRef,
		ProviderCheckoutOptions{},
	)
}

type ProviderCheckoutOptions struct {
	CustomerEmail string
}

func (s *Service) ProcessWithProviderOptions(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	providerName string,
	paymentMethodRef *string,
	options ProviderCheckoutOptions,
) (*Payment, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := demo.RequireExternalServicesAllowed(ctx, s.db, propertyID); err != nil {
		return nil, err
	}

	payment, err := s.GetPayment(
		ctx,
		propertyID,
		paymentID,
	)
	if err != nil {
		return nil, err
	}

	if payment.IsDeleted() {
		return nil, ErrPaymentDeleted(paymentID)
	}

	normalizedProvider := NormalizeProvider(providerName)
	if payment.Status == StatusProcessing {
		if payment.Provider != nil &&
			NormalizeProvider(*payment.Provider) == normalizedProvider &&
			payment.CheckoutURL != nil {
			return payment, nil
		}
		return nil, ErrPaymentAlreadyProcessing(paymentID)
	}

	if payment.Status != StatusPending {
		return nil, ErrInvalidPaymentTransition(
			payment.Status,
			StatusProcessing,
		)
	}

	provider, err := s.providers.Get(
		normalizedProvider,
	)
	if err != nil {
		return nil, ErrProviderFailure(
			operationPaymentStart,
			err,
		)
	}

	metadata := map[string]string{
		"payment_id":  payment.ID.String(),
		"property_id": payment.PropertyID.String(),
	}
	if customerEmail := strings.TrimSpace(options.CustomerEmail); customerEmail != "" {
		metadata["customer_email"] = customerEmail
	}
	if payment.ReservationID != nil {
		metadata["reservation_id"] = payment.ReservationID.String()
	}

	request := ProviderPaymentRequest{
		PaymentID: payment.ID,

		PropertyID: payment.PropertyID,

		AmountMinor: payment.AmountMinor,

		Currency: payment.Currency,

		Method: payment.Method,

		PaymentMethodRef: cloneStringPointer(
			paymentMethodRef,
		),

		IdempotencyKey: cloneStringPointer(
			payment.IdempotencyKey,
		),

		Description: cloneStringPointer(
			payment.Description,
		),

		Metadata: metadata,
	}

	if err := ValidateProviderPaymentRequest(
		request,
	); err != nil {
		return nil, err
	}

	result, err := provider.CreatePayment(
		ctx,
		request,
	)
	if err != nil {
		return nil, ErrProviderFailure(
			operationPaymentStart,
			err,
		)
	}

	if result == nil {
		return nil, ErrProviderFailure(
			operationPaymentStart,
			errors.New(
				"provider returned nil payment result",
			),
		)
	}

	if err := ValidateProviderPaymentResult(
		*result,
	); err != nil {
		return nil, ErrProviderFailure(
			operationPaymentStart,
			err,
		)
	}

	if result.AmountMinor != payment.AmountMinor {
		return nil, ErrProviderFailure(
			operationPaymentStart,
			errors.New(
				"provider payment amount does not match local payment",
			),
		)
	}

	if NormalizeCurrency(result.Currency) !=
		NormalizeCurrency(payment.Currency) {
		return nil, ErrProviderFailure(
			operationPaymentStart,
			errors.New(
				"provider payment currency does not match local payment",
			),
		)
	}

	reference := result.Reference()

	started, err := s.ensurePaymentProcessing(
		ctx,
		propertyID,
		paymentID,
		reference,
	)
	if err != nil {
		return nil, err
	}

	processed, err := s.applyProviderPaymentResult(
		ctx,
		started,
		*result,
	)
	if err != nil {
		return nil, err
	}
	if checkoutURL := strings.TrimSpace(result.Metadata["authorization_url"]); checkoutURL != "" {
		if err := s.repository.UpdateProviderCheckoutURL(
			ctx,
			s.db,
			propertyID,
			paymentID,
			checkoutURL,
			s.now(),
		); err != nil {
			return nil, err
		}
		processed.CheckoutURL = &checkoutURL
	}
	return processed, nil
}

// ReconcilePayment retrieves the provider's current state and applies it to
// the local payment.
func (s *Service) ReconcilePayment(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
) (*Payment, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := demo.RequireExternalServicesAllowed(ctx, s.db, propertyID); err != nil {
		return nil, err
	}

	payment, err := s.GetPayment(
		ctx,
		propertyID,
		paymentID,
	)
	if err != nil {
		return nil, err
	}

	reference := payment.ProviderReference()
	if reference == nil {
		return nil, ErrProviderReferenceIncomplete()
	}

	provider, err := s.providers.Get(
		reference.Provider,
	)
	if err != nil {
		return nil, ErrProviderFailure(
			operationPaymentGet,
			err,
		)
	}

	result, err := provider.GetPayment(
		ctx,
		reference.PaymentID,
	)
	if err != nil {
		return nil, ErrProviderFailure(
			operationPaymentGet,
			err,
		)
	}

	if result == nil {
		return nil, ErrProviderFailure(
			operationPaymentGet,
			errors.New(
				"provider returned nil payment result",
			),
		)
	}

	if err := ValidateProviderPaymentResult(
		*result,
	); err != nil {
		return nil, ErrProviderFailure(
			operationPaymentGet,
			err,
		)
	}

	if result.AmountMinor != payment.AmountMinor ||
		NormalizeCurrency(result.Currency) !=
			NormalizeCurrency(payment.Currency) {
		return nil, ErrProviderFailure(
			operationPaymentGet,
			errors.New(
				"provider payment does not match local payment amount or currency",
			),
		)
	}

	return s.applyProviderPaymentResult(
		ctx,
		payment,
		*result,
	)
}

func (s *Service) ensurePaymentProcessing(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	reference ProviderReference,
) (*Payment, error) {
	payment, err := s.GetPayment(
		ctx,
		propertyID,
		paymentID,
	)
	if err != nil {
		return nil, err
	}

	if payment.Status == StatusProcessing {
		return payment, nil
	}

	if payment.Status != StatusPending {
		return payment, nil
	}

	provider := NormalizeProvider(
		reference.Provider,
	)

	providerPaymentID :=
		reference.PaymentID

	return s.StartPayment(
		ctx,
		propertyID,
		paymentID,
		StartPaymentInput{
			Provider: &provider,

			ProviderPaymentID: &providerPaymentID,
		},
	)
}

func (s *Service) applyProviderPaymentResult(
	ctx context.Context,
	payment *Payment,
	result ProviderPaymentResult,
) (*Payment, error) {
	if payment == nil {
		return nil, errors.New(
			"payment must not be nil",
		)
	}

	reference := result.Reference()

	provider := NormalizeProvider(
		reference.Provider,
	)

	providerPaymentID :=
		reference.PaymentID

	status, err := PaymentStatusFromProvider(
		result.Status,
	)
	if err != nil {
		return nil, ErrProviderFailure(
			operationPaymentUpdate,
			err,
		)
	}

	switch status {
	case StatusPending,
		StatusProcessing:
		if payment.Status == StatusPending {
			return s.StartPayment(
				ctx,
				payment.PropertyID,
				payment.ID,
				StartPaymentInput{
					Provider: &provider,

					ProviderPaymentID: &providerPaymentID,
				},
			)
		}

		return s.GetPayment(
			ctx,
			payment.PropertyID,
			payment.ID,
		)

	case StatusSucceeded:
		current, err := s.GetPayment(
			ctx,
			payment.PropertyID,
			payment.ID,
		)
		if err != nil {
			return nil, err
		}

		if current.Status == StatusSucceeded {
			return current, nil
		}

		return s.SucceedPayment(
			ctx,
			payment.PropertyID,
			payment.ID,
			SucceedPaymentInput{
				Provider: &provider,

				ProviderPaymentID: &providerPaymentID,
			},
		)

	case StatusFailed:
		code := NormalizeOptionalString(
			result.FailureCode,
		)

		message := NormalizeOptionalString(
			result.FailureMessage,
		)

		if code == nil && message == nil {
			fallback :=
				"payment provider reported failure"

			message = &fallback
		}

		return s.FailPayment(
			ctx,
			payment.PropertyID,
			payment.ID,
			FailPaymentInput{
				FailureCode: code,

				FailureMessage: message,
			},
		)

	case StatusCancelled:
		return s.CancelPayment(
			ctx,
			payment.PropertyID,
			payment.ID,
			CancelPaymentInput{},
		)

	default:
		return nil, ErrProviderFailure(
			operationPaymentUpdate,
			errors.New(
				"unsupported provider payment state",
			),
		)
	}
}

// -------------------------------------------------------------------------
// Allocations
// -------------------------------------------------------------------------

func (s *Service) CreateAllocation(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input CreateAllocationInput,
) (*Allocation, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateCreateAllocationInput(
		input,
	); err != nil {
		return nil, err
	}

	invoice, err :=
		s.billingReader.GetInvoiceForPayment(
			ctx,
			propertyID,
			input.InvoiceID,
		)
	if err != nil {
		return nil, ErrAllocationCreatePersistence(
			err,
		)
	}

	if invoice == nil ||
		invoice.ID != input.InvoiceID ||
		invoice.PropertyID != propertyID {
		return nil, ErrInvoicePropertyMismatch()
	}

	if !invoice.Payable {
		return nil,
			ErrAllocationExceedsInvoiceBalance(
				invoice.ID,
				invoice.BalanceMinor,
				input.AmountMinor,
			)
	}

	if input.AmountMinor >
		invoice.BalanceMinor {
		return nil,
			ErrAllocationExceedsInvoiceBalance(
				invoice.ID,
				invoice.BalanceMinor,
				input.AmountMinor,
			)
	}

	allocationID, err := s.generateID()
	if err != nil {
		return nil, ErrAllocationCreatePersistence(
			err,
		)
	}

	var created *Allocation

	err = s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			payment, err :=
				s.repository.GetPaymentForUpdate(
					ctx,
					tx,
					propertyID,
					paymentID,
				)
			if err != nil {
				return err
			}

			if payment.IsDeleted() {
				return ErrPaymentDeleted(paymentID)
			}

			if payment.Status != StatusSucceeded {
				return ErrPaymentNotSuccessfulForAllocation(
					paymentID,
					payment.Status,
				)
			}

			if NormalizeCurrency(
				payment.Currency,
			) != NormalizeCurrency(
				invoice.Currency,
			) {
				return ErrAllocationCurrencyMismatch(
					payment.Currency,
					invoice.Currency,
				)
			}

			exists, err :=
				s.repository.ExistsAllocation(
					ctx,
					tx,
					propertyID,
					paymentID,
					invoice.ID,
					nil,
				)
			if err != nil {
				return err
			}

			if exists {
				return ErrAllocationAlreadyExists(
					paymentID,
					invoice.ID,
				)
			}

			allocated, err :=
				s.repository.SumAllocatedMinor(
					ctx,
					tx,
					propertyID,
					paymentID,
				)
			if err != nil {
				return err
			}

			requestedTotal, err :=
				safePaymentAdd(
					allocated,
					input.AmountMinor,
				)
			if err != nil {
				return err
			}

			// A refund may reduce the economically available value of a
			// successful payment, so allocations are constrained by NetMinor.
			if requestedTotal > payment.NetMinor {
				return ErrAllocationExceedsPayment(
					paymentID,
					payment.NetMinor,
					allocated,
					input.AmountMinor,
				)
			}

			now := s.now()

			allocation := &Allocation{
				ID: allocationID,

				PropertyID: propertyID,

				PaymentID: paymentID,
				InvoiceID: invoice.ID,

				AmountMinor: input.AmountMinor,

				CreatedAt: now,
			}

			if err := ValidateAllocation(
				*allocation,
			); err != nil {
				return err
			}

			if err := s.repository.CreateAllocation(
				ctx,
				tx,
				allocation,
			); err != nil {
				return err
			}

			created = allocation

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	if created == nil {
		return nil, ErrAllocationCreatePersistence(
			errors.New(
				"allocation transaction completed without a result",
			),
		)
	}

	// Cross-domain projection occurs after the local transaction commits.
	//
	// The provider/payment database transaction must not be held while
	// invoking another domain.
	if err := s.billingWriter.AllocatePayment(
		ctx,
		propertyID,
		BillingAllocation{
			InvoiceID: created.InvoiceID,

			AmountMinor: created.AmountMinor,
		},
	); err != nil {
		return created, ErrAllocationPersistence(
			operationAllocationCreate,
			err,
		)
	}

	return created, nil
}

func (s *Service) GetAllocation(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	allocationID identifiers.ID,
) (*Allocation, error) {
	if err := ValidateAllocationLookup(
		propertyID,
		paymentID,
		allocationID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetAllocationByPaymentAndID(
		ctx,
		s.db,
		propertyID,
		paymentID,
		allocationID,
	)
}

func (s *Service) ListAllocations(
	ctx context.Context,
	filter AllocationListFilter,
	page pagination.Params,
) ([]Allocation, pagination.Meta, error) {
	filter = NormalizeAllocationListFilter(
		filter,
	)

	if err := ValidateAllocationListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	allocations, total, err :=
		s.repository.ListAllocations(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return allocations, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// Refund Creation
// -------------------------------------------------------------------------

func (s *Service) CreateRefund(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input CreateRefundInput,
) (*Refund, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreateRefundInput(input)

	if err := ValidateCreateRefundInput(
		input,
	); err != nil {
		return nil, err
	}

	if input.IdempotencyKey != nil {
		existing, err :=
			s.repository.GetRefundByIdempotencyKey(
				ctx,
				s.db,
				propertyID,
				*input.IdempotencyKey,
			)

		if err == nil && existing != nil {
			return existing, nil
		}
	}

	refundID, err := s.generateID()
	if err != nil {
		return nil, ErrRefundCreatePersistence(err)
	}

	var created *Refund

	err = s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			payment, err :=
				s.repository.GetPaymentForUpdate(
					ctx,
					tx,
					propertyID,
					paymentID,
				)
			if err != nil {
				return err
			}

			if payment.IsDeleted() {
				return ErrPaymentDeleted(paymentID)
			}

			if payment.Status != StatusSucceeded {
				return ErrPaymentNotRefundable(
					paymentID,
					payment.Status,
				)
			}

			successfulRefunds, err :=
				s.repository.SumSuccessfulRefundMinor(
					ctx,
					tx,
					propertyID,
					paymentID,
					nil,
				)
			if err != nil {
				return err
			}

			requestedTotal, err :=
				safePaymentAdd(
					successfulRefunds,
					input.AmountMinor,
				)
			if err != nil {
				return err
			}

			if requestedTotal >
				payment.AmountMinor {
				return ErrRefundExceedsPayment(
					paymentID,
					payment.AmountMinor-
						successfulRefunds,
					input.AmountMinor,
				)
			}

			now := s.now()

			refund := &Refund{
				ID: refundID,

				PropertyID: propertyID,
				PaymentID:  paymentID,

				Status: RefundStatusPending,

				AmountMinor: input.AmountMinor,

				Reason: cloneStringPointer(
					input.Reason,
				),

				IdempotencyKey: cloneStringPointer(
					input.IdempotencyKey,
				),

				CreatedAt: now,
				UpdatedAt: now,
			}

			if err := ValidateRefund(
				*refund,
			); err != nil {
				return err
			}

			if err := s.repository.CreateRefund(
				ctx,
				tx,
				refund,
			); err != nil {
				return err
			}

			created = refund

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	if created == nil {
		return nil, ErrRefundCreatePersistence(
			errors.New(
				"refund transaction completed without a result",
			),
		)
	}

	return created, nil
}

// -------------------------------------------------------------------------
// Refund Retrieval
// -------------------------------------------------------------------------

func (s *Service) GetRefund(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
) (*Refund, error) {
	if err := ValidateRefundLookup(
		propertyID,
		paymentID,
		refundID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetRefundByPaymentAndID(
		ctx,
		s.db,
		propertyID,
		paymentID,
		refundID,
	)
}

func (s *Service) ListRefunds(
	ctx context.Context,
	filter RefundListFilter,
	page pagination.Params,
) ([]Refund, pagination.Meta, error) {
	filter = NormalizeRefundListFilter(filter)

	if err := ValidateRefundListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	refunds, total, err :=
		s.repository.ListRefunds(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return refunds, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// Refund Lifecycle
// -------------------------------------------------------------------------

func (s *Service) StartRefund(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	input StartRefundInput,
) (*Refund, error) {
	input = NormalizeStartRefundInput(input)

	if err := ValidateStartRefundInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionRefund(
		ctx,
		propertyID,
		paymentID,
		refundID,
		func(
			tx database.Querier,
			refund *Refund,
			now time.Time,
		) error {
			if refund.Status ==
				RefundStatusProcessing {
				return ErrRefundAlreadyProcessing(
					refundID,
				)
			}

			if !refund.Status.CanStart() {
				return ErrInvalidRefundTransition(
					refund.Status,
					RefundStatusProcessing,
				)
			}

			return s.repository.StartRefund(
				ctx,
				tx,
				propertyID,
				paymentID,
				refundID,
				input,
				now,
			)
		},
	)
}

// SucceedRefund atomically succeeds the refund and updates the parent
// payment's refunded/net projection.
func (s *Service) SucceedRefund(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	input SucceedRefundInput,
) (*Refund, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeSucceedRefundInput(input)

	if err := ValidateSucceedRefundInput(
		input,
	); err != nil {
		return nil, err
	}

	var updated *Refund

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			payment, err :=
				s.repository.GetPaymentForUpdate(
					ctx,
					tx,
					propertyID,
					paymentID,
				)
			if err != nil {
				return err
			}

			if payment.IsDeleted() {
				return ErrPaymentDeleted(paymentID)
			}

			if payment.Status != StatusSucceeded {
				return ErrPaymentNotRefundable(
					paymentID,
					payment.Status,
				)
			}

			refund, err :=
				s.repository.GetRefundForUpdate(
					ctx,
					tx,
					propertyID,
					paymentID,
					refundID,
				)
			if err != nil {
				return err
			}

			if refund.IsDeleted() {
				return ErrRefundDeleted(refundID)
			}

			if refund.Status ==
				RefundStatusSucceeded {
				return ErrRefundAlreadySucceeded(
					refundID,
				)
			}

			if !refund.Status.CanSucceed() {
				return ErrRefundNotProcessing(
					refundID,
					refund.Status,
				)
			}

			otherSuccessful, err :=
				s.repository.SumSuccessfulRefundMinor(
					ctx,
					tx,
					propertyID,
					paymentID,
					&refund.ID,
				)
			if err != nil {
				return err
			}

			refundedMinor, err :=
				safePaymentAdd(
					otherSuccessful,
					refund.AmountMinor,
				)
			if err != nil {
				return err
			}

			if refundedMinor >
				payment.AmountMinor {
				return ErrRefundExceedsPayment(
					paymentID,
					payment.AmountMinor-
						otherSuccessful,
					refund.AmountMinor,
				)
			}

			netMinor :=
				payment.AmountMinor -
					refundedMinor

			now := s.now()

			if err := s.repository.SucceedRefund(
				ctx,
				tx,
				propertyID,
				paymentID,
				refundID,
				input,
				now,
			); err != nil {
				return err
			}

			if err :=
				s.repository.UpdateRefundedAmounts(
					ctx,
					tx,
					propertyID,
					paymentID,
					refundedMinor,
					netMinor,
					now,
				); err != nil {
				return err
			}

			updated, err =
				s.repository.GetRefundByPaymentAndID(
					ctx,
					tx,
					propertyID,
					paymentID,
					refundID,
				)
			if err != nil {
				return err
			}

			return ValidateRefund(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrRefundUpdatePersistence(
			errors.New(
				"refund completion produced no result",
			),
		)
	}

	return updated, nil
}

func (s *Service) FailRefund(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	input FailRefundInput,
) (*Refund, error) {
	input = NormalizeFailRefundInput(input)

	if err := ValidateFailRefundInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionRefund(
		ctx,
		propertyID,
		paymentID,
		refundID,
		func(
			tx database.Querier,
			refund *Refund,
			now time.Time,
		) error {
			if refund.Status ==
				RefundStatusFailed {
				return ErrRefundAlreadyFailed(
					refundID,
				)
			}

			if !refund.Status.CanFail() {
				return ErrInvalidRefundTransition(
					refund.Status,
					RefundStatusFailed,
				)
			}

			return s.repository.FailRefund(
				ctx,
				tx,
				propertyID,
				paymentID,
				refundID,
				input,
				now,
			)
		},
	)
}

func (s *Service) CancelRefund(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	input CancelRefundInput,
) (*Refund, error) {
	input = NormalizeCancelRefundInput(input)

	if err := ValidateCancelRefundInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionRefund(
		ctx,
		propertyID,
		paymentID,
		refundID,
		func(
			tx database.Querier,
			refund *Refund,
			now time.Time,
		) error {
			if refund.Status ==
				RefundStatusCancelled {
				return ErrRefundAlreadyCancelled(
					refundID,
				)
			}

			if !refund.Status.CanCancel() {
				return ErrRefundCannotCancel(
					refundID,
					refund.Status,
				)
			}

			return s.repository.CancelRefund(
				ctx,
				tx,
				propertyID,
				paymentID,
				refundID,
				input,
				now,
			)
		},
	)
}

// -------------------------------------------------------------------------
// Provider Refund Processing
// -------------------------------------------------------------------------

func (s *Service) ProcessRefundWithProvider(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
) (*Refund, error) {
	payment, err := s.GetPayment(
		ctx,
		propertyID,
		paymentID,
	)
	if err != nil {
		return nil, err
	}

	if err := demo.RequireExternalServicesAllowed(ctx, s.db, propertyID); err != nil {
		return nil, err
	}

	if payment.Status != StatusSucceeded {
		return nil, ErrPaymentNotRefundable(
			paymentID,
			payment.Status,
		)
	}

	reference := payment.ProviderReference()
	if reference == nil {
		return nil, ErrProviderReferenceIncomplete()
	}

	refund, err := s.GetRefund(
		ctx,
		propertyID,
		paymentID,
		refundID,
	)
	if err != nil {
		return nil, err
	}

	if refund.Status != RefundStatusPending {
		return nil, ErrInvalidRefundTransition(
			refund.Status,
			RefundStatusProcessing,
		)
	}

	provider, err := s.providers.Get(
		reference.Provider,
	)
	if err != nil {
		return nil, ErrProviderFailure(
			operationRefundStart,
			err,
		)
	}

	request := ProviderRefundRequest{
		RefundID: refund.ID,

		PaymentID: payment.ID,

		PropertyID: propertyID,

		ProviderPaymentID: reference.PaymentID,

		AmountMinor: refund.AmountMinor,

		Currency: payment.Currency,

		IdempotencyKey: cloneStringPointer(
			refund.IdempotencyKey,
		),

		Reason: cloneStringPointer(
			refund.Reason,
		),
	}

	if err := ValidateProviderRefundRequest(
		request,
	); err != nil {
		return nil, err
	}

	result, err := provider.CreateRefund(
		ctx,
		request,
	)
	if err != nil {
		return nil, ErrProviderFailure(
			operationRefundStart,
			err,
		)
	}

	if result == nil {
		return nil, ErrProviderFailure(
			operationRefundStart,
			errors.New(
				"provider returned nil refund result",
			),
		)
	}

	if err := ValidateProviderRefundResult(
		*result,
	); err != nil {
		return nil, ErrProviderFailure(
			operationRefundStart,
			err,
		)
	}

	if result.AmountMinor != refund.AmountMinor ||
		NormalizeCurrency(result.Currency) !=
			NormalizeCurrency(payment.Currency) {
		return nil, ErrProviderFailure(
			operationRefundStart,
			errors.New(
				"provider refund does not match local refund amount or currency",
			),
		)
	}

	providerRefundID :=
		result.ProviderRefundID

	started, err := s.StartRefund(
		ctx,
		propertyID,
		paymentID,
		refundID,
		StartRefundInput{
			ProviderRefundID: &providerRefundID,
		},
	)
	if err != nil {
		return nil, err
	}

	return s.applyProviderRefundResult(
		ctx,
		payment,
		started,
		*result,
	)
}

func (s *Service) ReconcileRefund(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
) (*Refund, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := demo.RequireExternalServicesAllowed(ctx, s.db, propertyID); err != nil {
		return nil, err
	}

	payment, err := s.GetPayment(
		ctx,
		propertyID,
		paymentID,
	)
	if err != nil {
		return nil, err
	}

	reference := payment.ProviderReference()
	if reference == nil {
		return nil, ErrProviderReferenceIncomplete()
	}

	refund, err := s.GetRefund(
		ctx,
		propertyID,
		paymentID,
		refundID,
	)
	if err != nil {
		return nil, err
	}

	if refund.ProviderRefundID == nil {
		return nil, ErrProviderFailure(
			operationRefundGet,
			errors.New(
				"refund has no provider refund reference",
			),
		)
	}

	provider, err := s.providers.Get(
		reference.Provider,
	)
	if err != nil {
		return nil, ErrProviderFailure(
			operationRefundGet,
			err,
		)
	}

	result, err := provider.GetRefund(
		ctx,
		*refund.ProviderRefundID,
	)
	if err != nil {
		return nil, ErrProviderFailure(
			operationRefundGet,
			err,
		)
	}

	if result == nil {
		return nil, ErrProviderFailure(
			operationRefundGet,
			errors.New(
				"provider returned nil refund result",
			),
		)
	}

	if err := ValidateProviderRefundResult(
		*result,
	); err != nil {
		return nil, ErrProviderFailure(
			operationRefundGet,
			err,
		)
	}

	if result.AmountMinor != refund.AmountMinor ||
		NormalizeCurrency(result.Currency) !=
			NormalizeCurrency(payment.Currency) {
		return nil, ErrProviderFailure(
			operationRefundGet,
			errors.New(
				"provider refund does not match local refund amount or currency",
			),
		)
	}

	return s.applyProviderRefundResult(
		ctx,
		payment,
		refund,
		*result,
	)
}

func (s *Service) applyProviderRefundResult(
	ctx context.Context,
	payment *Payment,
	refund *Refund,
	result ProviderRefundResult,
) (*Refund, error) {
	if payment == nil || refund == nil {
		return nil, errors.New(
			"payment and refund must not be nil",
		)
	}

	status, err := RefundStatusFromProvider(
		result.Status,
	)
	if err != nil {
		return nil, ErrProviderFailure(
			operationRefundGet,
			err,
		)
	}

	providerRefundID :=
		result.ProviderRefundID

	switch status {
	case RefundStatusPending,
		RefundStatusProcessing:
		if refund.Status == RefundStatusPending {
			return s.StartRefund(
				ctx,
				payment.PropertyID,
				payment.ID,
				refund.ID,
				StartRefundInput{
					ProviderRefundID: &providerRefundID,
				},
			)
		}

		return s.GetRefund(
			ctx,
			payment.PropertyID,
			payment.ID,
			refund.ID,
		)

	case RefundStatusSucceeded:
		if refund.Status ==
			RefundStatusSucceeded {
			return refund, nil
		}

		return s.SucceedRefund(
			ctx,
			payment.PropertyID,
			payment.ID,
			refund.ID,
			SucceedRefundInput{
				ProviderRefundID: &providerRefundID,
			},
		)

	case RefundStatusFailed:
		code := NormalizeOptionalString(
			result.FailureCode,
		)

		message := NormalizeOptionalString(
			result.FailureMessage,
		)

		if code == nil && message == nil {
			fallback :=
				"payment provider reported refund failure"

			message = &fallback
		}

		return s.FailRefund(
			ctx,
			payment.PropertyID,
			payment.ID,
			refund.ID,
			FailRefundInput{
				FailureCode: code,

				FailureMessage: message,
			},
		)

	case RefundStatusCancelled:
		return s.CancelRefund(
			ctx,
			payment.PropertyID,
			payment.ID,
			refund.ID,
			CancelRefundInput{},
		)

	default:
		return nil, ErrProviderFailure(
			operationRefundGet,
			errors.New(
				"unsupported provider refund state",
			),
		)
	}
}

// -------------------------------------------------------------------------
// Transition Helpers
// -------------------------------------------------------------------------

type paymentTransition func(
	tx database.Querier,
	payment *Payment,
	now time.Time,
) error

func (s *Service) transitionPayment(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	transition paymentTransition,
) (*Payment, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidatePaymentLookup(
		propertyID,
		paymentID,
	); err != nil {
		return nil, err
	}

	var updated *Payment

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			payment, err :=
				s.repository.GetPaymentForUpdate(
					ctx,
					tx,
					propertyID,
					paymentID,
				)
			if err != nil {
				return err
			}

			if payment.IsDeleted() {
				return ErrPaymentDeleted(
					paymentID,
				)
			}

			if err := transition(
				tx,
				payment,
				s.now(),
			); err != nil {
				return err
			}

			updated, err =
				s.repository.GetPaymentByPropertyAndID(
					ctx,
					tx,
					propertyID,
					paymentID,
				)
			if err != nil {
				return err
			}

			return ValidatePayment(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrPaymentUpdatePersistence(
			errors.New(
				"payment transition produced no result",
			),
		)
	}

	return updated, nil
}

type refundTransition func(
	tx database.Querier,
	refund *Refund,
	now time.Time,
) error

func (s *Service) transitionRefund(
	ctx context.Context,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	transition refundTransition,
) (*Refund, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateRefundLookup(
		propertyID,
		paymentID,
		refundID,
	); err != nil {
		return nil, err
	}

	var updated *Refund

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			refund, err :=
				s.repository.GetRefundForUpdate(
					ctx,
					tx,
					propertyID,
					paymentID,
					refundID,
				)
			if err != nil {
				return err
			}

			if refund.IsDeleted() {
				return ErrRefundDeleted(refundID)
			}

			if err := transition(
				tx,
				refund,
				s.now(),
			); err != nil {
				return err
			}

			updated, err =
				s.repository.GetRefundByPaymentAndID(
					ctx,
					tx,
					propertyID,
					paymentID,
					refundID,
				)
			if err != nil {
				return err
			}

			return ValidateRefund(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrRefundUpdatePersistence(
			errors.New(
				"refund transition produced no result",
			),
		)
	}

	return updated, nil
}

// -------------------------------------------------------------------------
// Guest Validation
// -------------------------------------------------------------------------

func (s *Service) validateGuest(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) error {
	guest, err := s.guests.GetGuestForPayments(
		ctx,
		propertyID,
		guestID,
	)
	if err != nil {
		return ErrPaymentCreatePersistence(err)
	}

	if guest == nil ||
		guest.ID != guestID ||
		guest.PropertyID != propertyID {
		return ErrGuestPropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Safe Arithmetic
// -------------------------------------------------------------------------

func safePaymentAdd(
	left int64,
	right int64,
) (int64, error) {
	if right > 0 &&
		left > math.MaxInt64-right {
		return 0, ErrPaymentUpdatePersistence(
			errors.New(
				"payment amount overflow",
			),
		)
	}

	if right < 0 &&
		left < math.MinInt64-right {
		return 0, ErrPaymentUpdatePersistence(
			errors.New(
				"payment amount underflow",
			),
		)
	}

	return left + right, nil
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"payments service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"payments repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"payments database is not initialized",
		)
	}

	if s.transactions == nil {
		return errors.New(
			"payments transaction manager is not initialized",
		)
	}

	if s.providers == nil {
		return errors.New(
			"payments provider registry is not initialized",
		)
	}

	if s.guests == nil {
		return errors.New(
			"payments guest reader is not initialized",
		)
	}

	if s.billingReader == nil {
		return errors.New(
			"payments billing reader is not initialized",
		)
	}

	if s.billingWriter == nil {
		return errors.New(
			"payments billing writer is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"payments clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"payments identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
