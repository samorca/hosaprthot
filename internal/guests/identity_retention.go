package guests

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samorca/gcirh/internal/audit"
	"github.com/samorca/gcirh/internal/platform/database"
)

type IdentityRetentionWorker struct {
	repository   IdentityRepository
	db           database.Querier
	transactions database.TransactionManager
	audit        *audit.Service
	clock        func() time.Time
}

type IdentityRetentionWorkerConfig struct {
	Repository   IdentityRepository
	Database     database.Querier
	Transactions database.TransactionManager
	Audit        *audit.Service
	Clock        func() time.Time
}

func NewIdentityRetentionWorker(
	cfg IdentityRetentionWorkerConfig,
) (*IdentityRetentionWorker, error) {
	if cfg.Repository == nil || cfg.Database == nil ||
		cfg.Transactions == nil || cfg.Audit == nil {
		return nil, errors.New("guest identity retention dependencies must be configured")
	}
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	return &IdentityRetentionWorker{
		repository:   cfg.Repository,
		db:           cfg.Database,
		transactions: cfg.Transactions,
		audit:        cfg.Audit,
		clock:        cfg.Clock,
	}, nil
}

func (w *IdentityRetentionWorker) PurgeExpired(
	ctx context.Context,
	limit int,
) (int, error) {
	if w == nil {
		return 0, errors.New("guest identity retention worker is not initialized")
	}
	if limit <= 0 {
		return 0, errors.New("guest identity retention batch size must be positive")
	}
	now := w.clock().UTC()
	candidates, err := w.repository.ListExpiredIdentities(ctx, w.db, now, limit)
	if err != nil {
		return 0, err
	}
	purged := 0
	for _, candidate := range candidates {
		deleted := false
		err := w.transactions.WithinTransaction(ctx, func(tx database.Querier) error {
			removed, err := w.repository.DeleteExpiredIdentity(
				ctx,
				tx,
				candidate.PropertyID,
				candidate.GuestID,
				now,
			)
			if err != nil || !removed {
				return err
			}
			guestID := candidate.GuestID.String()
			message := "Expired guest identity data permanently purged"
			_, err = w.audit.RecordWithQuerier(ctx, tx, audit.RecordInput{
				PropertyID: &candidate.PropertyID,
				Actor:      audit.Actor{Type: audit.ActorTypeSystem},
				Action:     "guest.identity.retention.purge",
				Resource:   audit.Resource{Type: "guest_identity", ID: &guestID},
				Outcome:    audit.OutcomeSucceeded,
				Message:    &message,
				Source:     stringPointer("retention_worker"),
				Metadata:   audit.Data{"retention_policy": "configured_period"},
				OccurredAt: now,
			})
			if err != nil {
				return err
			}
			deleted = true
			return nil
		})
		if err != nil {
			return purged, fmt.Errorf("purge expired guest identity %s: %w", candidate.GuestID.String(), err)
		}
		if deleted {
			purged++
		}
	}
	return purged, nil
}

func stringPointer(value string) *string {
	return &value
}
