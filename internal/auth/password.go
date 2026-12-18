package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	defaultArgonMemory      uint32 = 19 * 1024
	defaultArgonIterations  uint32 = 2
	defaultArgonParallelism uint8  = 1
	defaultArgonSaltLength         = 16
	defaultArgonKeyLength   uint32 = 32

	// Password length policy belongs here because this package owns password
	// authentication.
	//
	// Keep the maximum high enough for passphrases and password managers while
	// preventing unreasonable resource use from enormous authentication input.
	defaultPasswordMinLength = 12
	defaultPasswordMaxLength = 128
)

// PasswordHasher provides password hashing and verification.
//
// Services should depend on this interface rather than directly depending on
// Argon2.
type PasswordHasher interface {
	Hash(password string) (string, error)

	Verify(
		password string,
		encodedHash string,
	) (bool, error)

	NeedsRehash(
		encodedHash string,
	) bool
}

// PasswordPolicy contains basic password acceptance rules.
//
// More advanced controls such as breached-password checking can be introduced
// separately without complicating the hashing implementation.
type PasswordPolicy struct {
	MinLength int
	MaxLength int
}

// DefaultPasswordPolicy returns the initial GCIRH password policy.
func DefaultPasswordPolicy() PasswordPolicy {
	return PasswordPolicy{
		MinLength: defaultPasswordMinLength,
		MaxLength: defaultPasswordMaxLength,
	}
}

// Validate validates a plaintext password before hashing.
//
// This deliberately does not require arbitrary combinations of uppercase,
// lowercase, numbers, and symbols.
func (p PasswordPolicy) Validate(
	password string,
) error {
	if p.MinLength <= 0 {
		p.MinLength = defaultPasswordMinLength
	}

	if p.MaxLength <= 0 {
		p.MaxLength = defaultPasswordMaxLength
	}

	if p.MaxLength < p.MinLength {
		return errors.New(
			"password policy maximum length must not be less than minimum length",
		)
	}

	length := len([]rune(password))

	if length < p.MinLength {
		return ErrPasswordUnacceptable(
			fmt.Sprintf(
				"must be at least %d characters",
				p.MinLength,
			),
		)
	}

	if length > p.MaxLength {
		return ErrPasswordUnacceptable(
			fmt.Sprintf(
				"must not exceed %d characters",
				p.MaxLength,
			),
		)
	}

	return nil
}

// Argon2Params controls the Argon2id cost parameters.
//
// Memory is measured in KiB.
type Argon2Params struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

// DefaultArgon2Params returns the initial Argon2id configuration.
func DefaultArgon2Params() Argon2Params {
	return Argon2Params{
		Memory:      defaultArgonMemory,
		Iterations:  defaultArgonIterations,
		Parallelism: defaultArgonParallelism,
		SaltLength:  defaultArgonSaltLength,
		KeyLength:   defaultArgonKeyLength,
	}
}

// Argon2Hasher hashes passwords with Argon2id.
type Argon2Hasher struct {
	params Argon2Params
	policy PasswordPolicy
}

// NewArgon2Hasher creates an Argon2id password hasher.
func NewArgon2Hasher(
	params Argon2Params,
	policy PasswordPolicy,
) (*Argon2Hasher, error) {
	if params.Memory == 0 {
		return nil, errors.New(
			"argon2 memory must be greater than zero",
		)
	}

	if params.Iterations == 0 {
		return nil, errors.New(
			"argon2 iterations must be greater than zero",
		)
	}

	if params.Parallelism == 0 {
		return nil, errors.New(
			"argon2 parallelism must be greater than zero",
		)
	}

	if params.SaltLength < 16 {
		return nil, errors.New(
			"argon2 salt length must be at least 16 bytes",
		)
	}

	if params.KeyLength < 16 {
		return nil, errors.New(
			"argon2 key length must be at least 16 bytes",
		)
	}

	if policy.MinLength <= 0 {
		policy.MinLength = defaultPasswordMinLength
	}

	if policy.MaxLength <= 0 {
		policy.MaxLength = defaultPasswordMaxLength
	}

	if policy.MaxLength < policy.MinLength {
		return nil, errors.New(
			"password policy maximum length must not be less than minimum length",
		)
	}

	return &Argon2Hasher{
		params: params,
		policy: policy,
	}, nil
}

