package guests

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

type IdentityKeyring struct {
	activeKeyID string
	keys        map[string][]byte
}

func NewIdentityKeyring(
	activeKeyID string,
	encodedKeys map[string]string,
) (*IdentityKeyring, error) {
	activeKeyID = strings.TrimSpace(activeKeyID)
	if activeKeyID == "" {
		return nil, errors.New("active guest identity encryption key ID is required")
	}
	if len(activeKeyID) > 100 {
		return nil, errors.New("active guest identity encryption key ID must not exceed 100 characters")
	}
	keys := make(map[string][]byte, len(encodedKeys))
	for keyID, encodedKey := range encodedKeys {
		keyID = strings.TrimSpace(keyID)
		if keyID == "" {
			return nil, errors.New("guest identity encryption key IDs must not be blank")
		}
		if len(keyID) > 100 {
			return nil, errors.New("guest identity encryption key IDs must not exceed 100 characters")
		}
		key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encodedKey))
		if err != nil || len(key) != 32 {
			return nil, fmt.Errorf("guest identity encryption key %q must be base64-encoded 32-byte AES-256 material", keyID)
		}
		keys[keyID] = key
	}
	if _, ok := keys[activeKeyID]; !ok {
		return nil, errors.New("active guest identity encryption key ID is not in the keyring")
	}
	return &IdentityKeyring{activeKeyID: activeKeyID, keys: keys}, nil
}

func (k *IdentityKeyring) ActiveKeyID() string {
	if k == nil {
		return ""
	}
	return k.activeKeyID
}

func (k *IdentityKeyring) Encrypt(plaintext, associatedData []byte) ([]byte, string, error) {
	if k == nil {
		return nil, "", errors.New("guest identity encryption keyring is not initialized")
	}
	key := k.keys[k.activeKeyID]
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, "", fmt.Errorf("initialize guest identity encryption: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, "", fmt.Errorf("initialize guest identity authenticated encryption: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, "", fmt.Errorf("generate guest identity encryption nonce: %w", err)
	}
	ciphertext := gcm.Seal(nonce, nonce, plaintext, associatedData)
	return ciphertext, k.activeKeyID, nil
}

func (k *IdentityKeyring) Decrypt(
	keyID string,
	ciphertext,
	associatedData []byte,
) ([]byte, error) {
	if k == nil {
		return nil, errors.New("guest identity encryption keyring is not initialized")
	}
	key, ok := k.keys[strings.TrimSpace(keyID)]
	if !ok {
		return nil, fmt.Errorf("guest identity encryption key %q is unavailable", keyID)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("initialize guest identity decryption: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("initialize guest identity authenticated decryption: %w", err)
	}
	if len(ciphertext) < gcm.NonceSize() {
		return nil, errors.New("guest identity ciphertext is truncated")
	}
	nonce, sealed := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, sealed, associatedData)
	if err != nil {
		return nil, errors.New("guest identity ciphertext authentication failed")
	}
	return plaintext, nil
}
