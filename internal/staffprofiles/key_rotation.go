package staffprofiles

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samorca/gcirh/internal/audit"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type KeyRotationCandidate struct {
	OrganizationID identifiers.ID
	UserID         identifiers.ID
}

type ProfileCryptoRecord struct {
	OrganizationID      identifiers.ID
	UserID              identifiers.ID
	SensitiveCiphertext []byte
	SensitiveKeyID      *string
	PhotoCiphertext     []byte
	PhotoKeyID          *string
}

type DocumentCryptoRecord struct {
	ID         identifiers.ID
	Ciphertext []byte
	KeyID      string
}

type KeyRotationWorker struct {
	repository   Repository
	db           database.Querier
	transactions database.TransactionManager
	keyring      Keyring
	audit        *audit.Service
	clock        func() time.Time
}

type KeyRotationWorkerConfig struct {
	Repository   Repository
	Database     database.Querier
	Transactions database.TransactionManager
	Keyring      Keyring
	Audit        *audit.Service
	Clock        func() time.Time
}

func NewKeyRotationWorker(cfg KeyRotationWorkerConfig) (*KeyRotationWorker, error) {
	if cfg.Repository == nil || cfg.Database == nil || cfg.Transactions == nil ||
		cfg.Keyring == nil || cfg.Audit == nil {
		return nil, errors.New("staff profile key rotation dependencies must be configured")
	}
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	return &KeyRotationWorker{
		repository:   cfg.Repository,
		db:           cfg.Database,
		transactions: cfg.Transactions,
		keyring:      cfg.Keyring,
		audit:        cfg.Audit,
		clock:        cfg.Clock,
	}, nil
}

func (w *KeyRotationWorker) RotateBatch(ctx context.Context, limit int) (int, error) {
	if w == nil {
		return 0, errors.New("staff profile key rotation worker is not initialized")
	}
	if limit <= 0 {
		return 0, errors.New("staff profile key rotation batch size must be positive")
	}
	candidates, err := w.repository.ListKeyRotationCandidates(
		ctx, w.db, w.keyring.ActiveKeyID(), limit,
	)
	if err != nil {
		return 0, err
	}
	rotated := 0
	for _, candidate := range candidates {
		updated := false
		err := w.transactions.WithinTransaction(ctx, func(tx database.Querier) error {
			profile, err := w.repository.GetProfileCryptoForUpdate(
				ctx, tx, candidate.OrganizationID, candidate.UserID,
			)
			if errors.Is(err, ErrProfileNotFound) {
				return nil
			}
			if err != nil {
				return err
			}
			changed := false
			aad := func(purpose string) []byte {
				return staffAAD(candidate.OrganizationID, candidate.UserID, purpose)
			}
			if profile.SensitiveKeyID != nil && *profile.SensitiveKeyID != w.keyring.ActiveKeyID() {
				plaintext, err := w.keyring.Decrypt(*profile.SensitiveKeyID, profile.SensitiveCiphertext, aad("sensitive"))
				if err != nil {
					return err
				}
				ciphertext, keyID, err := w.keyring.Encrypt(plaintext, aad("sensitive"))
				if err != nil {
					return err
				}
				profile.SensitiveCiphertext = ciphertext
				profile.SensitiveKeyID = &keyID
				changed = true
			}
			if profile.PhotoKeyID != nil && *profile.PhotoKeyID != w.keyring.ActiveKeyID() {
				plaintext, err := w.keyring.Decrypt(*profile.PhotoKeyID, profile.PhotoCiphertext, aad("photo"))
				if err != nil {
					return err
				}
				ciphertext, keyID, err := w.keyring.Encrypt(plaintext, aad("photo"))
				if err != nil {
					return err
				}
				profile.PhotoCiphertext = ciphertext
				profile.PhotoKeyID = &keyID
				changed = true
			}
			documents, err := w.repository.ListDocumentCryptoForUpdate(
				ctx, tx, candidate.OrganizationID, candidate.UserID, w.keyring.ActiveKeyID(),
			)
			if err != nil {
				return err
			}
			for i := range documents {
				plaintext, err := w.keyring.Decrypt(documents[i].KeyID, documents[i].Ciphertext, aad("document"))
				if err != nil {
					return err
				}
				documents[i].Ciphertext, documents[i].KeyID, err = w.keyring.Encrypt(plaintext, aad("document"))
				if err != nil {
					return err
				}
				if err := w.repository.UpdateDocumentCrypto(ctx, tx, &documents[i]); err != nil {
					return err
				}
				changed = true
			}
			if !changed {
				return nil
			}
			if profile.SensitiveKeyID != nil || profile.PhotoKeyID != nil {
				if err := w.repository.UpdateProfileCrypto(ctx, tx, profile); err != nil {
					return err
				}
			}
			now := w.clock().UTC()
			userID := candidate.UserID.String()
			message := "Staff profile ciphertext re-encrypted with active key"
			_, err = w.audit.RecordWithQuerier(ctx, tx, audit.RecordInput{
				Actor:    audit.Actor{Type: audit.ActorTypeSystem},
				Action:   "staff.profile.key_rotation",
				Resource: audit.Resource{Type: "staff_profile", ID: &userID},
				Outcome:  audit.OutcomeSucceeded,
				Message:  &message,
				Source:   staffStringPointer("key_rotation_worker"),
				Metadata: audit.Data{
					"organization_id": candidate.OrganizationID.String(),
					"active_key_id":   w.keyring.ActiveKeyID(),
				},
				OccurredAt: now,
			})
			if err != nil {
				return err
			}
			updated = true
			return nil
		})
		if err != nil {
			return rotated, fmt.Errorf(
				"rotate staff profile key for user %s in organization %s: %w",
				candidate.UserID.String(), candidate.OrganizationID.String(), err,
			)
		}
		if updated {
			rotated++
		}
	}
	return rotated, nil
}

func staffStringPointer(value string) *string {
	return &value
}
