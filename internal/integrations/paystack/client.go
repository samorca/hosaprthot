package paystack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/payments"
)

const apiBaseURL = "https://api.paystack.co"

const maxResponseBytes = 1 << 20

// Client implements the Paystack transaction and refund API.
type Client struct {
	secretKey   string
	callbackURL string
	baseURL     string
	httpClient  *http.Client
}

func NewClient(secretKey, callbackURL string) (*Client, error) {
	return NewClientWithHTTPClient(
		secretKey,
		callbackURL,
		apiBaseURL,
		&http.Client{Timeout: 15 * time.Second},
	)
}

// NewClientWithHTTPClient supports deterministic HTTP tests and controlled
// transport configuration. Production callers should use NewClient.
func NewClientWithHTTPClient(
	secretKey string,
	callbackURL string,
	baseURL string,
	httpClient *http.Client,
) (*Client, error) {
	if strings.TrimSpace(secretKey) == "" {
		return nil, errors.New("Paystack secret key is required")
	}
	if strings.TrimSpace(callbackURL) == "" {
		return nil, errors.New("Paystack callback URL is required")
	}
	if httpClient == nil {
		return nil, errors.New("Paystack HTTP client is required")
	}
	parsed, err := url.ParseRequestURI(baseURL)
	loopbackHTTP := err == nil &&
		parsed.Scheme == "http" &&
		(parsed.Hostname() == "localhost" ||
			net.ParseIP(parsed.Hostname()) != nil &&
				net.ParseIP(parsed.Hostname()).IsLoopback())
	if err != nil || parsed.Host == "" ||
		parsed.Scheme != "https" && !loopbackHTTP {
		return nil, errors.New("Paystack API base URL must be HTTPS")
	}

	return &Client{
		secretKey:   strings.TrimSpace(secretKey),
		callbackURL: strings.TrimSpace(callbackURL),
		baseURL:     strings.TrimRight(baseURL, "/"),
		httpClient:  httpClient,
	}, nil
}

func (c *Client) Name() string { return "PAYSTACK" }

func (c *Client) CreatePayment(
	ctx context.Context,
	request payments.ProviderPaymentRequest,
) (*payments.ProviderPaymentResult, error) {
	email := strings.TrimSpace(request.Metadata["customer_email"])
	if email == "" {
		return nil, errors.New("Paystack checkout requires a customer email")
	}
	reference := request.PaymentID.String()
	metadata := make(map[string]string, len(request.Metadata)+2)
	for key, value := range request.Metadata {
		metadata[key] = value
	}
	metadata["payment_id"] = request.PaymentID.String()
	metadata["property_id"] = request.PropertyID.String()

	body := map[string]any{
		"email":        email,
		"amount":       request.AmountMinor,
		"currency":     strings.ToUpper(request.Currency),
		"reference":    reference,
		"callback_url": c.callbackURL,
		"metadata":     metadata,
	}
	if request.Description != nil {
		body["label"] = *request.Description
	}

	var response struct {
		Reference        string `json:"reference"`
		Amount           int64  `json:"amount"`
		Currency         string `json:"currency"`
		AuthorizationURL string `json:"authorization_url"`
		Status           string `json:"status"`
	}
	if err := c.request(ctx, http.MethodPost, "/transaction/initialize", body, &response); err != nil {
		return nil, err
	}
	if response.Reference == "" || response.AuthorizationURL == "" {
		return nil, errors.New("Paystack returned an incomplete checkout response")
	}
	if response.Amount != 0 && response.Amount != request.AmountMinor {
		return nil, errors.New("Paystack checkout amount does not match the requested amount")
	}
	if response.Currency != "" && !strings.EqualFold(response.Currency, request.Currency) {
		return nil, errors.New("Paystack checkout currency does not match the requested currency")
	}

	return &payments.ProviderPaymentResult{
		Provider:          "PAYSTACK",
		ProviderPaymentID: response.Reference,
		Status:            payments.ProviderStatusPending,
		AmountMinor:       request.AmountMinor,
		Currency:          strings.ToUpper(request.Currency),
		Metadata: map[string]string{
			"authorization_url": response.AuthorizationURL,
		},
	}, nil
}

