BEGIN;

DELETE FROM role_permissions rp
USING permissions p
WHERE rp.permission_id = p.id
  AND p.code IN (
      'notifications.read',
      'notifications.manage',
      'notifications.templates.manage',
      'notifications.system_templates.manage',
      'notifications.delivery.manage',
      'reporting.financial.read'
  );

DELETE FROM permissions
WHERE code IN (
    'notifications.read',
    'notifications.manage',
    'notifications.templates.manage',
    'notifications.system_templates.manage',
    'notifications.delivery.manage',
    'reporting.financial.read'
);

COMMIT;
