package properties

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/samorca/gcirh/internal/configuration"
	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type PropertyConfiguration struct {
	PropertyID     string                 `json:"property_id"`
	OrganizationID string                 `json:"organization_id,omitempty"`
	BrandID        string                 `json:"brand_id,omitempty"`
	Overrides      configuration.Settings `json:"overrides"`
	Effective      configuration.Settings `json:"effective"`
	Sources        map[string]string      `json:"sources"`
}

func (s *Service) GetConfiguration(
	ctx context.Context,
	propertyID identifiers.ID,
) (PropertyConfiguration, error) {
	if err := s.ensureReady(); err != nil {
		return PropertyConfiguration{}, err
	}
	if propertyID.IsZero() {
		return PropertyConfiguration{}, ErrNotFound(propertyID)
	}
	var organizationJSON, brandJSON, overridesJSON []byte
	var organizationID, brandID string
	err := s.db.QueryRow(
		ctx,
		`
			SELECT
				COALESCE(o.configuration, '{}'::jsonb),
				COALESCE(b.configuration, '{}'::jsonb),
				p.configuration_overrides,
				COALESCE(op.organization_id, ''),
				COALESCE(b.id, '')
			FROM properties p
			LEFT JOIN organization_properties op ON op.property_id = p.id
			LEFT JOIN organizations o
				ON o.id = op.organization_id
				AND o.deleted_at IS NULL
			LEFT JOIN brand_properties bp
				ON bp.property_id = p.id
				AND bp.organization_id = op.organization_id
			LEFT JOIN brands b
				ON b.id = bp.brand_id
				AND b.organization_id = op.organization_id
				AND b.deleted_at IS NULL
			WHERE p.id = $1
				AND p.deleted_at IS NULL
		`,
		propertyID.String(),
	).Scan(
		&organizationJSON,
		&brandJSON,
		&overridesJSON,
		&organizationID,
		&brandID,
	)
	if err != nil {
		if database.IsNoRows(err) {
			return PropertyConfiguration{}, ErrNotFound(propertyID)
		}
		return PropertyConfiguration{}, ErrPersistence(
			"properties.configuration.get",
			err,
		)
	}
	var organizationSettings, brandSettings, overrides configuration.Settings
	if err := json.Unmarshal(organizationJSON, &organizationSettings); err != nil {
		return PropertyConfiguration{}, ErrPersistence(
			"properties.configuration.decode_organization",
			err,
		)
	}
	if err := json.Unmarshal(brandJSON, &brandSettings); err != nil {
		return PropertyConfiguration{}, ErrPersistence(
			"properties.configuration.decode_brand",
			err,
		)
	}
	if err := json.Unmarshal(overridesJSON, &overrides); err != nil {
		return PropertyConfiguration{}, ErrPersistence(
			"properties.configuration.decode_overrides",
			err,
		)
	}
	resolved := configuration.Resolve(
		organizationSettings,
		brandSettings,
		overrides,
	)
	return PropertyConfiguration{
		PropertyID:     propertyID.String(),
		OrganizationID: organizationID,
		BrandID:        brandID,
		Overrides:      overrides,
		Effective:      resolved.Settings,
		Sources:        resolved.Sources,
	}, nil
}

func (s *Service) UpdateConfigurationOverrides(
	ctx context.Context,
	propertyID identifiers.ID,
	overrides configuration.Settings,
) (PropertyConfiguration, error) {
	if err := s.ensureReady(); err != nil {
		return PropertyConfiguration{}, err
	}
	if propertyID.IsZero() {
		return PropertyConfiguration{}, ErrNotFound(propertyID)
	}
	overrides = configuration.Normalize(overrides)
	if err := configuration.Validate(overrides); err != nil {
		return PropertyConfiguration{}, apperrors.ValidationFailed(
			"property configuration is invalid",
			map[string]any{"configuration": err.Error()},
		)
	}
	encoded, err := json.Marshal(overrides)
	if err != nil {
		return PropertyConfiguration{}, apperrors.Internal(err).
			WithOperation("properties.configuration.encode")
	}
	tag, err := s.db.Exec(
		ctx,
		`
			UPDATE properties
			SET configuration_overrides = $2::jsonb,
				updated_at = $3
			WHERE id = $1
				AND deleted_at IS NULL
		`,
		propertyID.String(),
		string(encoded),
		s.now().UTC(),
	)
	if err != nil {
		return PropertyConfiguration{}, ErrPersistence(
			"properties.configuration.update",
			err,
		)
	}
	if tag.RowsAffected() == 0 {
		return PropertyConfiguration{}, ErrNotFound(propertyID)
	}
	result, err := s.GetConfiguration(ctx, propertyID)
	if err != nil {
		return PropertyConfiguration{}, fmt.Errorf("read updated property configuration: %w", err)
	}
	return result, nil
}
