package websiteimages

import (
	"context"
	"fmt"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

type Image struct {
	ID        string    `json:"id"`
	Section   string    `json:"section"`
	AltText   string    `json:"alt_text"`
	CreatedAt time.Time `json:"created_at"`
}

type Organization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Repository struct{ db database.Querier }

func NewRepository(db database.Querier) *Repository { return &Repository{db: db} }

func (r *Repository) Organizations(ctx context.Context, userID string) ([]Organization, error) {
	rows, err := r.db.Query(ctx, `
		SELECT o.id, o.name, o.slug FROM organizations o
		WHERE o.status = 'ACTIVE' AND o.deleted_at IS NULL AND o.deactivated_at IS NULL
		AND (
			EXISTS (SELECT 1 FROM organization_memberships om
				JOIN scoped_role_permissions srp ON srp.role_code = om.role
				JOIN permissions perm ON perm.id = srp.permission_id
				WHERE om.organization_id = o.id AND om.user_id = $1 AND perm.code = 'website.images.manage')
			OR EXISTS (SELECT 1 FROM organization_properties op
				JOIN properties p ON p.id = op.property_id
				JOIN property_memberships pm ON pm.property_id = p.id
				JOIN scoped_role_permissions srp ON srp.role_code = pm.role
				JOIN permissions perm ON perm.id = srp.permission_id
				WHERE op.organization_id = o.id AND pm.user_id = $1
				AND p.status = 'ACTIVE' AND p.deleted_at IS NULL AND p.deactivated_at IS NULL
				AND perm.code = 'website.images.manage')
		)
		ORDER BY o.name, o.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list website image organizations: %w", err)
	}
	defer rows.Close()
	items := make([]Organization, 0)
	for rows.Next() {
		var item Organization
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug); err != nil {
			return nil, fmt.Errorf("scan website image organization: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate website image organizations: %w", err)
	}
	return items, nil
}

func (r *Repository) List(ctx context.Context, organization string, bySlug bool, section string, page pagination.Params) ([]Image, bool, error) {
	rows, err := r.db.Query(ctx, `
		SELECT i.id, i.section, i.alt_text, i.created_at
		FROM website_images i JOIN organizations o ON o.id = i.organization_id
		WHERE (($2 AND o.slug = $1) OR (NOT $2 AND o.id = $1))
		  AND o.status = 'ACTIVE' AND o.deleted_at IS NULL AND o.deactivated_at IS NULL
		  AND i.section = $3
		ORDER BY i.created_at, i.id LIMIT $4 OFFSET $5`,
		organization, bySlug, section, page.Limit()+1, page.Offset())
	if err != nil {
		return nil, false, fmt.Errorf("list website images: %w", err)
	}
	defer rows.Close()
	items := make([]Image, 0, page.Limit())
	for rows.Next() {
		var item Image
		if err := rows.Scan(&item.ID, &item.Section, &item.AltText, &item.CreatedAt); err != nil {
			return nil, false, fmt.Errorf("scan website image: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, false, fmt.Errorf("iterate website images: %w", err)
	}
	hasNext := len(items) > page.Limit()
	if hasNext {
		items = items[:page.Limit()]
	}
	return items, hasNext, nil
}

func (r *Repository) Create(ctx context.Context, organizationID, userID, id, section, alt, contentType string, content []byte) (Image, error) {
	var item Image
	err := r.db.QueryRow(ctx, `
		INSERT INTO website_images (id, organization_id, section, alt_text, content_type, content, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, section, alt_text, created_at`,
		id, organizationID, section, alt, contentType, content, userID,
	).Scan(&item.ID, &item.Section, &item.AltText, &item.CreatedAt)
	if err != nil {
		return Image{}, fmt.Errorf("insert website image: %w", err)
	}
	return item, nil
}

func (r *Repository) Content(ctx context.Context, slug, id string) ([]byte, string, error) {
	var content []byte
	var contentType string
	err := r.db.QueryRow(ctx, `
		SELECT i.content, i.content_type FROM website_images i
		JOIN organizations o ON o.id = i.organization_id
		WHERE o.slug = $1 AND i.id = $2 AND o.status = 'ACTIVE'
			AND o.deleted_at IS NULL AND o.deactivated_at IS NULL`, slug, id).Scan(&content, &contentType)
	if err != nil {
		return nil, "", err
	}
	return content, contentType, nil
}

func (r *Repository) Delete(ctx context.Context, organizationID, id string) (bool, error) {
	tag, err := r.db.Exec(ctx, `DELETE FROM website_images WHERE organization_id = $1 AND id = $2`, organizationID, id)
	if err != nil {
		return false, fmt.Errorf("delete website image: %w", err)
	}
	return tag.RowsAffected() != 0, nil
}