func (c *Client) GetPayment(
	ctx context.Context,
	providerPaymentID string,
) (*payments.ProviderPaymentResult, error) {
	reference := strings.TrimSpace(providerPaymentID)
	if reference == "" {
		return nil, errors.New("Paystack reference is required")
	}

	var response struct {
		ID              int64           `json:"id"`
		Reference       string          `json:"reference"`
		Amount          int64           `json:"amount"`
		Currency        string          `json:"currency"`
		Status          string          `json:"status"`
		GatewayResponse string          `json:"gateway_response"`
		Metadata        json.RawMessage `json:"metadata"`
	}
	if err := c.request(
		ctx,
		http.MethodGet,
		"/transaction/verify/"+url.PathEscape(reference),
		nil,
		&response,
	); err != nil {
		return nil, err
	}

	status, failureCode, failureMessage, err := transactionStatus(
		response.Status,
		response.GatewayResponse,
	)
	if err != nil {
		return nil, err
	}
	return &payments.ProviderPaymentResult{
		Provider:          "PAYSTACK",
		ProviderPaymentID: response.Reference,
		Status:            status,
		AmountMinor:       response.Amount,
		Currency:          strings.ToUpper(response.Currency),
		FailureCode:       failureCode,
		FailureMessage:    failureMessage,
		Metadata:          stringMetadata(response.Metadata),
	}, nil
}

func (c *Client) CancelPayment(
	context.Context,
	string,
) (*payments.ProviderPaymentResult, error) {
	return nil, errors.New("Paystack does not support cancelling initialized transactions")
}

func (c *Client) CreateRefund(
	ctx context.Context,
	request payments.ProviderRefundRequest,
) (*payments.ProviderRefundResult, error) {
	body := map[string]any{
		"transaction": request.ProviderPaymentID,
		"amount":      request.AmountMinor,
		"currency":    strings.ToUpper(request.Currency),
	}
	if request.Reason != nil {
		body["customer_note"] = *request.Reason
		body["merchant_note"] = *request.Reason
	}
	body["metadata"] = map[string]string{
		"payment_id":  request.PaymentID.String(),
		"property_id": request.PropertyID.String(),
		"refund_id":   request.RefundID.String(),
	}

	var response struct {
		ID                   json.Number `json:"id"`
		RefundReference      string      `json:"refund_reference"`
		TransactionReference string      `json:"transaction_reference"`
		Amount               int64       `json:"amount"`
		Currency             string      `json:"currency"`
		Status               string      `json:"status"`
	}
	if err := c.request(ctx, http.MethodPost, "/refund", body, &response); err != nil {
		return nil, err
	}
	id := response.RefundReference
	if id == "" {
		id = response.ID.String()
	}
	if id == "" {
		return nil, errors.New("Paystack returned an incomplete refund response")
	}
	status, failureCode, failureMessage, err := refundStatus(response.Status)
	if err != nil {
		return nil, err
	}
	return &payments.ProviderRefundResult{
		Provider:          "PAYSTACK",
		ProviderRefundID:  id,
		ProviderPaymentID: request.ProviderPaymentID,
		Status:            status,
		AmountMinor:       response.Amount,
		Currency:          strings.ToUpper(response.Currency),
		FailureCode:       failureCode,
		FailureMessage:    failureMessage,
	}, nil
}

