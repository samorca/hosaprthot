package guests

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestIdentityKeyringEncryptsAndAuthenticatesAssociatedData(t *testing.T) {
	firstKey := make([]byte, 32)
	secondKey := make([]byte, 32)
	for i := range firstKey {
		firstKey[i] = byte(i + 1)
		secondKey[i] = byte(255 - i)
	}
	oldKeyring, err := NewIdentityKeyring("old", map[string]string{
		"old": base64.StdEncoding.EncodeToString(firstKey),
	})
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, keyID, err := oldKeyring.Encrypt([]byte("passport-data"), []byte("property/guest/identity"))
	if err != nil {
		t.Fatal(err)
	}
	if keyID != "old" {
		t.Fatalf("unexpected key ID %q", keyID)
	}

	rotatedKeyring, err := NewIdentityKeyring("new", map[string]string{
		"old": base64.StdEncoding.EncodeToString(firstKey),
		"new": base64.StdEncoding.EncodeToString(secondKey),
	})
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := rotatedKeyring.Decrypt(keyID, ciphertext, []byte("property/guest/identity"))
	if err != nil {
		t.Fatal(err)
	}
	if string(plaintext) != "passport-data" {
		t.Fatalf("unexpected plaintext %q", plaintext)
	}
	if _, err := rotatedKeyring.Decrypt(keyID, ciphertext, []byte("different-guest")); err == nil {
		t.Fatal("ciphertext authenticated for different associated data")
	}
	ciphertext[len(ciphertext)-1] ^= 0xff
	if _, err := rotatedKeyring.Decrypt(keyID, ciphertext, []byte("property/guest/identity")); err == nil {
		t.Fatal("tampered ciphertext unexpectedly decrypted")
	}
}

func TestNewIdentityKeyringRequiresActiveKeyAndAES256Material(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	if _, err := NewIdentityKeyring("missing", map[string]string{"other": key}); err == nil {
		t.Fatal("expected missing active key to fail")
	}
	if _, err := NewIdentityKeyring("active", map[string]string{"active": base64.StdEncoding.EncodeToString([]byte("short"))}); err == nil {
		t.Fatal("expected invalid AES key length to fail")
	}
	if _, err := NewIdentityKeyring(strings.Repeat("x", 101), map[string]string{
		strings.Repeat("x", 101): key,
	}); err == nil {
		t.Fatal("expected oversized key ID to fail")
	}
}
