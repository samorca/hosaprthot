package paystack

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"testing"
)

func TestVerifySignature(t *testing.T) {
	body := []byte(`{"event":"charge.success"}`)
	secret := []byte("test-secret")
	mac := hmac.New(sha512.New, secret)
	_, _ = mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))

	if !verifySignature(body, signature, secret) {
		t.Fatal("expected matching Paystack signature to verify")
	}
	if verifySignature(body, signature, []byte("wrong-secret")) {
		t.Fatal("signature verified with the wrong secret")
	}
	if verifySignature(body, "invalid", secret) {
		t.Fatal("malformed signature unexpectedly verified")
	}
}