// NewDefaultPasswordHasher creates the platform's default password hasher.
func NewDefaultPasswordHasher() (*Argon2Hasher, error) {
	return NewArgon2Hasher(
		DefaultArgon2Params(),
		DefaultPasswordPolicy(),
	)
}

// Hash validates and hashes a plaintext password.
//
// A new cryptographically random salt is generated for every password.
func (h *Argon2Hasher) Hash(
	password string,
) (string, error) {
	if h == nil {
		return "", errors.New(
			"password hasher is not initialized",
		)
	}

	if err := h.policy.Validate(password); err != nil {
		return "", err
	}

	salt := make(
		[]byte,
		h.params.SaltLength,
	)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf(
			"generate password salt: %w",
			err,
		)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		h.params.Iterations,
		h.params.Memory,
		h.params.Parallelism,
		h.params.KeyLength,
	)

	return encodeArgon2Hash(
		h.params,
		salt,
		hash,
	), nil
}

// Verify compares a plaintext password with an encoded Argon2id hash.
//
// The comparison between the derived key and stored key is constant-time.
func (h *Argon2Hasher) Verify(
	password string,
	encodedHash string,
) (bool, error) {
	if h == nil {
		return false, errors.New(
			"password hasher is not initialized",
		)
	}

	params, salt, expectedHash, err := decodeArgon2Hash(
		encodedHash,
	)
	if err != nil {
		return false, fmt.Errorf(
			"decode password hash: %w",
			err,
		)
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		params.Iterations,
		params.Memory,
		params.Parallelism,
		params.KeyLength,
	)

	if len(actualHash) != len(expectedHash) {
		return false, nil
	}

	return subtle.ConstantTimeCompare(
		actualHash,
		expectedHash,
	) == 1, nil
}

// NeedsRehash reports whether an existing hash uses parameters different from
// the current configuration.
//
// This allows successful login to transparently migrate older password hashes
// to stronger parameters in the future.
func (h *Argon2Hasher) NeedsRehash(
	encodedHash string,
) bool {
	if h == nil {
		return true
	}

	params, _, _, err := decodeArgon2Hash(
		encodedHash,
	)
	if err != nil {
		return true
	}

	return params.Memory != h.params.Memory ||
		params.Iterations != h.params.Iterations ||
		params.Parallelism != h.params.Parallelism ||
		params.SaltLength != h.params.SaltLength ||
		params.KeyLength != h.params.KeyLength
}

func encodeArgon2Hash(
	params Argon2Params,
	salt []byte,
	hash []byte,
) string {
	saltEncoded := base64.RawStdEncoding.EncodeToString(
		salt,
	)

	hashEncoded := base64.RawStdEncoding.EncodeToString(
		hash,
	)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		params.Memory,
		params.Iterations,
		params.Parallelism,
		saltEncoded,
		hashEncoded,
	)
}

