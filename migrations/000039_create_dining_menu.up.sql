BEGIN;

INSERT INTO permissions (id, code, description)
VALUES ('10000000000000000000000000000037', 'dining.menu.manage', 'Manage the property dining menu')
ON CONFLICT (code) DO NOTHING;

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT role_code, p.id
FROM (VALUES ('ORGANIZATION_OWNER'), ('GROUP_ADMIN'), ('BRANCH_MANAGER')) AS roles(role_code)
JOIN permissions p ON p.code = 'dining.menu.manage'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE lower(r.name) = 'administrator' AND p.code = 'dining.menu.manage'
ON CONFLICT DO NOTHING;

CREATE TABLE dining_menu_items (
    id varchar(32) PRIMARY KEY,
    property_id varchar(32) NOT NULL REFERENCES properties(id) ON DELETE RESTRICT,
    name varchar(120) NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 120),
    category varchar(80) NOT NULL CHECK (length(trim(category)) BETWEEN 1 AND 80),
    description varchar(1000) NOT NULL DEFAULT '',
    allergens varchar(500) NOT NULL DEFAULT '',
    currency varchar(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    price_minor bigint NOT NULL CHECK (price_minor BETWEEN 0 AND 9007199254740991),
    available boolean NOT NULL DEFAULT true,
    image_content bytea,
    image_content_type varchar(30),
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((image_content IS NULL AND image_content_type IS NULL)
       OR (image_content IS NOT NULL AND octet_length(image_content) BETWEEN 1 AND 5242880
           AND image_content_type IN ('image/jpeg', 'image/png')))
);

CREATE INDEX dining_menu_items_property_idx
    ON dining_menu_items (property_id, category, name, id)
    WHERE archived_at IS NULL;

COMMIT;
