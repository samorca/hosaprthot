package paystack

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samorca/gcirh/internal/payments"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

func TestCreatePaymentInitializesHostedCheckout(t *testing.T) {
	paymentID, err := identifiers.New()
	if err != nil {
		t.Fatal(err)
	}
	propertyID, err := identifiers.New()
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/transaction/initialize" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-secret" {
			t.Fatal("Paystack authorization header missing")
		}
		var payload struct {
			Email     string            `json:"email"`
			Amount    int64             `json:"amount"`
			Currency  string            `json:"currency"`
			Reference string            `json:"reference"`
			Metadata  map[string]string `json:"metadata"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.Email != "guest@example.com" ||
			payload.Amount != 25000 ||
			payload.Currency != "ZAR" ||
			payload.Reference != paymentID.String() ||
			payload.Metadata["property_id"] != propertyID.String() {
			t.Fatalf("unexpected Paystack request payload: %+v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":true,"data":{"reference":"` +
			paymentID.String() +
			`","amount":25000,"currency":"ZAR","authorization_url":"https://checkout.paystack.com/example"}}`))
	}))
	defer server.Close()

	client, err := NewClientWithHTTPClient(
		"test-secret",
		"https://example.com/payment/callback",
		server.URL,
		server.Client(),
	)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.CreatePayment(context.Background(), payments.ProviderPaymentRequest{
		PaymentID:   paymentID,
		PropertyID:  propertyID,
		AmountMinor: 25000,
		Currency:    "zar",
		Method:      payments.MethodCard,
		Metadata: map[string]string{
			"customer_email": "guest@example.com",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != payments.ProviderStatusPending ||
		result.Metadata["authorization_url"] != "https://checkout.paystack.com/example" {
		t.Fatalf("unexpected hosted checkout result: %+v", result)
	}
}

func TestTransactionStatusRejectsUnknownProviderStatus(t *testing.T) {
	if _, _, _, err := transactionStatus("not-a-status", ""); err == nil {
		t.Fatal("expected unknown Paystack status to fail")
	}
}