func decodeArgon2Hash(
	encodedHash string,
) (
	Argon2Params,
	[]byte,
	[]byte,
	error,
) {
	encodedHash = strings.TrimSpace(
		encodedHash,
	)

	parts := strings.Split(
		encodedHash,
		"$",
	)

	// Expected:
	//
	//	$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>
	//
	// Splitting the leading "$" produces an empty first element.
	if len(parts) != 6 {
		return Argon2Params{}, nil, nil, errors.New(
			"invalid argon2 hash format",
		)
	}

	if parts[0] != "" ||
		parts[1] != "argon2id" {
		return Argon2Params{}, nil, nil, errors.New(
			"unsupported password hash algorithm",
		)
	}

	version, err := parseArgonVersion(
		parts[2],
	)
	if err != nil {
		return Argon2Params{}, nil, nil, err
	}

	if version != argon2.Version {
		return Argon2Params{}, nil, nil, errors.New(
			"unsupported argon2 version",
		)
	}

	params, err := parseArgonParams(
		parts[3],
	)
	if err != nil {
		return Argon2Params{}, nil, nil, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(
		parts[4],
	)
	if err != nil {
		return Argon2Params{}, nil, nil, errors.New(
			"invalid argon2 salt encoding",
		)
	}

	hash, err := base64.RawStdEncoding.DecodeString(
		parts[5],
	)
	if err != nil {
		return Argon2Params{}, nil, nil, errors.New(
			"invalid argon2 hash encoding",
		)
	}

	if len(salt) < 16 {
		return Argon2Params{}, nil, nil, errors.New(
			"argon2 salt is too short",
		)
	}

	if len(hash) < 16 {
		return Argon2Params{}, nil, nil, errors.New(
			"argon2 hash is too short",
		)
	}

	params.SaltLength = uint32(len(salt))
	params.KeyLength = uint32(len(hash))

	// Defensive upper bounds prevent a malicious or corrupted stored hash from
	// requesting unreasonable resources during verification.
	if params.Memory > 1024*1024 {
		return Argon2Params{}, nil, nil, errors.New(
			"argon2 memory parameter exceeds allowed maximum",
		)
	}

	if params.Iterations > 20 {
		return Argon2Params{}, nil, nil, errors.New(
			"argon2 iteration parameter exceeds allowed maximum",
		)
	}

	if params.Parallelism > 32 {
		return Argon2Params{}, nil, nil, errors.New(
			"argon2 parallelism parameter exceeds allowed maximum",
		)
	}

	return params, salt, hash, nil
}

func parseArgonVersion(
	value string,
) (int, error) {
	if !strings.HasPrefix(
		value,
		"v=",
	) {
		return 0, errors.New(
			"argon2 version is missing",
		)
	}

	version, err := strconv.Atoi(
		strings.TrimPrefix(
			value,
			"v=",
		),
	)
	if err != nil {
		return 0, errors.New(
			"argon2 version is invalid",
		)
	}

	return version, nil
}

func parseArgonParams(
	value string,
) (Argon2Params, error) {
	var params Argon2Params

	parts := strings.Split(
		value,
		",",
	)

	if len(parts) != 3 {
		return Argon2Params{}, errors.New(
			"invalid argon2 parameter format",
		)
	}

	for _, part := range parts {
		keyValue := strings.SplitN(
			part,
			"=",
			2,
		)

		if len(keyValue) != 2 {
			return Argon2Params{}, errors.New(
				"invalid argon2 parameter",
			)
		}

		key := strings.TrimSpace(
			keyValue[0],
		)

		rawValue := strings.TrimSpace(
			keyValue[1],
		)

		switch key {
		case "m":
			parsed, err := strconv.ParseUint(
				rawValue,
				10,
				32,
			)
			if err != nil || parsed == 0 {
				return Argon2Params{}, errors.New(
					"invalid argon2 memory parameter",
				)
			}

			params.Memory = uint32(parsed)

		case "t":
			parsed, err := strconv.ParseUint(
				rawValue,
				10,
				32,
			)
			if err != nil || parsed == 0 {
				return Argon2Params{}, errors.New(
					"invalid argon2 iteration parameter",
				)
			}

			params.Iterations = uint32(parsed)

		case "p":
			parsed, err := strconv.ParseUint(
				rawValue,
				10,
				8,
			)
			if err != nil || parsed == 0 {
				return Argon2Params{}, errors.New(
					"invalid argon2 parallelism parameter",
				)
			}

			params.Parallelism = uint8(parsed)

		default:
			return Argon2Params{}, errors.New(
				"unknown argon2 parameter",
			)
		}
	}

	if params.Memory == 0 ||
		params.Iterations == 0 ||
		params.Parallelism == 0 {
		return Argon2Params{}, errors.New(
			"incomplete argon2 parameters",
		)
	}

	return params, nil
}

// Compile-time assertion that Argon2Hasher satisfies PasswordHasher.
var _ PasswordHasher = (*Argon2Hasher)(nil)
