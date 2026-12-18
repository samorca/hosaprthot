package brevo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samorca/gcirh/internal/notifications"
)

func TestSendSendsTransactionalEmail(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method %s", r.Method)
		}
		if r.Header.Get("api-key") != "test-api-key" {
			t.Fatal("Brevo API key header missing")
		}
		var payload struct {
			To      []map[string]string `json:"to"`
			Subject string              `json:"subject"`
			Text    string              `json:"textContent"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if len(payload.To) != 1 ||
			payload.To[0]["email"] != "guest@example.com" ||
			payload.Subject != "Payment requested" ||
			payload.Text != "Complete payment" {
			t.Fatalf("unexpected Brevo message payload: %+v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"messageId":"<message-1>"}`))
	}))
	defer server.Close()

	client, err := NewClientWithHTTPClient(
		"test-api-key",
		"hotel@example.com",
		"Hotel",
		server.URL,
		server.Client(),
	)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Send(context.Background(), notifications.EmailMessage{
		To:       notifications.Recipient{Address: "guest@example.com"},
		Subject:  "Payment requested",
		TextBody: "Complete payment",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Provider != "BREVO" || result.MessageID != "<message-1>" {
		t.Fatalf("unexpected Brevo result: %+v", result)
	}
}

func TestSendClassifiesRejectedMessageAsPermanent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "rejected", http.StatusBadRequest)
	}))
	defer server.Close()
	client, err := NewClientWithHTTPClient(
		"test-api-key",
		"hotel@example.com",
		"Hotel",
		server.URL,
		server.Client(),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Send(context.Background(), notifications.EmailMessage{
		To: notifications.Recipient{Address: "guest@example.com"},
	})
	deliveryError, ok := notifications.AsDeliveryError(err)
	if !ok || deliveryError.Class != notifications.DeliveryErrorPermanent {
		t.Fatalf("expected permanent Brevo delivery error, got %v", err)
	}
}
