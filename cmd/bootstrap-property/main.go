package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/samorca/gcirh/internal/platform/config"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
)

const bootstrapTimeout = 30 * time.Second

var propertySlugPattern = regexp.MustCompile(
	`^[a-z0-9]+(?:-[a-z0-9]+)*$`,
)
var propertyCurrencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
var propertyCountryPattern = regexp.MustCompile(`^[A-Z]{2}$`)

type bootstrapConfig struct {
	AdminEmail string
	Name       string
	Slug       string
	Timezone   string
	Currency   string
	City       string
	Country    string
}

func main() {
	if err := run(); err != nil {
		slog.Error(
			"property bootstrap failed",
			logging.Error(err),
		)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	bootstrap, err := loadBootstrapConfig()
	if err != nil {
		return err
	}

	logger := logging.Component(
		logging.New(cfg),
		"bootstrap_property",
	)
	logging.SetDefault(logger)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	ctx, cancel := context.WithTimeout(ctx, bootstrapTimeout)
	defer cancel()

	db, err := database.NewPostgres(
		ctx,
		database.PostgresConfig{
			DSN:                   cfg.Database.DSN(),
			MaxConnections:        2,
			MinConnections:        1,
			MaxConnectionLifetime: cfg.Database.ConnMaxLifetime,
			MaxConnectionIdleTime: cfg.Database.ConnMaxIdleTime,
			ApplicationName:       cfg.App.Name + "-bootstrap-property",
		},
	)
	if err != nil {
		return err
	}
	defer db.Close()

	transactions, err := database.NewTransactionManager(db)
	if err != nil {
		return err
	}

	propertyID, err := bootstrapProperty(
		ctx,
		db,
		transactions,
		bootstrap,
	)
	if err != nil {
		return err
	}

	logger.Info(
		"property bootstrap completed",
		slog.String("property_id", propertyID.String()),
	)
	return nil
}

func bootstrapProperty(
	ctx context.Context,
	db database.Querier,
	transactions database.TransactionManager,
	cfg bootstrapConfig,
) (identifiers.ID, error) {
	if db == nil || transactions == nil {
		return "", errors.New("property bootstrap dependencies are not initialized")
	}

	var propertyID identifiers.ID
	err := transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			var userID string
			err := tx.QueryRow(
				ctx,
				`
					SELECT u.id
					FROM users u
					JOIN user_roles ur ON ur.user_id = u.id
					JOIN roles r ON r.id = ur.role_id
					WHERE lower(u.email::text) = lower($1)
					  AND u.status = 'ACTIVE'
					  AND u.deleted_at IS NULL
					  AND lower(r.name) = 'administrator'
					  AND r.system_role = true
					LIMIT 1
				`,
				cfg.AdminEmail,
			).Scan(&userID)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return errors.New(
						"active Administrator account was not found",
					)
				}
				return fmt.Errorf("find bootstrap Administrator: %w", err)
			}

			var (
				existingID       string
				existingName     string
				existingTimezone string
				existingCurrency string
				existingCity     string
				existingCountry  string
				existingStatus   string
				existingDeleted  bool
			)
			err = tx.QueryRow(
				ctx,
				`
					SELECT
						id,
						name,
						timezone,
						currency,
						COALESCE(city, ''),
						COALESCE(country_code, ''),
						status,
						deleted_at IS NOT NULL
					FROM properties
					WHERE slug = $1
				`,
				cfg.Slug,
			).Scan(
				&existingID,
				&existingName,
				&existingTimezone,
				&existingCurrency,
				&existingCity,
				&existingCountry,
				&existingStatus,
				&existingDeleted,
			)

			switch {
			case err == nil:
				if existingName != cfg.Name ||
					existingTimezone != cfg.Timezone ||
					existingCurrency != cfg.Currency ||
					existingCity != cfg.City ||
					existingCountry != cfg.Country ||
					existingStatus != "ACTIVE" ||
					existingDeleted {
					return errors.New(
						"property slug already exists with different settings",
					)
				}
				propertyID, err = identifiers.Parse(existingID)
				if err != nil {
					return fmt.Errorf("parse existing property id: %w", err)
				}

			case errors.Is(err, pgx.ErrNoRows):
				propertyID, err = identifiers.New()
				if err != nil {
					return fmt.Errorf("generate property id: %w", err)
				}
				_, err = tx.Exec(
					ctx,
					`
						INSERT INTO properties (
							id,
							name,
							slug,
							status,
							city,
							country_code,
							timezone,
							currency,
							public_visible
						)
						VALUES ($1, $2, $3, 'ACTIVE', $4, $5, $6, $7, false)
					`,
					propertyID.String(),
					cfg.Name,
					cfg.Slug,
					cfg.City,
					cfg.Country,
					cfg.Timezone,
					cfg.Currency,
				)
				if err != nil {
					return fmt.Errorf("create initial property: %w", err)
				}

			default:
				return fmt.Errorf("find initial property: %w", err)
			}

			_, err = tx.Exec(
				ctx,
				`
					INSERT INTO property_memberships (
						user_id,
						property_id,
						role
					)
					VALUES ($1, $2, 'BRANCH_MANAGER')
					ON CONFLICT (user_id, property_id) DO NOTHING
				`,
				userID,
				propertyID.String(),
			)
			if err != nil {
				return fmt.Errorf("assign Administrator property membership: %w", err)
			}

			_, err = tx.Exec(
				ctx,
				`
					INSERT INTO organization_memberships (
						organization_id,
						user_id,
						role
					)
					SELECT id, $1, 'ORGANIZATION_OWNER'
					FROM organizations
					WHERE slug = 'gold-crown-intl'
					ON CONFLICT (organization_id, user_id)
					DO NOTHING
				`,
				userID,
			)
			if err != nil {
				return fmt.Errorf("assign Administrator organization membership: %w", err)
			}

			_, err = tx.Exec(
				ctx,
				`
					INSERT INTO organization_properties (
						organization_id,
						property_id
					)
					SELECT id, $1
					FROM organizations
					WHERE slug = 'gold-crown-intl'
					ON CONFLICT (property_id) DO NOTHING
				`,
				propertyID.String(),
			)
			if err != nil {
				return fmt.Errorf("assign initial property to organization: %w", err)
			}

			var organizationID string
			err = tx.QueryRow(
				ctx,
				`
					SELECT op.organization_id
					FROM organization_properties op
					WHERE op.property_id = $1
				`,
				propertyID.String(),
			).Scan(&organizationID)
			if err != nil {
				return fmt.Errorf("verify initial property organization: %w", err)
			}
			var expectedOrganizationID string
			err = tx.QueryRow(
				ctx,
				`SELECT id FROM organizations WHERE slug = 'gold-crown-intl'`,
			).Scan(&expectedOrganizationID)
			if err != nil {
				return fmt.Errorf("find default organization: %w", err)
			}
			if organizationID != expectedOrganizationID {
				return errors.New("initial property belongs to a different organization")
			}

			return nil
		},
	)
	if err != nil {
		return "", err
	}

	return propertyID, nil
}

