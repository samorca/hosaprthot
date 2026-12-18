BEGIN;

INSERT INTO permissions (id, code, description)
VALUES ('10000000000000000000000000000034', 'website.images.manage', 'Manage shared homepage photos')
ON CONFLICT (code) DO NOTHING;

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT role_code, p.id
FROM (VALUES ('ORGANIZATION_OWNER'), ('GROUP_ADMIN'), ('BRANCH_MANAGER')) AS roles(role_code)
JOIN permissions p ON p.code = 'website.images.manage'
ON CONFLICT DO NOTHING;

CREATE TABLE website_images (
    id varchar(32) PRIMARY KEY,
    organization_id varchar(32) NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    section varchar(20) NOT NULL CHECK (section IN ('hero', 'rooms', 'dining', 'events', 'spa')),
    alt_text varchar(250) NOT NULL CHECK (length(trim(alt_text)) BETWEEN 1 AND 250),
    content_type varchar(30) NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png')),
    content bytea NOT NULL CHECK (octet_length(content) BETWEEN 1 AND 5242880),
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by varchar(32) NOT NULL REFERENCES users (id) ON DELETE RESTRICT
);

CREATE INDEX website_images_section_idx ON website_images (organization_id, section, created_at, id);

COMMIT;