func (c *Client) GetRefund(
	ctx context.Context,
	providerRefundID string,
) (*payments.ProviderRefundResult, error) {
	id := strings.TrimSpace(providerRefundID)
	if id == "" {
		return nil, errors.New("Paystack refund reference is required")
	}
	var response struct {
		ID                   json.Number `json:"id"`
		RefundReference      string      `json:"refund_reference"`
		TransactionReference string      `json:"transaction_reference"`
		Amount               int64       `json:"amount"`
		Currency             string      `json:"currency"`
		Status               string      `json:"status"`
	}
	if err := c.request(ctx, http.MethodGet, "/refund/"+url.PathEscape(id), nil, &response); err != nil {
		return nil, err
	}
	reference := response.RefundReference
	if reference == "" {
		reference = response.ID.String()
	}
	status, failureCode, failureMessage, err := refundStatus(response.Status)
	if err != nil {
		return nil, err
	}
	return &payments.ProviderRefundResult{
		Provider:          "PAYSTACK",
		ProviderRefundID:  reference,
		ProviderPaymentID: response.TransactionReference,
		Status:            status,
		AmountMinor:       response.Amount,
		Currency:          strings.ToUpper(response.Currency),
		FailureCode:       failureCode,
		FailureMessage:    failureMessage,
	}, nil
}

func (c *Client) CancelRefund(
	context.Context,
	string,
) (*payments.ProviderRefundResult, error) {
	return nil, errors.New("Paystack does not support cancelling refunds")
}

type envelope struct {
	Status  bool            `json:"status"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (c *Client) request(
	ctx context.Context,
	method string,
	path string,
	body any,
	destination any,
) error {
	var bodyReader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode Paystack request: %w", err)
		}
		bodyReader = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(
		ctx,
		method,
		c.baseURL+path,
		bodyReader,
	)
	if err != nil {
		return fmt.Errorf("create Paystack request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+c.secretKey)
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("Paystack request failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("Paystack request returned HTTP %d", response.StatusCode)
	}

	decoder := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes))
	var result envelope
	if err := decoder.Decode(&result); err != nil {
		return fmt.Errorf("decode Paystack response: %w", err)
	}
	if !result.Status {
		return errors.New("Paystack rejected the request")
	}
	if err := json.Unmarshal(result.Data, destination); err != nil {
		return fmt.Errorf("decode Paystack response data: %w", err)
	}
	return nil
}

func transactionStatus(
	value string,
	gatewayMessage string,
) (payments.ProviderStatus, *string, *string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "success":
		return payments.ProviderStatusSucceeded, nil, nil, nil
	case "pending", "ongoing", "processing", "queued", "otp":
		return payments.ProviderStatusProcessing, nil, nil, nil
	case "abandoned":
		code := "ABANDONED"
		message := "Paystack checkout was abandoned"
		return payments.ProviderStatusCancelled, &code, &message, nil
	case "failed", "reversed":
		code := strings.ToUpper(strings.TrimSpace(value))
		message := strings.TrimSpace(gatewayMessage)
		if message == "" {
			message = "Paystack transaction did not complete"
		}
		return payments.ProviderStatusFailed, &code, &message, nil
	default:
		return "", nil, nil, fmt.Errorf("Paystack returned unsupported transaction status %q", value)
	}
}

func refundStatus(
	value string,
) (payments.ProviderStatus, *string, *string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "processed", "success", "succeeded":
		return payments.ProviderStatusSucceeded, nil, nil, nil
	case "pending", "processing", "ongoing":
		return payments.ProviderStatusProcessing, nil, nil, nil
	case "failed", "needs_attention":
		code := strings.ToUpper(strings.TrimSpace(value))
		message := "Paystack refund did not complete"
		return payments.ProviderStatusFailed, &code, &message, nil
	default:
		return "", nil, nil, fmt.Errorf("Paystack returned unsupported refund status %q", value)
	}
}

func stringMetadata(raw json.RawMessage) map[string]string {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var values map[string]any
	if json.Unmarshal(raw, &values) != nil {
		return nil
	}
	result := make(map[string]string, len(values))
	for key, value := range values {
		switch typed := value.(type) {
		case string:
			result[key] = typed
		case json.Number:
			result[key] = typed.String()
		case float64:
			result[key] = strconv.FormatFloat(typed, 'f', -1, 64)
		}
	}
	return result
}
