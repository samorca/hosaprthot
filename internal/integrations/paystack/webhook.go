package paystack

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/samorca/gcirh/internal/payments"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const signatureHeader = "X-Paystack-Signature"

type WebhookVerifier struct {
	client    *Client
	secretKey []byte
}

func NewWebhookVerifier(client *Client, secretKey string) (*WebhookVerifier, error) {
	if client == nil {
		return nil, errors.New("Paystack client is required for webhook verification")
	}
	if strings.TrimSpace(secretKey) == "" {
		return nil, errors.New("Paystack webhook secret is required")
	}
	return &WebhookVerifier{
		client:    client,
		secretKey: []byte(strings.TrimSpace(secretKey)),
	}, nil
}

func (v *WebhookVerifier) ProviderName() string { return "PAYSTACK" }

func (v *WebhookVerifier) VerifyAndParse(
	ctx context.Context,
	request payments.WebhookRequest,
) (*payments.WebhookEvent, error) {
	if v == nil || v.client == nil {
		return nil, errors.New("Paystack webhook verifier is not initialized")
	}
	signature := firstHeader(request.Headers, signatureHeader)
	if !verifySignature(request.Body, signature, v.secretKey) {
		return nil, errors.New("Paystack webhook signature is invalid")
	}

	var payload struct {
		Event string `json:"event"`
		Data  struct {
			ID        json.Number     `json:"id"`
			Reference string          `json:"reference"`
			Status    string          `json:"status"`
			Amount    int64           `json:"amount"`
			Currency  string          `json:"currency"`
			Metadata  json.RawMessage `json:"metadata"`
		} `json:"data"`
	}
	decoder := json.NewDecoder(bytes.NewReader(request.Body))
	decoder.UseNumber()
	if err := decoder.Decode(&payload); err != nil {
		return nil, errors.New("Paystack webhook body is invalid JSON")
	}

	var eventType payments.WebhookEventType
	switch strings.ToLower(strings.TrimSpace(payload.Event)) {
	case "charge.success":
		eventType = payments.WebhookEventPaymentSucceeded
	case "charge.failed":
		eventType = payments.WebhookEventPaymentFailed
	default:
		return nil, fmt.Errorf("unsupported Paystack webhook event %q", payload.Event)
	}
	reference := strings.TrimSpace(payload.Data.Reference)
	if reference == "" {
		return nil, errors.New("Paystack webhook has no transaction reference")
	}

	// Never trust the webhook's transaction data alone. Re-fetch the
	// transaction from Paystack before allowing a payment state transition.
	transaction, err := v.client.GetPayment(ctx, reference)
	if err != nil {
		return nil, fmt.Errorf("verify Paystack transaction: %w", err)
	}
	if transaction.ProviderPaymentID != reference {
		return nil, errors.New("verified Paystack reference does not match webhook")
	}
	if eventType == payments.WebhookEventPaymentSucceeded &&
		transaction.Status != payments.ProviderStatusSucceeded {
		return nil, errors.New("Paystack webhook reports success but verified transaction is not successful")
	}
	if eventType == payments.WebhookEventPaymentFailed &&
		transaction.Status != payments.ProviderStatusFailed {
		return nil, errors.New("Paystack webhook reports failure but verified transaction is not failed")
	}
	if payload.Data.Amount != 0 && transaction.AmountMinor != payload.Data.Amount {
		return nil, errors.New("Paystack webhook amount differs from verified transaction")
	}
	if payload.Data.Currency != "" &&
		!strings.EqualFold(transaction.Currency, payload.Data.Currency) {
		return nil, errors.New("Paystack webhook currency differs from verified transaction")
	}

	metadata := transaction.Metadata
	paymentIDValue := strings.TrimSpace(metadata["payment_id"])
	if paymentIDValue == "" {
		paymentIDValue = reference
	}
	paymentID, err := identifiers.Parse(paymentIDValue)
	if err != nil {
		return nil, errors.New("Paystack metadata does not identify a local payment")
	}
	propertyID, err := identifiers.Parse(strings.TrimSpace(metadata["property_id"]))
	if err != nil {
		return nil, errors.New("Paystack metadata does not identify a local property")
	}

	eventID := payload.Data.ID.String()
	if eventID == "" || eventID == "0" {
		eventID = strings.ToLower(payload.Event) + ":" + reference
	}
	failureCode := cloneString(transaction.FailureCode)
	failureMessage := cloneString(transaction.FailureMessage)
	return &payments.WebhookEvent{
		EventID:           eventID,
		Provider:          "PAYSTACK",
		Type:              eventType,
		PropertyID:        propertyID,
		PaymentID:         paymentID,
		ProviderPaymentID: reference,
		AmountMinor:       transaction.AmountMinor,
		Currency:          transaction.Currency,
		FailureCode:       failureCode,
		FailureMessage:    failureMessage,
		Metadata:          metadata,
	}, nil
}

func verifySignature(body []byte, signature string, secret []byte) bool {
	provided, err := hex.DecodeString(strings.TrimSpace(signature))
	if err != nil || len(provided) != sha512.Size {
		return false
	}
	mac := hmac.New(sha512.New, secret)
	_, _ = mac.Write(body)
	return hmac.Equal(provided, mac.Sum(nil))
}

func firstHeader(headers map[string][]string, key string) string {
	for name, values := range headers {
		if strings.EqualFold(name, key) && len(values) > 0 {
			return values[0]
		}
	}
	return ""
}

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

var _ payments.WebhookVerifier = (*WebhookVerifier)(nil)
