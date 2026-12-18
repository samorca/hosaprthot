package billing

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const maxBillingRequestBodyBytes int64 = 128 * 1024

// Handler exposes billing-domain HTTP operations.
//
// Authentication, authorization, property access, and payment-service
// authentication remain middleware/application-composition concerns.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains Handler dependencies.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the billing HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"billing service must not be nil",
		)
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		service: cfg.Service,

		logger: logging.Component(
			logger,
			"billing_handler",
		),
	}, nil
}

// -------------------------------------------------------------------------
// Invoice Creation
// -------------------------------------------------------------------------

// CreateInvoice creates a zero-total DRAFT invoice.
func (h *Handler) CreateInvoice(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := billingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request billingCreateInvoiceRequest

	if err := decodeBillingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.input()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	invoice, err := h.service.CreateInvoice(
		r.Context(),
		propertyID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		invoice,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Invoice Retrieval
// -------------------------------------------------------------------------

func (h *Handler) GetInvoice(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	invoice, err := h.service.GetInvoice(
		r.Context(),
		propertyID,
		invoiceID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		invoice,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetInvoiceView returns the invoice with all active lines and adjustments.
func (h *Handler) GetInvoiceView(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	view, err := h.service.GetInvoiceView(
		r.Context(),
		propertyID,
		invoiceID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeInvoiceView(w, r, view)
}

func (h *Handler) ListInvoices(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := billingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	filter, err := parseInvoiceListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	invoices, meta, err :=
		h.service.ListInvoices(
			r.Context(),
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		invoices,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Invoice Metadata
// -------------------------------------------------------------------------

func (h *Handler) UpdateInvoice(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request billingUpdateInvoiceRequest

	if err := decodeBillingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.input()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	invoice, err := h.service.UpdateInvoice(
		r.Context(),
		propertyID,
		invoiceID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeInvoice(w, r, invoice)
}

// -------------------------------------------------------------------------
// Invoice Lifecycle
// -------------------------------------------------------------------------

func (h *Handler) RecalculateInvoice(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	invoice, err :=
		h.service.RecalculateInvoice(
			r.Context(),
			propertyID,
			invoiceID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeInvoice(w, r, invoice)
}

func (h *Handler) IssueInvoice(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request billingIssueInvoiceRequest

	if err := decodeBillingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.input()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	invoice, err := h.service.IssueInvoice(
		r.Context(),
		propertyID,
		invoiceID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeInvoice(w, r, invoice)
}

func (h *Handler) VoidInvoice(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request billingVoidInvoiceRequest

	if err := decodeBillingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	invoice, err := h.service.VoidInvoice(
		r.Context(),
		propertyID,
		invoiceID,
		VoidInvoiceInput{
			Reason: request.Reason,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeInvoice(w, r, invoice)
}

// AllocatePayment applies a confirmed payment allocation to the invoice
// projection.
//
// This endpoint must be protected for internal payment-service use. It must
// not be exposed as an unrestricted staff/client endpoint.
func (h *Handler) AllocatePayment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request billingPaymentAllocationRequest

	if err := decodeBillingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	allocation := PaymentAllocation{
		InvoiceID: invoiceID,

		AmountMinor: request.AmountMinor,
	}

	if err := ValidatePaymentAllocation(
		allocation,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	invoice, err := h.service.AllocatePayment(
		r.Context(),
		propertyID,
		allocation,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeInvoice(w, r, invoice)
}

func (h *Handler) DeleteInvoice(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.SoftDeleteInvoice(
		r.Context(),
		propertyID,
		invoiceID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Line Item Creation
// -------------------------------------------------------------------------

func (h *Handler) CreateLineItem(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request billingLineItemRequest

	if err := decodeBillingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.createInput()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	view, err := h.service.CreateLineItem(
		r.Context(),
		propertyID,
		invoiceID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		view,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Line Item Retrieval
// -------------------------------------------------------------------------

func (h *Handler) GetLineItem(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, lineItemID, ok :=
		billingLineItemIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	item, err := h.service.GetLineItem(
		r.Context(),
		propertyID,
		invoiceID,
		lineItemID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		item,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) ListLineItems(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	filter, err := parseLineItemListFilter(
		r,
		propertyID,
		invoiceID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	items, meta, err :=
		h.service.ListLineItems(
			r.Context(),
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		items,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Line Item Mutation
// -------------------------------------------------------------------------

func (h *Handler) UpdateLineItem(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, lineItemID, ok :=
		billingLineItemIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request billingLineItemRequest

	if err := decodeBillingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.updateInput()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	view, err := h.service.UpdateLineItem(
		r.Context(),
		propertyID,
		invoiceID,
		lineItemID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeInvoiceView(w, r, view)
}

func (h *Handler) DeleteLineItem(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, lineItemID, ok :=
		billingLineItemIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	view, err := h.service.DeleteLineItem(
		r.Context(),
		propertyID,
		invoiceID,
		lineItemID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeInvoiceView(w, r, view)
}

// -------------------------------------------------------------------------
// Adjustment Creation
// -------------------------------------------------------------------------

func (h *Handler) CreateAdjustment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request billingCreateAdjustmentRequest

	if err := decodeBillingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeCreateAdjustmentInput(
		CreateAdjustmentInput{
			Type: ParseAdjustmentType(
				request.Type,
			),

			AmountMinor: request.AmountMinor,

			Reason: request.Reason,
		},
	)

	if err := ValidateCreateAdjustmentInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	view, err := h.service.CreateAdjustment(
		r.Context(),
		propertyID,
		invoiceID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		view,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Adjustment Retrieval
// -------------------------------------------------------------------------

func (h *Handler) GetAdjustment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, adjustmentID, ok :=
		billingAdjustmentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	adjustment, err := h.service.GetAdjustment(
		r.Context(),
		propertyID,
		invoiceID,
		adjustmentID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		adjustment,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) ListAdjustments(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	filter, err := parseAdjustmentListFilter(
		r,
		propertyID,
		invoiceID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	adjustments, meta, err :=
		h.service.ListAdjustments(
			r.Context(),
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		adjustments,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) DeleteAdjustment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, invoiceID, adjustmentID, ok :=
		billingAdjustmentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	view, err := h.service.DeleteAdjustment(
		r.Context(),
		propertyID,
		invoiceID,
		adjustmentID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeInvoiceView(w, r, view)
}

// -------------------------------------------------------------------------
// Request DTOs
// -------------------------------------------------------------------------

type billingCreateInvoiceRequest struct {
	ReservationID *string `json:"reservation_id"`
	StayID        *string `json:"stay_id"`
	GuestID       *string `json:"guest_id"`

	InvoiceNumber string `json:"invoice_number"`
	Currency      string `json:"currency"`

	Notes *string `json:"notes"`

	DueAt *string `json:"due_at"`
}

type billingUpdateInvoiceRequest struct {
	GuestID *string `json:"guest_id"`

	Notes *string `json:"notes"`

	DueAt *string `json:"due_at"`
}

type billingIssueInvoiceRequest struct {
	DueAt *string `json:"due_at"`

	Notes *string `json:"notes"`
}

type billingVoidInvoiceRequest struct {
	Reason *string `json:"reason"`
}

type billingPaymentAllocationRequest struct {
	AmountMinor int64 `json:"amount_minor"`
}

type billingLineItemRequest struct {
	Type string `json:"line_type"`

	Description string `json:"description"`

	Quantity string `json:"quantity"`

	UnitAmountMinor int64 `json:"unit_amount_minor"`
	AmountMinor     int64 `json:"amount_minor"`

	DiscountMinor int64 `json:"discount_minor"`
	TaxMinor      int64 `json:"tax_minor"`

	SourceType *string `json:"source_type"`
	SourceID   *string `json:"source_id"`

	ServiceDate *string `json:"service_date"`
}

type billingCreateAdjustmentRequest struct {
	Type string `json:"adjustment_type"`

	AmountMinor int64 `json:"amount_minor"`

	Reason string `json:"reason"`
}

// -------------------------------------------------------------------------
// Request Conversion
// -------------------------------------------------------------------------

func (r billingCreateInvoiceRequest) input() (
	CreateInvoiceInput,
	error,
) {
	reservationID, err := parseOptionalBillingID(
		r.ReservationID,
		"reservation_id",
		"reservation",
	)
	if err != nil {
		return CreateInvoiceInput{}, err
	}

	stayID, err := parseOptionalBillingID(
		r.StayID,
		"stay_id",
		"stay",
	)
	if err != nil {
		return CreateInvoiceInput{}, err
	}

	guestID, err := parseOptionalBillingID(
		r.GuestID,
		"guest_id",
		"guest",
	)
	if err != nil {
		return CreateInvoiceInput{}, err
	}

	dueAt, err := parseOptionalBillingTime(
		r.DueAt,
		"due_at",
	)
	if err != nil {
		return CreateInvoiceInput{}, err
	}

	input := NormalizeCreateInvoiceInput(
		CreateInvoiceInput{
			ReservationID: reservationID,

			StayID:  stayID,
			GuestID: guestID,

			Number: r.InvoiceNumber,

			Currency: r.Currency,

			Notes: r.Notes,

			DueAt: dueAt,
		},
	)

	if err := ValidateCreateInvoiceInput(
		input,
	); err != nil {
		return CreateInvoiceInput{}, err
	}

	return input, nil
}

func (r billingUpdateInvoiceRequest) input() (
	UpdateInvoiceInput,
	error,
) {
	guestID, err := parseOptionalBillingID(
		r.GuestID,
		"guest_id",
		"guest",
	)
	if err != nil {
		return UpdateInvoiceInput{}, err
	}

	dueAt, err := parseOptionalBillingTime(
		r.DueAt,
		"due_at",
	)
	if err != nil {
		return UpdateInvoiceInput{}, err
	}

	input := NormalizeUpdateInvoiceInput(
		UpdateInvoiceInput{
			GuestID: guestID,
			Notes:   r.Notes,
			DueAt:   dueAt,
		},
	)

	if err := ValidateUpdateInvoiceInput(
		input,
	); err != nil {
		return UpdateInvoiceInput{}, err
	}

	return input, nil
}

func (r billingIssueInvoiceRequest) input() (
	IssueInvoiceInput,
	error,
) {
	dueAt, err := parseOptionalBillingTime(
		r.DueAt,
		"due_at",
	)
	if err != nil {
		return IssueInvoiceInput{}, err
	}

	input := NormalizeIssueInvoiceInput(
		IssueInvoiceInput{
			DueAt: dueAt,
			Notes: r.Notes,
		},
	)

	if err := ValidateIssueInvoiceInput(
		input,
	); err != nil {
		return IssueInvoiceInput{}, err
	}

	return input, nil
}

func (r billingLineItemRequest) createInput() (
	CreateLineItemInput,
	error,
) {
	lineType := ParseLineType(r.Type)
	if lineType == "" {
		lineType = LineTypeCharge
	}

	quantity := NormalizeQuantity(
		r.Quantity,
	)
	if quantity == "" {
		quantity = "1"
	}

	serviceDate, err :=
		parseOptionalBillingDate(
			r.ServiceDate,
			"service_date",
		)
	if err != nil {
		return CreateLineItemInput{}, err
	}

	input := NormalizeCreateLineItemInput(
		CreateLineItemInput{
			Type: lineType,

			Description: r.Description,

			Quantity: quantity,

			UnitAmountMinor: r.UnitAmountMinor,

			AmountMinor: r.AmountMinor,

			DiscountMinor: r.DiscountMinor,

			TaxMinor: r.TaxMinor,

			SourceType: r.SourceType,

			SourceID: r.SourceID,

			ServiceDate: serviceDate,
		},
	)

	if err := ValidateCreateLineItemInput(
		input,
	); err != nil {
		return CreateLineItemInput{}, err
	}

	return input, nil
}

func (r billingLineItemRequest) updateInput() (
	UpdateLineItemInput,
	error,
) {
	serviceDate, err :=
		parseOptionalBillingDate(
			r.ServiceDate,
			"service_date",
		)
	if err != nil {
		return UpdateLineItemInput{}, err
	}

	input := NormalizeUpdateLineItemInput(
		UpdateLineItemInput{
			Type: ParseLineType(
				r.Type,
			),

			Description: r.Description,

			Quantity: r.Quantity,

			UnitAmountMinor: r.UnitAmountMinor,

			AmountMinor: r.AmountMinor,

			DiscountMinor: r.DiscountMinor,

			TaxMinor: r.TaxMinor,

			SourceType: r.SourceType,

			SourceID: r.SourceID,

			ServiceDate: serviceDate,
		},
	)

	if err := ValidateUpdateLineItemInput(
		input,
	); err != nil {
		return UpdateLineItemInput{}, err
	}

	return input, nil
}

// -------------------------------------------------------------------------
// List Filters
// -------------------------------------------------------------------------

func parseInvoiceListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (InvoiceListFilter, error) {
	query := r.URL.Query()

	filter := InvoiceListFilter{
		PropertyID: propertyID,
	}

	var err error

	filter.ReservationID, err =
		parseOptionalBillingQueryID(
			query.Get("reservation_id"),
			"reservation_id",
			"reservation",
		)
	if err != nil {
		return InvoiceListFilter{}, err
	}

	filter.StayID, err =
		parseOptionalBillingQueryID(
			query.Get("stay_id"),
			"stay_id",
			"stay",
		)
	if err != nil {
		return InvoiceListFilter{}, err
	}

	filter.GuestID, err =
		parseOptionalBillingQueryID(
			query.Get("guest_id"),
			"guest_id",
			"guest",
		)
	if err != nil {
		return InvoiceListFilter{}, err
	}

	if value := strings.TrimSpace(
		query.Get("status"),
	); value != "" {
		status := ParseInvoiceStatus(value)

		if err := ValidateInvoiceStatus(
			status,
		); err != nil {
			return InvoiceListFilter{}, err
		}

		filter.Status = &status
	}

	if value := strings.TrimSpace(
		query.Get("currency"),
	); value != "" {
		currency := NormalizeCurrency(value)

		if err := ValidateCurrency(
			currency,
		); err != nil {
			return InvoiceListFilter{}, err
		}

		filter.Currency = &currency
	}

	filter.OutstandingOnly, err =
		parseBillingOptionalBool(
			query.Get("outstanding_only"),
			"outstanding_only",
		)
	if err != nil {
		return InvoiceListFilter{}, err
	}

	filter.IncludeDeleted, err =
		parseBillingOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return InvoiceListFilter{}, err
	}

	filter = NormalizeInvoiceListFilter(
		filter,
	)

	if err := ValidateInvoiceListFilter(
		filter,
	); err != nil {
		return InvoiceListFilter{}, err
	}

	return filter, nil
}

func parseLineItemListFilter(
	r *http.Request,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) (LineItemListFilter, error) {
	filter := LineItemListFilter{
		PropertyID: propertyID,
		InvoiceID:  invoiceID,
	}

	query := r.URL.Query()

	if value := strings.TrimSpace(
		query.Get("line_type"),
	); value != "" {
		lineType := ParseLineType(value)

		if err := ValidateLineType(
			lineType,
		); err != nil {
			return LineItemListFilter{}, err
		}

		filter.Type = &lineType
	}

	var err error

	filter.IncludeDeleted, err =
		parseBillingOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return LineItemListFilter{}, err
	}

	filter = NormalizeLineItemListFilter(
		filter,
	)

	if err := ValidateLineItemListFilter(
		filter,
	); err != nil {
		return LineItemListFilter{}, err
	}

	return filter, nil
}

func parseAdjustmentListFilter(
	r *http.Request,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) (AdjustmentListFilter, error) {
	filter := AdjustmentListFilter{
		PropertyID: propertyID,
		InvoiceID:  invoiceID,
	}

	query := r.URL.Query()

	if value := strings.TrimSpace(
		query.Get("adjustment_type"),
	); value != "" {
		adjustmentType :=
			ParseAdjustmentType(value)

		if err := ValidateAdjustmentType(
			adjustmentType,
		); err != nil {
			return AdjustmentListFilter{},
				err
		}

		filter.Type = &adjustmentType
	}

	var err error

	filter.IncludeDeleted, err =
		parseBillingOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return AdjustmentListFilter{}, err
	}

	filter = NormalizeAdjustmentListFilter(
		filter,
	)

	if err := ValidateAdjustmentListFilter(
		filter,
	); err != nil {
		return AdjustmentListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Path Helpers
// -------------------------------------------------------------------------

func billingInvoiceIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := billingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	invoiceID, ok := billingPathID(
		w,
		r,
		"invoiceID",
		"invoice",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, invoiceID, true
}

func billingLineItemIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return "", "", "", false
	}

	lineItemID, ok := billingPathID(
		w,
		r,
		"lineItemID",
		"invoice line item",
	)
	if !ok {
		return "", "", "", false
	}

	return propertyID,
		invoiceID,
		lineItemID,
		true
}

func billingAdjustmentIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, invoiceID, ok :=
		billingInvoiceIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return "", "", "", false
	}

	adjustmentID, ok := billingPathID(
		w,
		r,
		"adjustmentID",
		"invoice adjustment",
	)
	if !ok {
		return "", "", "", false
	}

	return propertyID,
		invoiceID,
		adjustmentID,
		true
}

func billingPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parseBillingID(
		r.PathValue(pathName),
		pathName,
		resource,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return "", false
	}

	return id, true
}

func parseBillingID(
	value string,
	field string,
	resource string,
) (identifiers.ID, error) {
	id, err := identifiers.Parse(
		strings.TrimSpace(value),
	)
	if err != nil {
		return "", apperrors.InvalidArgument(
			resource + " id is invalid",
		).WithDetails(
			map[string]any{
				field: "must be a valid identifier",
			},
		)
	}

	return id, nil
}

func parseOptionalBillingID(
	value *string,
	field string,
	resource string,
) (*identifiers.ID, error) {
	if value == nil {
		return nil, nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil, nil
	}

	id, err := parseBillingID(
		normalized,
		field,
		resource,
	)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

func parseOptionalBillingQueryID(
	value string,
	field string,
	resource string,
) (*identifiers.ID, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, nil
	}

	id, err := parseBillingID(
		value,
		field,
		resource,
	)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

// -------------------------------------------------------------------------
// Time and Date Parsing
// -------------------------------------------------------------------------

func parseOptionalBillingTime(
	value *string,
	field string,
) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil, nil
	}

	parsed, err := time.Parse(
		time.RFC3339,
		normalized,
	)
	if err != nil {
		return nil,
			apperrors.InvalidArgument(
				field + " is invalid",
			).WithDetails(
				map[string]any{
					field: "must use RFC3339 format",
				},
			)
	}

	parsed = parsed.UTC()

	return &parsed, nil
}

func parseOptionalBillingDate(
	value *string,
	field string,
) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil, nil
	}

	parsed, err := time.Parse(
		"2006-01-02",
		normalized,
	)
	if err != nil {
		return nil,
			apperrors.InvalidArgument(
				field + " is invalid",
			).WithDetails(
				map[string]any{
					field: "must use YYYY-MM-DD format",
				},
			)
	}

	parsed = time.Date(
		parsed.Year(),
		parsed.Month(),
		parsed.Day(),
		0,
		0,
		0,
		0,
		time.UTC,
	)

	return &parsed, nil
}

// -------------------------------------------------------------------------
// Boolean Parsing
// -------------------------------------------------------------------------

func parseBillingOptionalBool(
	value string,
	field string,
) (bool, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return false, nil
	}

	switch strings.ToLower(value) {
	case "true", "1":
		return true, nil

	case "false", "0":
		return false, nil

	default:
		return false,
			apperrors.InvalidArgument(
				field + " must be a boolean",
			).WithDetails(
				map[string]any{
					field: "must be true or false",
				},
			)
	}
}

// -------------------------------------------------------------------------
// Strict JSON
// -------------------------------------------------------------------------

func decodeBillingJSON(
	w http.ResponseWriter,
	r *http.Request,
	destination any,
) error {
	if r == nil || r.Body == nil {
		return apperrors.InvalidArgument(
			"request body is required",
		)
	}

	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		maxBillingRequestBodyBytes,
	)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(
		destination,
	); err != nil {
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.As(
			err,
			&maxBytesErr,
		):
			return apperrors.InvalidArgument(
				"request body is too large",
			).WithDetails(
				map[string]any{
					"body": "must not exceed 128 KiB",
				},
			)

		case errors.Is(err, io.EOF):
			return apperrors.InvalidArgument(
				"request body is required",
			)

		default:
			return apperrors.InvalidArgument(
				"request body contains invalid JSON",
			).WithDetails(
				map[string]any{
					"body": "must contain a valid JSON object",
				},
			)
		}
	}

	if err := decoder.Decode(
		&struct{}{},
	); !errors.Is(err, io.EOF) {
		return apperrors.InvalidArgument(
			"request body must contain exactly one JSON object",
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Response Helpers
// -------------------------------------------------------------------------

func setPrivateBillingHeaders(
	w http.ResponseWriter,
) {
	w.Header().Set(
		"Cache-Control",
		"private, no-store",
	)
}

func (h *Handler) writeInvoice(
	w http.ResponseWriter,
	r *http.Request,
	invoice *Invoice,
) {
	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		invoice,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeInvoiceView(
	w http.ResponseWriter,
	r *http.Request,
	view *InvoiceView,
) {
	setPrivateBillingHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		view,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeResponseFailure(
	r *http.Request,
	err error,
) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to encode billing response",

		slog.String(
			logging.FieldRequestID,
			httpserver.RequestIDFromRequest(r),
		),

		slog.String(
			logging.FieldMethod,
			r.Method,
		),

		slog.String(
			logging.FieldPath,
			r.URL.Path,
		),

		logging.Error(err),
	)
}
