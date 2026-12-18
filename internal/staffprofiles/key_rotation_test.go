package staffprofiles

import (
	"encoding/base64"
	"testing"

	"github.com/samorca/gcirh/internal/guests"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

func TestStaffAADBindsCiphertextToOrganizationStaffAndPurpose(t *testing.T) {
	key := make([]byte, 32)
	keyring, err := guests.NewIdentityKeyring("active", map[string]string{
		"active": base64.StdEncoding.EncodeToString(key),
	})
	if err != nil {
		t.Fatal(err)
	}
	organizationID := identifiers.ID("0123456789abcdef0123456789abcdef")
	userID := identifiers.ID("abcdef0123456789abcdef0123456789")
	aad := staffAAD(organizationID, userID, "sensitive")
	ciphertext, keyID, err := keyring.Encrypt([]byte("private staff data"), aad)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := keyring.Decrypt(keyID, ciphertext, aad)
	if err != nil || string(plaintext) != "private staff data" {
		t.Fatalf("decrypt with matching associated data failed: plaintext=%q err=%v", plaintext, err)
	}

	wrongAADs := [][]byte{
		staffAAD(identifiers.ID("fedcba9876543210fedcba9876543210"), userID, "sensitive"),
		staffAAD(organizationID, identifiers.ID("fedcba9876543210fedcba9876543210"), "sensitive"),
		staffAAD(organizationID, userID, "document"),
	}
	for _, wrongAAD := range wrongAADs {
		if _, err := keyring.Decrypt(keyID, ciphertext, wrongAAD); err == nil {
			t.Fatal("ciphertext decrypted with mismatched associated data")
		}
	}
}