func loadBootstrapConfig() (bootstrapConfig, error) {
	cfg := bootstrapConfig{
		AdminEmail: strings.ToLower(strings.TrimSpace(
			os.Getenv("BOOTSTRAP_ADMIN_EMAIL"),
		)),
		Name: envOrDefault(
			"BOOTSTRAP_PROPERTY_NAME",
			"Gold Crown International Hotel",
		),
		Slug: envOrDefault(
			"BOOTSTRAP_PROPERTY_SLUG",
			"gold-crown-international-hotel",
		),
		Timezone: envOrDefault(
			"BOOTSTRAP_PROPERTY_TIMEZONE",
			"Africa/Johannesburg",
		),
		Currency: envOrDefault(
			"BOOTSTRAP_PROPERTY_CURRENCY",
			"ZAR",
		),
		City: envOrDefault(
			"BOOTSTRAP_PROPERTY_CITY",
			"Johannesburg",
		),
		Country: envOrDefault(
			"BOOTSTRAP_PROPERTY_COUNTRY_CODE",
			"ZA",
		),
	}

	if cfg.AdminEmail == "" {
		return bootstrapConfig{}, errors.New(
			"BOOTSTRAP_ADMIN_EMAIL is required",
		)
	}
	if strings.TrimSpace(cfg.Name) == "" || len(cfg.Name) > 200 {
		return bootstrapConfig{}, errors.New(
			"BOOTSTRAP_PROPERTY_NAME must contain 1 to 200 characters",
		)
	}
	if !propertySlugPattern.MatchString(cfg.Slug) {
		return bootstrapConfig{}, errors.New(
			"BOOTSTRAP_PROPERTY_SLUG must be lowercase words separated by single hyphens",
		)
	}
	if _, err := time.LoadLocation(cfg.Timezone); err != nil {
		return bootstrapConfig{}, fmt.Errorf(
			"BOOTSTRAP_PROPERTY_TIMEZONE is invalid: %w",
			err,
		)
	}
	if !propertyCurrencyPattern.MatchString(cfg.Currency) {
		return bootstrapConfig{}, errors.New(
			"BOOTSTRAP_PROPERTY_CURRENCY must be an uppercase three-letter code",
		)
	}
	if !propertyCountryPattern.MatchString(cfg.Country) {
		return bootstrapConfig{}, errors.New(
			"BOOTSTRAP_PROPERTY_COUNTRY_CODE must be an uppercase two-letter code",
		)
	}

	return cfg, nil
}

func envOrDefault(name, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return value
}
