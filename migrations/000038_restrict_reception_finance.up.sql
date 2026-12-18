BEGIN;

DELETE FROM scoped_role_permissions
WHERE role_code = 'RECEPTIONIST'
  AND permission_id IN (
      SELECT id FROM permissions
      WHERE code LIKE 'payment.%'
         OR code LIKE 'invoice.%'
         OR code = 'reporting.financial.read'
  );

DELETE FROM role_permissions
WHERE role_id IN (
    SELECT id FROM roles WHERE lower(name) = 'receptionist'
)
  AND permission_id IN (
      SELECT id FROM permissions
      WHERE code LIKE 'payment.%'
         OR code LIKE 'invoice.%'
         OR code = 'reporting.financial.read'
  );

COMMIT;
