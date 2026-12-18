package identifiers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

const (
	// IDBytes produces 128-bit identifiers represented by 32 hexadecimal
	// characters.
	IDBytes = 16

	// ReferenceBytes controls the random component used by public/business
	// references such as reservation and invoice references.
	ReferenceBytes = 6
)

var (
	ErrInvalidID        = errors.New("invalid identifier")
	ErrInvalidReference = errors.New("invalid reference")
)

// ID represents an internal application identifier.
//
// IDs are intentionally represented as strings at the application boundary.
// The database schema can later enforce the corresponding storage format.
type ID string

// String returns the identifier's string representation.
func (id ID) String() string {
	return string(id)
}

// IsZero reports whether the identifier is empty.
func (id ID) IsZero() bool {
	return strings.TrimSpace(string(id)) == ""
}

// New generates a new internal identifier using cryptographically secure
// randomness.
func New() (ID, error) {
	value, err := randomHex(IDBytes)
	if err != nil {
		return "", fmt.Errorf(
			"generate identifier: %w",
			err,
		)
	}

	return ID(value), nil
}

// MustNew generates a new identifier and panics if secure random generation
// fails.
//
// Prefer New when the caller can meaningfully propagate the error.
func MustNew() ID {
	id, err := New()
	if err != nil {
		panic(err)
	}

	return id
}

// Parse validates and normalizes an internal identifier.
func Parse(value string) (ID, error) {
	value = strings.TrimSpace(value)

	if len(value) != IDBytes*2 {
		return "", ErrInvalidID
	}

	decoded, err := hex.DecodeString(value)
	if err != nil || len(decoded) != IDBytes {
		return "", ErrInvalidID
	}

	return ID(
		strings.ToLower(value),
	), nil
}

// IsValid reports whether a string contains a valid internal identifier.
func IsValid(value string) bool {
	_, err := Parse(value)
	return err == nil
}

// Reference represents a human-facing business reference.
//
// Examples:
//
//	RSV-6A8BCE12F920
//	INV-DF51E2A70C81
//	PAY-A92C51D0E733
//
// References are not intended to replace internal entity IDs.
type Reference string

// String returns the reference's string representation.
func (r Reference) String() string {
	return string(r)
}

// IsZero reports whether the reference is empty.
func (r Reference) IsZero() bool {
	return strings.TrimSpace(string(r)) == ""
}

// NewReference creates a public/business reference with the supplied prefix.
//
// Prefixes should be short, stable identifiers such as:
//
//	RSV
//	INV
//	PAY
//	REF
//	MTN
func NewReference(
	prefix string,
) (Reference, error) {
	prefix, err := normalizePrefix(prefix)
	if err != nil {
		return "", err
	}

	randomPart, err := randomHex(ReferenceBytes)
	if err != nil {
		return "", fmt.Errorf(
			"generate reference: %w",
			err,
		)
	}

	return Reference(
		prefix +
			"-" +
			strings.ToUpper(randomPart),
	), nil
}

// MustNewReference creates a reference and panics if reference generation
// fails.
//
// Prefer NewReference where an error can be cleanly propagated.
func MustNewReference(
	prefix string,
) Reference {
	reference, err := NewReference(prefix)
	if err != nil {
		panic(err)
	}

	return reference
}

// ParseReference validates a reference with the expected prefix.
func ParseReference(
	value string,
	expectedPrefix string,
) (Reference, error) {
	expectedPrefix, err := normalizePrefix(
		expectedPrefix,
	)
	if err != nil {
		return "", err
	}

	value = strings.ToUpper(
		strings.TrimSpace(value),
	)

	expectedLength :=
		len(expectedPrefix) +
			1 +
			(ReferenceBytes * 2)

	if len(value) != expectedLength {
		return "", ErrInvalidReference
	}

	expectedStart := expectedPrefix + "-"

	if !strings.HasPrefix(
		value,
		expectedStart,
	) {
		return "", ErrInvalidReference
	}

	randomPart := strings.TrimPrefix(
		value,
		expectedStart,
	)

	decoded, err := hex.DecodeString(randomPart)
	if err != nil ||
		len(decoded) != ReferenceBytes {
		return "", ErrInvalidReference
	}

	return Reference(value), nil
}

// IsValidReference reports whether value is valid for the expected prefix.
func IsValidReference(
	value string,
	expectedPrefix string,
) bool {
	_, err := ParseReference(
		value,
		expectedPrefix,
	)

	return err == nil
}

func normalizePrefix(
	prefix string,
) (string, error) {
	prefix = strings.ToUpper(
		strings.TrimSpace(prefix),
	)

	if prefix == "" {
		return "", fmt.Errorf(
			"%w: prefix must not be empty",
			ErrInvalidReference,
		)
	}

	// Keep prefixes intentionally simple so references remain safe for URLs,
	// logs, receipts, invoices, and manual communication.
	for _, char := range prefix {
		if char < 'A' || char > 'Z' {
			return "", fmt.Errorf(
				"%w: prefix must contain only A-Z",
				ErrInvalidReference,
			)
		}
	}

	if len(prefix) > 8 {
		return "", fmt.Errorf(
			"%w: prefix must not exceed 8 characters",
			ErrInvalidReference,
		)
	}

	return prefix, nil
}

func randomHex(
	byteCount int,
) (string, error) {
	if byteCount <= 0 {
		return "", errors.New(
			"random byte count must be greater than zero",
		)
	}

	buffer := make(
		[]byte,
		byteCount,
	)

	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf(
			"read secure random bytes: %w",
			err,
		)
	}

	return hex.EncodeToString(buffer), nil
}
