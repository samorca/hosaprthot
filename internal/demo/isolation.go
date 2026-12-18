package demo

import (
	"context"
	"fmt"

	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

var ErrExternalServiceDisabled = apperrors.PreconditionFailed("external payments and email delivery are disabled for the demo property")

// RequireExternalServicesAllowed fails closed when the demo marker cannot be checked.
func RequireExternalServicesAllowed(ctx context.Context, db database.Querier, propertyID identifiers.ID) error {
	isDemo, err := IsShowcase(ctx, db, propertyID)
	if err != nil {
		return err
	}
	if isDemo {
		return ErrExternalServiceDisabled
	}
	return nil
}

func IsShowcase(ctx context.Context, db database.Querier, propertyID identifiers.ID) (bool, error) {
	var isDemo bool
	err := db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM demo_seed_runs WHERE property_id = $1 AND seed_key = $2
		)
	`, propertyID.String(), showcaseSeedKey).Scan(&isDemo)
	if err != nil {
		return false, fmt.Errorf("check demo property isolation: %w", err)
	}
	return isDemo, nil
}
