package guests

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samorca/gcirh/internal/audit"
	"github.com/samorca/gcirh/internal/platform/database"
)

type IdentityKeyRotationWorker struct {
	repository   IdentityRepository
	db           database.Querier
	transactions database.TransactionManager
	keyring      *IdentityKeyring
	audit        *audit.Service
	clock        func() time.Time
}

type IdentityKeyRotationWorkerConfig struct {
	Repository   IdentityRepository
	Database     database.Querier
	Transactions database.TransactionManager
	Keyring      *IdentityKeyring
	Audit        *audit.Service
	Clock        func() time.Time
}

func NewIdentityKeyRotationWorker(cfg IdentityKeyRotationWorkerConfig) (*IdentityKeyRotationWorker, error) {
	if cfg.Repository == nil || cfg.Database == nil || cfg.Transactions == nil ||
		cfg.Keyring == nil || cfg.Audit == nil {
		return nil, errors.New("guest identity key rotation dependencies must be configured")
	}
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	return &IdentityKeyRotationWorker{
		repository:   cfg.Repository,
		db:           cfg.Database,
		transactions: cfg.Transactions,
		keyring:      cfg.Keyring,
		audit:        cfg.Audit,
		clock:        cfg.Clock,
	}, nil
}

func (w *IdentityKeyRotationWorker) RotateBatch(ctx context.Context, limit int) (int, error) {
	if w == nil {
		return 0, errors.New("guest identity key rotation worker is not initialized")
	}
	if limit <= 0 {
		return 0, errors.New("guest identity key rotation batch size must be positive")
	}
	candidates, err := w.repository.ListIdentityRecordsForKeyRotation(
		ctx, w.db, w.keyring.ActiveKeyID(), limit,
	)
	if err != nil {
		return 0, err
	}
	rotated := 0
	for _, candidate := range candidates {
		updated := false
		err := w.transactions.WithinTransaction(ctx, func(tx database.Querier) error {
			record, err := w.repository.GetIdentityForUpdate(ctx, tx, candidate.PropertyID, candidate.GuestID)
			if errors.Is(err, ErrIdentityNotFound) {
				return nil
			}
			if err != nil {
				return err
			}
			identity, err := w.keyring.Decrypt(
				record.IdentityKeyID,
				record.IdentityCiphertext,
				identityAAD(record.PropertyID, record.GuestID, "identity"),
			)
			if err != nil {
				return err
			}
			record.IdentityCiphertext, record.IdentityKeyID, err = w.keyring.Encrypt(
				identity, identityAAD(record.PropertyID, record.GuestID, "identity"),
			)
			if err != nil {
				return err
			}
			if record.DocumentKeyID != nil {
				document, err := w.keyring.Decrypt(
					*record.DocumentKeyID,
					record.DocumentCiphertext,
					identityAAD(record.PropertyID, record.GuestID, "document"),
				)
				if err != nil {
					return err
				}
				keyID := ""
				record.DocumentCiphertext, keyID, err = w.keyring.Encrypt(
					document, identityAAD(record.PropertyID, record.GuestID, "document"),
				)
				if err != nil {
					return err
				}
				record.DocumentKeyID = &keyID
			}
			record.UpdatedAt = w.clock().UTC()
			if err := w.repository.UpdateIdentityEncryption(ctx, tx, record); err != nil {
				return err
			}
			guestID := record.GuestID.String()
			message := "Guest identity ciphertext re-encrypted with active key"
			_, err = w.audit.RecordWithQuerier(ctx, tx, audit.RecordInput{
				PropertyID: &record.PropertyID,
				Actor:      audit.Actor{Type: audit.ActorTypeSystem},
				Action:     "guest.identity.key_rotation",
				Resource:   audit.Resource{Type: "guest_identity", ID: &guestID},
				Outcome:    audit.OutcomeSucceeded,
				Message:    &message,
				Source:     stringPointer("key_rotation_worker"),
				Metadata:   audit.Data{"active_key_id": w.keyring.ActiveKeyID()},
				OccurredAt: record.UpdatedAt,
			})
			if err != nil {
				return err
			}
			updated = true
			return nil
		})
		if err != nil {
			return rotated, fmt.Errorf("rotate guest identity key for guest %s: %w", candidate.GuestID.String(), err)
		}
		if updated {
			rotated++
		}
	}
	return rotated, nil
}
