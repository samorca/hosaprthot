package payments

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const maxPaymentsRequestBodyBytes int64 = 128 * 1024
const maxPaymentWebhookBodyBytes int64 = 1 << 20

// Handler exposes payments-domain HTTP operations.
//
// Authentication, authorization, provider webhook authentication, and
// service-to-service authorization remain application/middleware concerns.
type Handler struct {
	service                       *Service
	paymentRequestNotifier        PaymentRequestNotifier
	reservationConfirmer          ReservationPaymentConfirmer
	reservationPaymentLinkCreator ReservationPaymentLinkCreator
	webhookProcessor              *WebhookProcessor
	logger                        *slog.Logger
}

type ReservationPaymentLinkCreator interface {
	CreateReservationPaymentLink(
		context.Context,
		identifiers.ID,
		identifiers.ID,
		string,
		string,
	) (*Payment, string, error)
}

type PaymentRequestNotifier interface {
	EnqueuePaymentRequest(
		context.Context,
		*Payment,
		string,
	) error
}

type reservationPaymentLinkRequest struct {
	Provider      string `json:"provider"`
	CustomerEmail string `json:"customer_email"`
}

type ReservationPaymentConfirmer interface {
	ConfirmPaymentReservation(
		context.Context,
		identifiers.ID,
		identifiers.ID,
	) error
}

// HandlerConfig contains Handler dependencies.
type HandlerConfig struct {
	Service                       *Service
	PaymentRequestNotifier        PaymentRequestNotifier
	ReservationConfirmer          ReservationPaymentConfirmer
	ReservationPaymentLinkCreator ReservationPaymentLinkCreator
	WebhookProcessor              *WebhookProcessor
	Logger                        *slog.Logger
}

// NewHandler creates the payments HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"payments service must not be nil",
		)
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		service:                       cfg.Service,
		paymentRequestNotifier:        cfg.PaymentRequestNotifier,
		reservationConfirmer:          cfg.ReservationConfirmer,
		reservationPaymentLinkCreator: cfg.ReservationPaymentLinkCreator,
		webhookProcessor:              cfg.WebhookProcessor,

		logger: logging.Component(
			logger,
			"payments_handler",
		),
	}, nil
}

func (h *Handler) CreateReservationPaymentLink(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := paymentsPathID(w, r, "propertyID", "property")
	if !ok {
		return
	}
	reservationID, ok := paymentsPathID(w, r, "reservationID", "reservation")
	if !ok {
		return
	}
	var request reservationPaymentLinkRequest
	if err := decodePaymentsJSON(w, r, &request); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	provider := NormalizeProvider(request.Provider)
	if provider == "" {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("provider is required"))
		return
	}
	if h.reservationPaymentLinkCreator == nil {
		httpserver.WriteError(w, r, errors.New("reservation payment-link workflow is not configured"))
		return
	}
	payment, email, err := h.reservationPaymentLinkCreator.CreateReservationPaymentLink(
		r.Context(),
		propertyID,
		reservationID,
		provider,
		strings.TrimSpace(request.CustomerEmail),
	)
	if err != nil {
		h.logger.WarnContext(
			r.Context(),
			"reservation payment link creation failed",
			slog.String("property_id", propertyID.String()),
			slog.String("reservation_id", reservationID.String()),
			logging.Error(err),
		)
		httpserver.WriteError(w, r, err)
		return
	}
	emailQueued := false
	if payment.CheckoutURL != nil {
		if h.paymentRequestNotifier == nil {
			httpserver.WriteError(w, r, errors.New("payment request email delivery is not configured"))
			return
		}
		if err := h.paymentRequestNotifier.EnqueuePaymentRequest(r.Context(), payment, email); err != nil {
			httpserver.WriteError(w, r, err)
			return
		}
		emailQueued = true
	}
	h.writeProviderPayment(w, r, payment, emailQueued)
}

