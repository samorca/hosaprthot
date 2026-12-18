BEGIN;

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT 'RECEPTIONIST', id FROM permissions
WHERE code IN ('payment.read', 'payment.record', 'invoice.read', 'invoice.issue')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM roles CROSS JOIN permissions
WHERE lower(roles.name) = 'receptionist'
  AND permissions.code IN ('payment.read', 'payment.record', 'invoice.read', 'invoice.issue')
ON CONFLICT DO NOTHING;

COMMIT;
