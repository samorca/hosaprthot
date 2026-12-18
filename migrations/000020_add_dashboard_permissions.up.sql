BEGIN;

INSERT INTO permissions (
    id,
    code,
    description
)
VALUES
    (
        '10000000000000000000000000000022',
        'notifications.read',
        'View property notifications'
    ),
    (
        '10000000000000000000000000000023',
        'notifications.manage',
        'Create and manage property notifications'
    ),
    (
        '10000000000000000000000000000024',
        'notifications.templates.manage',
        'Manage property notification templates'
    ),
    (
        '10000000000000000000000000000025',
        'notifications.system_templates.manage',
        'Manage system notification templates'
    ),
    (
        '10000000000000000000000000000026',
        'notifications.delivery.manage',
        'Manage notification delivery operations'
    ),
    (
        '10000000000000000000000000000027',
        'reporting.financial.read',
        'View financial reports'
    )
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (
    role_id,
    permission_id
)
SELECT
    '20000000000000000000000000000001',
    p.id
FROM permissions p
WHERE p.code IN (
    'notifications.read',
    'notifications.manage',
    'notifications.templates.manage',
    'notifications.system_templates.manage',
    'notifications.delivery.manage',
    'reporting.financial.read'
)
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (
    role_id,
    permission_id
)
SELECT
    '20000000000000000000000000000002',
    p.id
FROM permissions p
WHERE p.code IN (
    'notifications.read',
    'notifications.manage',
    'notifications.templates.manage',
    'reporting.financial.read'
)
ON CONFLICT DO NOTHING;

COMMIT;