func (h *Handler) ProcessPaystackWebhook(
	w http.ResponseWriter,
	r *http.Request,
) {
	if h.webhookProcessor == nil {
		httpserver.WriteError(
			w,
			r,
			errors.New("Paystack webhook processing is not configured"),
		)
		return
	}

	body, err := io.ReadAll(
		io.LimitReader(r.Body, maxPaymentWebhookBodyBytes+1),
	)
	if err != nil {
		h.logger.WarnContext(
			r.Context(),
			"payment webhook rejected",
			slog.String("provider", "PAYSTACK"),
			logging.Error(err),
		)
		httpserver.WriteError(w, r, err)
		return
	}
	if int64(len(body)) > maxPaymentWebhookBodyBytes {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument("webhook request body is too large"),
		)
		return
	}

	result, err := h.webhookProcessor.Process(
		r.Context(),
		WebhookRequest{
			Provider: "PAYSTACK",
			Body:     body,
			Headers:  r.Header,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	resourceID := ""
	if result.Payment != nil {
		resourceID = result.Payment.ID.String()
	} else if result.Refund != nil {
		resourceID = result.Refund.ID.String()
	}
	if result.Payment != nil &&
		result.Payment.Status == StatusSucceeded &&
		result.Payment.ReservationID != nil {
		if h.reservationConfirmer == nil {
			httpserver.WriteError(
				w,
				r,
				errors.New("reservation payment confirmation is not configured"),
			)
			return
		}
		if err := h.reservationConfirmer.ConfirmPaymentReservation(
			r.Context(),
			result.Payment.PropertyID,
			*result.Payment.ReservationID,
		); err != nil {
			httpserver.WriteError(w, r, err)
			return
		}
	}
	h.logger.InfoContext(
		r.Context(),
		"verified payment webhook processed",
		slog.String("provider", result.Provider),
		slog.String("event_id", result.EventID),
		slog.String("event_type", result.EventType.String()),
		slog.String("resource_id", resourceID),
	)
	setPrivatePaymentsHeaders(w)
	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		result,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Payment Creation
// -------------------------------------------------------------------------

func (h *Handler) CreatePayment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := paymentsPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request paymentsCreatePaymentRequest

	if err := decodePaymentsJSON(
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

	payment, err := h.service.CreatePayment(
		r.Context(),
		propertyID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivatePaymentsHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		payment,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Payment Retrieval
// -------------------------------------------------------------------------

func (h *Handler) GetPayment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	payment, err := h.service.GetPayment(
		r.Context(),
		propertyID,
		paymentID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writePayment(w, r, payment)
}

func (h *Handler) GetPaymentView(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	view, err := h.service.GetPaymentView(
		r.Context(),
		propertyID,
		paymentID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writePaymentView(w, r, view)
}

func (h *Handler) ListPayments(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := paymentsPathID(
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

	filter, err := parsePaymentListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	payments, meta, err :=
		h.service.ListPayments(
			r.Context(),
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivatePaymentsHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		payments,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Payment Metadata
// -------------------------------------------------------------------------

func (h *Handler) UpdatePayment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsUpdatePaymentRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeUpdatePaymentInput(
		UpdatePaymentInput{
			Description: request.Description,
		},
	)

	if err := ValidateUpdatePaymentInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	payment, err := h.service.UpdatePayment(
		r.Context(),
		propertyID,
		paymentID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writePayment(w, r, payment)
}

// -------------------------------------------------------------------------
// Local Payment Lifecycle
// -------------------------------------------------------------------------

func (h *Handler) StartPayment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsProviderReferenceRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeStartPaymentInput(
		StartPaymentInput{
			Provider: request.Provider,

			ProviderPaymentID: request.ProviderPaymentID,
		},
	)

	if err := ValidateStartPaymentInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	payment, err := h.service.StartPayment(
		r.Context(),
		propertyID,
		paymentID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writePayment(w, r, payment)
}

func (h *Handler) SucceedPayment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsProviderReferenceRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeSucceedPaymentInput(
		SucceedPaymentInput{
			Provider: request.Provider,

			ProviderPaymentID: request.ProviderPaymentID,
		},
	)

	if err := ValidateSucceedPaymentInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	payment, err := h.service.SucceedPayment(
		r.Context(),
		propertyID,
		paymentID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writePayment(w, r, payment)
}

func (h *Handler) FailPayment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsFailureRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeFailPaymentInput(
		FailPaymentInput{
			FailureCode: request.FailureCode,

			FailureMessage: request.FailureMessage,
		},
	)

	if err := ValidateFailPaymentInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	payment, err := h.service.FailPayment(
		r.Context(),
		propertyID,
		paymentID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writePayment(w, r, payment)
}

func (h *Handler) CancelPayment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsCancelPaymentRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeCancelPaymentInput(
		CancelPaymentInput{
			Description: request.Description,
		},
	)

	payment, err := h.service.CancelPayment(
		r.Context(),
		propertyID,
		paymentID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writePayment(w, r, payment)
}

// -------------------------------------------------------------------------
// Provider Payment Operations
// -------------------------------------------------------------------------

// ProcessWithProvider starts collection through a configured provider.
//
// payment_method_ref must be an opaque/tokenized provider-safe reference.
// Raw card/bank credentials must never be accepted by this handler.
func (h *Handler) ProcessWithProvider(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsProcessRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	provider := NormalizeProvider(
		request.Provider,
	)

	if provider == "" {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument(
				"provider is required",
			),
		)
		return
	}

	paymentMethodRef :=
		NormalizeOptionalString(
			request.PaymentMethodRef,
		)

	customerEmail := strings.TrimSpace(request.CustomerEmail)
	if provider == "PAYSTACK" {
		address, emailErr := mail.ParseAddress(customerEmail)
		if emailErr != nil || address.Address != customerEmail {
			httpserver.WriteError(
				w,
				r,
				apperrors.InvalidArgument(
					"customer_email must be a valid email address for Paystack checkout",
				),
			)
			return
		}
	}

	payment, err :=
		h.service.ProcessWithProviderOptions(
			r.Context(),
			propertyID,
			paymentID,
			provider,
			paymentMethodRef,
			ProviderCheckoutOptions{
				CustomerEmail: customerEmail,
			},
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	emailQueued := false
	if customerEmail != "" && payment.CheckoutURL != nil {
		if h.paymentRequestNotifier == nil {
			httpserver.WriteError(
				w,
				r,
				errors.New("payment request email delivery is not configured"),
			)
			return
		}
		if err := h.paymentRequestNotifier.EnqueuePaymentRequest(
			r.Context(),
			payment,
			customerEmail,
		); err != nil {
			httpserver.WriteError(w, r, err)
			return
		}
		emailQueued = true
	}
	h.writeProviderPayment(w, r, payment, emailQueued)
}

func (h *Handler) ReconcilePayment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	payment, err :=
		h.service.ReconcilePayment(
			r.Context(),
			propertyID,
			paymentID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writePayment(w, r, payment)
}

// -------------------------------------------------------------------------
// Allocation Creation
// -------------------------------------------------------------------------

func (h *Handler) CreateAllocation(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsCreateAllocationRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	invoiceID, err := parsePaymentsID(
		request.InvoiceID,
		"invoice_id",
		"invoice",
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := CreateAllocationInput{
		InvoiceID: invoiceID,

		AmountMinor: request.AmountMinor,
	}

	if err := ValidateCreateAllocationInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	allocation, err :=
		h.service.CreateAllocation(
			r.Context(),
			propertyID,
			paymentID,
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivatePaymentsHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		allocation,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Allocation Retrieval
// -------------------------------------------------------------------------

func (h *Handler) GetAllocation(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, allocationID, ok :=
		allocationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	allocation, err := h.service.GetAllocation(
		r.Context(),
		propertyID,
		paymentID,
		allocationID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivatePaymentsHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		allocation,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) ListAllocations(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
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

	filter := NormalizeAllocationListFilter(
		AllocationListFilter{
			PropertyID: propertyID,

			PaymentID: &paymentID,
		},
	)

	if err := ValidateAllocationListFilter(
		filter,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	allocations, meta, err :=
		h.service.ListAllocations(
			r.Context(),
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivatePaymentsHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		allocations,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Refund Creation
// -------------------------------------------------------------------------

func (h *Handler) CreateRefund(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsCreateRefundRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeCreateRefundInput(
		CreateRefundInput{
			AmountMinor: request.AmountMinor,

			Reason: request.Reason,

			IdempotencyKey: request.IdempotencyKey,
		},
	)

	if err := ValidateCreateRefundInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	refund, err := h.service.CreateRefund(
		r.Context(),
		propertyID,
		paymentID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivatePaymentsHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		refund,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Refund Retrieval
// -------------------------------------------------------------------------

func (h *Handler) GetRefund(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, refundID, ok :=
		refundIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	refund, err := h.service.GetRefund(
		r.Context(),
		propertyID,
		paymentID,
		refundID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRefund(w, r, refund)
}

func (h *Handler) ListRefunds(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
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

	filter, err := parseRefundListFilter(
		r,
		propertyID,
		paymentID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	refunds, meta, err := h.service.ListRefunds(
		r.Context(),
		filter,
		page,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivatePaymentsHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		refunds,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Local Refund Lifecycle
// -------------------------------------------------------------------------

func (h *Handler) StartRefund(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, refundID, ok :=
		refundIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsRefundProviderRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeStartRefundInput(
		StartRefundInput{
			ProviderRefundID: request.ProviderRefundID,
		},
	)

	refund, err := h.service.StartRefund(
		r.Context(),
		propertyID,
		paymentID,
		refundID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRefund(w, r, refund)
}

func (h *Handler) SucceedRefund(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, refundID, ok :=
		refundIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsRefundProviderRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeSucceedRefundInput(
		SucceedRefundInput{
			ProviderRefundID: request.ProviderRefundID,
		},
	)

	refund, err := h.service.SucceedRefund(
		r.Context(),
		propertyID,
		paymentID,
		refundID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRefund(w, r, refund)
}

func (h *Handler) FailRefund(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, refundID, ok :=
		refundIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsFailureRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeFailRefundInput(
		FailRefundInput{
			FailureCode: request.FailureCode,

			FailureMessage: request.FailureMessage,
		},
	)

	if err := ValidateFailRefundInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	refund, err := h.service.FailRefund(
		r.Context(),
		propertyID,
		paymentID,
		refundID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRefund(w, r, refund)
}

func (h *Handler) CancelRefund(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, refundID, ok :=
		refundIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request paymentsCancelRefundRequest

	if err := decodePaymentsJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeCancelRefundInput(
		CancelRefundInput{
			Reason: request.Reason,
		},
	)

	refund, err := h.service.CancelRefund(
		r.Context(),
		propertyID,
		paymentID,
		refundID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRefund(w, r, refund)
}

// -------------------------------------------------------------------------
// Provider Refund Operations
// -------------------------------------------------------------------------

func (h *Handler) ProcessRefundWithProvider(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, refundID, ok :=
		refundIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	refund, err :=
		h.service.ProcessRefundWithProvider(
			r.Context(),
			propertyID,
			paymentID,
			refundID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRefund(w, r, refund)
}

func (h *Handler) ReconcileRefund(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, paymentID, refundID, ok :=
		refundIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	refund, err := h.service.ReconcileRefund(
		r.Context(),
		propertyID,
		paymentID,
		refundID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRefund(w, r, refund)
}

// -------------------------------------------------------------------------
// Request DTOs
// -------------------------------------------------------------------------

type paymentsCreatePaymentRequest struct {
	GuestID       *string `json:"guest_id"`
	ReservationID *string `json:"reservation_id"`

	Method   string `json:"method"`
	Currency string `json:"currency"`

	AmountMinor int64 `json:"amount_minor"`

	Provider *string `json:"provider"`

	ProviderPaymentID *string `json:"provider_payment_id"`

	IdempotencyKey *string `json:"idempotency_key"`

	Description *string `json:"description"`
}

type paymentsUpdatePaymentRequest struct {
	Description *string `json:"description"`
}

type paymentsProviderReferenceRequest struct {
	Provider *string `json:"provider"`

	ProviderPaymentID *string `json:"provider_payment_id"`
}

type paymentsFailureRequest struct {
	FailureCode *string `json:"failure_code"`

	FailureMessage *string `json:"failure_message"`
}

type paymentsCancelPaymentRequest struct {
	Description *string `json:"description"`
}

type paymentsProcessRequest struct {
	Provider string `json:"provider"`

	// Opaque/tokenized reference only.
	PaymentMethodRef *string `json:"payment_method_ref"`

	CustomerEmail string `json:"customer_email"`
}

type paymentsCreateAllocationRequest struct {
	InvoiceID string `json:"invoice_id"`

	AmountMinor int64 `json:"amount_minor"`
}

type paymentsCreateRefundRequest struct {
	AmountMinor int64 `json:"amount_minor"`

	Reason *string `json:"reason"`

	IdempotencyKey *string `json:"idempotency_key"`
}

type paymentsRefundProviderRequest struct {
	ProviderRefundID *string `json:"provider_refund_id"`
}

type paymentsCancelRefundRequest struct {
	Reason *string `json:"reason"`
}

// -------------------------------------------------------------------------
// Request Conversion
// -------------------------------------------------------------------------

func (r paymentsCreatePaymentRequest) input() (
	CreatePaymentInput,
	error,
) {
	guestID, err := parseOptionalPaymentsID(
		r.GuestID,
		"guest_id",
		"guest",
	)
	if err != nil {
		return CreatePaymentInput{}, err
	}
	reservationID, err := parseOptionalPaymentsID(
		r.ReservationID,
		"reservation_id",
		"reservation",
	)
	if err != nil {
		return CreatePaymentInput{}, err
	}

	method := ParseMethod(r.Method)

	input := NormalizeCreatePaymentInput(
		CreatePaymentInput{
			GuestID:       guestID,
			ReservationID: reservationID,

			Method: method,

			Currency: r.Currency,

			AmountMinor: r.AmountMinor,

			Provider: r.Provider,

			ProviderPaymentID: r.ProviderPaymentID,

			IdempotencyKey: r.IdempotencyKey,

			Description: r.Description,
		},
	)

	if err := ValidateCreatePaymentInput(
		input,
	); err != nil {
		return CreatePaymentInput{}, err
	}

	return input, nil
}

// -------------------------------------------------------------------------
// Payment Filters
// -------------------------------------------------------------------------

func parsePaymentListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (PaymentListFilter, error) {
	query := r.URL.Query()

	filter := PaymentListFilter{
		PropertyID: propertyID,
	}

	var err error

	filter.GuestID, err =
		parseOptionalPaymentsQueryID(
			query.Get("guest_id"),
			"guest_id",
			"guest",
		)
	if err != nil {
		return PaymentListFilter{}, err
	}

	if value := strings.TrimSpace(
		query.Get("status"),
	); value != "" {
		status := ParseStatus(value)

		if err := ValidatePaymentStatus(
			status,
		); err != nil {
			return PaymentListFilter{}, err
		}

		filter.Status = &status
	}

	if value := strings.TrimSpace(
		query.Get("method"),
	); value != "" {
		method := ParseMethod(value)

		if err := ValidatePaymentMethod(
			method,
		); err != nil {
			return PaymentListFilter{}, err
		}

		filter.Method = &method
	}

	if value := strings.TrimSpace(
		query.Get("currency"),
	); value != "" {
		currency := NormalizeCurrency(value)

		if err := ValidateCurrency(
			currency,
		); err != nil {
			return PaymentListFilter{}, err
		}

		filter.Currency = &currency
	}

	if value := strings.TrimSpace(
		query.Get("provider"),
	); value != "" {
		provider := NormalizeProvider(value)

		filter.Provider = &provider
	}

	filter.IncludeDeleted, err =
		parsePaymentsOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return PaymentListFilter{}, err
	}

	filter = NormalizePaymentListFilter(filter)

	if err := ValidatePaymentListFilter(
		filter,
	); err != nil {
		return PaymentListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Refund Filters
// -------------------------------------------------------------------------

func parseRefundListFilter(
	r *http.Request,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
) (RefundListFilter, error) {
	query := r.URL.Query()

	filter := RefundListFilter{
		PropertyID: propertyID,

		PaymentID: &paymentID,
	}

	if value := strings.TrimSpace(
		query.Get("status"),
	); value != "" {
		status := ParseRefundStatus(value)

		if err := ValidateRefundStatus(
			status,
		); err != nil {
			return RefundListFilter{}, err
		}

		filter.Status = &status
	}

	var err error

	filter.IncludeDeleted, err =
		parsePaymentsOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return RefundListFilter{}, err
	}

	filter = NormalizeRefundListFilter(filter)

	if err := ValidateRefundListFilter(
		filter,
	); err != nil {
		return RefundListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Path Helpers
// -------------------------------------------------------------------------

func paymentIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := paymentsPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	paymentID, ok := paymentsPathID(
		w,
		r,
		"paymentID",
		"payment",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, paymentID, true
}

func allocationIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return "", "", "", false
	}

	allocationID, ok := paymentsPathID(
		w,
		r,
		"allocationID",
		"payment allocation",
	)
	if !ok {
		return "", "", "", false
	}

	return propertyID,
		paymentID,
		allocationID,
		true
}

func refundIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, paymentID, ok :=
		paymentIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return "", "", "", false
	}

	refundID, ok := paymentsPathID(
		w,
		r,
		"refundID",
		"refund",
	)
	if !ok {
		return "", "", "", false
	}

	return propertyID,
		paymentID,
		refundID,
		true
}

func paymentsPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parsePaymentsID(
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

func parsePaymentsID(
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

func parseOptionalPaymentsID(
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

	id, err := parsePaymentsID(
		normalized,
		field,
		resource,
	)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

func parseOptionalPaymentsQueryID(
	value string,
	field string,
	resource string,
) (*identifiers.ID, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, nil
	}

	id, err := parsePaymentsID(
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
// Boolean Parsing
// -------------------------------------------------------------------------

func parsePaymentsOptionalBool(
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

func decodePaymentsJSON(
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
		maxPaymentsRequestBodyBytes,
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

func setPrivatePaymentsHeaders(
	w http.ResponseWriter,
) {
	w.Header().Set(
		"Cache-Control",
		"private, no-store",
	)
}

func (h *Handler) writePayment(
	w http.ResponseWriter,
	r *http.Request,
	payment *Payment,
) {
	setPrivatePaymentsHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		payment,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeProviderPayment(
	w http.ResponseWriter,
	r *http.Request,
	payment *Payment,
	emailQueued bool,
) {
	setPrivatePaymentsHeaders(w)

	response := struct {
		*Payment
		CheckoutURL               *string `json:"checkout_url,omitempty"`
		PaymentRequestEmailQueued bool    `json:"payment_request_email_queued"`
	}{
		Payment:                   payment,
		CheckoutURL:               cloneStringPointer(payment.CheckoutURL),
		PaymentRequestEmailQueued: emailQueued,
	}
	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		response,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writePaymentView(
	w http.ResponseWriter,
	r *http.Request,
	view *PaymentView,
) {
	setPrivatePaymentsHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		view,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeRefund(
	w http.ResponseWriter,
	r *http.Request,
	refund *Refund,
) {
	setPrivatePaymentsHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		refund,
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
		"failed to encode payments response",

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
