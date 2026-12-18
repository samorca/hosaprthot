package reservations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
)

type ExpiryProcessor struct {
	repository   Repository
	db           database.Querier
	transactions database.TransactionManager
}

type ExpiryProcessorConfig struct {
	Repository   Repository
	Database     database.Querier
	Transactions database.TransactionManager
}

func NewExpiryProcessor(cfg ExpiryProcessorConfig) (*ExpiryProcessor, error) {
	if cfg.Repository == nil || cfg.Database == nil || cfg.Transactions == nil {
		return nil, errors.New("reservation expiry dependencies must be configured")
	}
	return &ExpiryProcessor{
		repository:   cfg.Repository,
		db:           cfg.Database,
		transactions: cfg.Transactions,
	}, nil
}

func (p *ExpiryProcessor) ExpirePending(
	ctx context.Context,
	expiredAt time.Time,
	limit int,
) (int, error) {
	if p == nil {
		return 0, errors.New("reservation expiry processor is not initialized")
	}
	if limit <= 0 {
		return 0, errors.New("reservation expiry batch size must be positive")
	}
	expiredAt = expiredAt.UTC()
	candidates, err := p.repository.ListExpiredPendingReservations(
		ctx,
		p.db,
		expiredAt,
		limit,
	)
	if err != nil {
		return 0, err
	}

	expiredCount := 0
	for _, candidate := range candidates {
		err := p.transactions.WithinTransaction(ctx, func(tx database.Querier) error {
			reservation, err := p.repository.GetReservationForUpdate(
				ctx,
				tx,
				candidate.PropertyID,
				candidate.ID,
			)
			if err != nil {
				return err
			}
			if !reservation.IsPending() ||
				reservation.HoldExpiresAt == nil ||
				reservation.HoldExpiresAt.After(expiredAt) {
				return nil
			}
			if err := p.repository.LockInventory(
				ctx,
				tx,
				reservation.PropertyID,
				reservation.RoomTypeID,
			); err != nil {
				return err
			}
			reason := "Reservation hold expired before payment confirmation"
			if err := p.repository.CancelReservation(
				ctx,
				tx,
				reservation.PropertyID,
				reservation.ID,
				&reason,
				expiredAt,
			); err != nil {
				return err
			}
			if err := p.repository.DeleteReservationNights(
				ctx,
				tx,
				reservation.PropertyID,
				reservation.ID,
			); err != nil {
				return err
			}
			expiredCount++
			return nil
		})
		if err != nil {
			return expiredCount, fmt.Errorf(
				"expire reservation %s: %w",
				candidate.ID.String(),
				err,
			)
		}
	}
	return expiredCount, nil
}
