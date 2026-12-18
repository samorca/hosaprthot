package brevo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/notifications"
)

const apiURL = "https://api.brevo.com/v3/smtp/email"

const maxResponseBytes = 1 << 20

type Client struct {
	apiKey      string
	senderEmail string
	senderName  string
	endpoint    string
	httpClient  *http.Client
}

func NewClient(apiKey, senderEmail, senderName string) (*Client, error) {
	return NewClientWithHTTPClient(
		apiKey,
		senderEmail,
		senderName,
		apiURL,
		&http.Client{Timeout: 15 * time.Second},
	)
}

// NewClientWithHTTPClient is intended for tests and explicitly managed
// transports. Production callers should use NewClient.
func NewClientWithHTTPClient(
	apiKey string,
	senderEmail string,
	senderName string,
	endpoint string,
	httpClient *http.Client,
) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("Brevo API key is required")
	}
	if strings.TrimSpace(senderEmail) == "" || strings.TrimSpace(senderName) == "" {
		return nil, errors.New("Brevo sender email and name are required")
	}
	if httpClient == nil {
		return nil, errors.New("Brevo HTTP client is required")
	}
	return &Client{
		apiKey:      strings.TrimSpace(apiKey),
		senderEmail: strings.TrimSpace(senderEmail),
		senderName:  strings.TrimSpace(senderName),
		endpoint:    strings.TrimSpace(endpoint),
		httpClient:  httpClient,
	}, nil
}

func (c *Client) Name() string { return "BREVO" }

func (c *Client) Send(
	ctx context.Context,
	message notifications.EmailMessage,
) (*notifications.EmailResult, error) {
	if c == nil || c.httpClient == nil {
		return nil, notifications.NewPermanentDeliveryError(
			"BREVO_NOT_CONFIGURED",
			"Brevo email delivery is not configured",
			nil,
		)
	}
	to := map[string]string{"email": message.To.Address}
	if message.To.Name != nil && strings.TrimSpace(*message.To.Name) != "" {
		to["name"] = strings.TrimSpace(*message.To.Name)
	}
	body := map[string]any{
		"sender": map[string]string{
			"name":  c.senderName,
			"email": c.senderEmail,
		},
		"to":          []map[string]string{to},
		"subject":     message.Subject,
		"textContent": message.TextBody,
		"tags":        []string{"gcirh-notification"},
	}
	if message.HTMLBody != nil && strings.TrimSpace(*message.HTMLBody) != "" {
		body["htmlContent"] = *message.HTMLBody
	}

	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, notifications.NewPermanentDeliveryError(
			"BREVO_REQUEST_INVALID",
			"email message could not be encoded",
			err,
		)
	}
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.endpoint,
		bytes.NewReader(encoded),
	)
	if err != nil {
		return nil, notifications.NewPermanentDeliveryError(
			"BREVO_REQUEST_INVALID",
			"email request could not be created",
			err,
		)
	}
	request.Header.Set("api-key", c.apiKey)
	request.Header.Set("accept", "application/json")
	request.Header.Set("content-type", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, notifications.NewTransientDeliveryError(
			"BREVO_UNAVAILABLE",
			"Brevo could not be reached",
			err,
		)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		if response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500 {
			return nil, notifications.NewTransientDeliveryError(
				"BREVO_TEMPORARY_ERROR",
				fmt.Sprintf("Brevo returned HTTP %d", response.StatusCode),
				nil,
			)
		}
		return nil, notifications.NewPermanentDeliveryError(
			"BREVO_REJECTED",
			fmt.Sprintf("Brevo rejected the email with HTTP %d", response.StatusCode),
			nil,
		)
	}

	var result struct {
		MessageID string `json:"messageId"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(&result); err != nil {
		return nil, notifications.NewTransientDeliveryError(
			"BREVO_INVALID_RESPONSE",
			"Brevo returned an invalid response",
			err,
		)
	}
	if strings.TrimSpace(result.MessageID) == "" {
		return nil, notifications.NewTransientDeliveryError(
			"BREVO_MISSING_MESSAGE_ID",
			"Brevo response did not contain a message reference",
			nil,
		)
	}
	return &notifications.EmailResult{
		Provider:  "BREVO",
		MessageID: strings.TrimSpace(result.MessageID),
	}, nil
}

var _ notifications.EmailSender = (*Client)(nil)
