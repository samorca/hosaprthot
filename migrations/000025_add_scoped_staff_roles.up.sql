BEGIN;

INSERT INTO permissions (id, code, description)
VALUES
    ('10000000000000000000000000000028', 'organization.read', 'View organization details and branches'),
    ('10000000000000000000000000000029', 'organization.manage', 'Manage organization profile and settings'),
    ('1000000000000000000000000000002a', 'organization.members.manage', 'Manage organization staff membership'),
    ('1000000000000000000000000000002b', 'organization.owner.manage', 'Manage organization ownership'),
    ('1000000000000000000000000000002c', 'organization.properties.manage', 'Manage organization branches')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE scoped_roles (
    code        varchar(40) PRIMARY KEY,
    scope       varchar(20) NOT NULL,
    name        varchar(100) NOT NULL,
    description varchar(500) NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT scoped_roles_scope_valid
        CHECK (scope IN ('ORGANIZATION', 'PROPERTY')),
    CONSTRAINT scoped_roles_scope_code_unique
        UNIQUE (scope, code)
);

CREATE TABLE scoped_role_permissions (
    role_code     varchar(40) NOT NULL,
    permission_id varchar(32) NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (role_code, permission_id),
    CONSTRAINT scoped_role_permissions_role_fk
        FOREIGN KEY (role_code)
        REFERENCES scoped_roles (code)
        ON DELETE CASCADE,
    CONSTRAINT scoped_role_permissions_permission_fk
        FOREIGN KEY (permission_id)
        REFERENCES permissions (id)
        ON DELETE CASCADE
);

INSERT INTO scoped_roles (code, scope, name, description)
VALUES
    ('ORGANIZATION_OWNER', 'ORGANIZATION', 'Organization Owner', 'Full administrative control of this hotel group.'),
    ('GROUP_ADMIN', 'ORGANIZATION', 'Group Administrator', 'Manage group operations, staff, properties, and brands.'),
    ('REGIONAL_MANAGER', 'ORGANIZATION', 'Regional Manager', 'Operational oversight across assigned organization properties.'),
    ('FINANCE_MANAGER', 'ORGANIZATION', 'Finance Manager', 'Financial reporting and billing access across organization properties.'),
    ('OPERATIONS_MANAGER', 'ORGANIZATION', 'Operations Manager', 'Operational oversight across organization properties.'),
    ('REPORTING_ANALYST', 'ORGANIZATION', 'Reporting Analyst', 'Read-only operational reporting across organization properties.'),
    ('BRANCH_MANAGER', 'PROPERTY', 'Branch Manager', 'Manage all operational functions at an assigned branch.'),
    ('RECEPTION_SUPERVISOR', 'PROPERTY', 'Reception Supervisor', 'Supervise reception and front-desk operations at an assigned branch.'),
    ('RECEPTIONIST', 'PROPERTY', 'Receptionist', 'Manage permitted guest, reservation, and check-in tasks at an assigned branch.'),
    ('HOUSEKEEPING_SUPERVISOR', 'PROPERTY', 'Housekeeping Supervisor', 'Supervise housekeeping work at an assigned branch.'),
    ('HOUSEKEEPER', 'PROPERTY', 'Housekeeper', 'Perform assigned housekeeping work at a branch.'),
    ('MAINTENANCE_SUPERVISOR', 'PROPERTY', 'Maintenance Supervisor', 'Supervise maintenance operations at an assigned branch.'),
    ('MAINTENANCE_STAFF', 'PROPERTY', 'Maintenance Staff', 'Perform permitted maintenance operations at an assigned branch.'),
    ('PROPERTY_STAFF', 'PROPERTY', 'Property Staff', 'Limited property and room visibility until a branch role is assigned.');

ALTER TABLE organization_memberships
    DROP CONSTRAINT organization_memberships_role_valid;

UPDATE organization_memberships
SET role = CASE role
    WHEN 'OWNER' THEN 'ORGANIZATION_OWNER'
    WHEN 'ADMIN' THEN 'GROUP_ADMIN'
    WHEN 'MANAGER' THEN 'REGIONAL_MANAGER'
    WHEN 'ANALYST' THEN 'REPORTING_ANALYST'
    ELSE role
END;

ALTER TABLE organization_memberships
    ADD CONSTRAINT organization_memberships_role_fk
        FOREIGN KEY (role) REFERENCES scoped_roles (code),
    ADD CONSTRAINT organization_memberships_role_scope_check
        CHECK (role IN (
            'ORGANIZATION_OWNER', 'GROUP_ADMIN', 'REGIONAL_MANAGER',
            'FINANCE_MANAGER', 'OPERATIONS_MANAGER', 'REPORTING_ANALYST'
        ));

ALTER TABLE property_memberships
    ADD COLUMN role varchar(40);

UPDATE property_memberships pm
SET role = CASE
    WHEN EXISTS (
        SELECT 1
        FROM user_roles ur
        JOIN roles r ON r.id = ur.role_id
        WHERE ur.user_id = pm.user_id
            AND lower(r.name) = 'hotel manager'
    ) THEN 'BRANCH_MANAGER'
    WHEN EXISTS (
        SELECT 1
        FROM user_roles ur
        JOIN roles r ON r.id = ur.role_id
        WHERE ur.user_id = pm.user_id
            AND lower(r.name) = 'receptionist'
    ) THEN 'RECEPTIONIST'
    WHEN EXISTS (
        SELECT 1
        FROM user_roles ur
        JOIN roles r ON r.id = ur.role_id
        WHERE ur.user_id = pm.user_id
            AND lower(r.name) = 'housekeeping'
    ) THEN 'HOUSEKEEPER'
    WHEN EXISTS (
        SELECT 1
        FROM user_roles ur
        JOIN roles r ON r.id = ur.role_id
        WHERE ur.user_id = pm.user_id
            AND lower(r.name) = 'maintenance'
    ) THEN 'MAINTENANCE_STAFF'
    ELSE 'PROPERTY_STAFF'
END;

ALTER TABLE property_memberships
    ALTER COLUMN role SET NOT NULL,
    ADD CONSTRAINT property_memberships_role_fk
        FOREIGN KEY (role) REFERENCES scoped_roles (code),
    ADD CONSTRAINT property_memberships_role_scope_check
        CHECK (role IN (
            'BRANCH_MANAGER', 'RECEPTION_SUPERVISOR', 'RECEPTIONIST',
            'HOUSEKEEPING_SUPERVISOR', 'HOUSEKEEPER',
            'MAINTENANCE_SUPERVISOR', 'MAINTENANCE_STAFF', 'PROPERTY_STAFF'
        ));

CREATE INDEX property_memberships_role_idx
    ON property_memberships (property_id, role, user_id);

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT role_code, p.id
FROM (
    VALUES
        ('ORGANIZATION_OWNER', 'organization.read'),
        ('ORGANIZATION_OWNER', 'organization.manage'),
        ('ORGANIZATION_OWNER', 'organization.members.manage'),
        ('ORGANIZATION_OWNER', 'organization.owner.manage'),
        ('ORGANIZATION_OWNER', 'organization.properties.manage'),
        ('ORGANIZATION_OWNER', 'property.read'),
        ('ORGANIZATION_OWNER', 'property.manage'),
        ('ORGANIZATION_OWNER', 'room.read'),
        ('ORGANIZATION_OWNER', 'room.manage'),
        ('ORGANIZATION_OWNER', 'room.status.update'),
        ('ORGANIZATION_OWNER', 'rate.read'),
        ('ORGANIZATION_OWNER', 'rate.manage'),
        ('ORGANIZATION_OWNER', 'availability.read'),
        ('ORGANIZATION_OWNER', 'availability.manage'),
        ('ORGANIZATION_OWNER', 'reservation.read'),
        ('ORGANIZATION_OWNER', 'reservation.create'),
        ('ORGANIZATION_OWNER', 'reservation.update'),
        ('ORGANIZATION_OWNER', 'reservation.cancel'),
        ('ORGANIZATION_OWNER', 'guest.read'),
        ('ORGANIZATION_OWNER', 'guest.update'),
        ('ORGANIZATION_OWNER', 'stay.check_in'),
        ('ORGANIZATION_OWNER', 'stay.check_out'),
        ('ORGANIZATION_OWNER', 'payment.read'),
        ('ORGANIZATION_OWNER', 'payment.record'),
        ('ORGANIZATION_OWNER', 'payment.refund'),
        ('ORGANIZATION_OWNER', 'invoice.read'),
        ('ORGANIZATION_OWNER', 'invoice.issue'),
        ('ORGANIZATION_OWNER', 'housekeeping.read'),
        ('ORGANIZATION_OWNER', 'housekeeping.update'),
        ('ORGANIZATION_OWNER', 'maintenance.read'),
        ('ORGANIZATION_OWNER', 'maintenance.manage'),
        ('ORGANIZATION_OWNER', 'report.read'),
        ('ORGANIZATION_OWNER', 'reporting.financial.read'),
        ('GROUP_ADMIN', 'organization.read'),
        ('GROUP_ADMIN', 'organization.manage'),
        ('GROUP_ADMIN', 'organization.members.manage'),
        ('GROUP_ADMIN', 'organization.properties.manage'),
        ('GROUP_ADMIN', 'property.read'),
        ('GROUP_ADMIN', 'property.manage'),
        ('GROUP_ADMIN', 'room.read'),
        ('GROUP_ADMIN', 'room.manage'),
        ('GROUP_ADMIN', 'room.status.update'),
        ('GROUP_ADMIN', 'rate.read'),
        ('GROUP_ADMIN', 'rate.manage'),
        ('GROUP_ADMIN', 'availability.read'),
        ('GROUP_ADMIN', 'availability.manage'),
        ('GROUP_ADMIN', 'reservation.read'),
        ('GROUP_ADMIN', 'reservation.create'),
        ('GROUP_ADMIN', 'reservation.update'),
        ('GROUP_ADMIN', 'reservation.cancel'),
        ('GROUP_ADMIN', 'guest.read'),
        ('GROUP_ADMIN', 'guest.update'),
        ('GROUP_ADMIN', 'stay.check_in'),
        ('GROUP_ADMIN', 'stay.check_out'),
        ('GROUP_ADMIN', 'payment.read'),
        ('GROUP_ADMIN', 'payment.record'),
        ('GROUP_ADMIN', 'payment.refund'),
        ('GROUP_ADMIN', 'invoice.read'),
        ('GROUP_ADMIN', 'invoice.issue'),
        ('GROUP_ADMIN', 'housekeeping.read'),
        ('GROUP_ADMIN', 'housekeeping.update'),
        ('GROUP_ADMIN', 'maintenance.read'),
        ('GROUP_ADMIN', 'maintenance.manage'),
        ('GROUP_ADMIN', 'report.read'),
        ('GROUP_ADMIN', 'reporting.financial.read'),
        ('REGIONAL_MANAGER', 'organization.read'),
        ('REGIONAL_MANAGER', 'report.read'),
        ('FINANCE_MANAGER', 'organization.read'),
        ('FINANCE_MANAGER', 'property.read'),
        ('FINANCE_MANAGER', 'invoice.read'),
        ('FINANCE_MANAGER', 'invoice.issue'),
        ('FINANCE_MANAGER', 'payment.read'),
        ('FINANCE_MANAGER', 'payment.record'),
        ('FINANCE_MANAGER', 'report.read'),
        ('FINANCE_MANAGER', 'reporting.financial.read'),
        ('OPERATIONS_MANAGER', 'organization.read'),
        ('OPERATIONS_MANAGER', 'report.read'),
        ('REPORTING_ANALYST', 'organization.read'),
        ('REPORTING_ANALYST', 'property.read'),
        ('REPORTING_ANALYST', 'report.read'),

        ('BRANCH_MANAGER', 'property.read'),
        ('BRANCH_MANAGER', 'property.manage'),
        ('BRANCH_MANAGER', 'room.read'),
        ('BRANCH_MANAGER', 'room.manage'),
        ('BRANCH_MANAGER', 'room.status.update'),
        ('BRANCH_MANAGER', 'rate.read'),
        ('BRANCH_MANAGER', 'rate.manage'),
        ('BRANCH_MANAGER', 'availability.read'),
        ('BRANCH_MANAGER', 'availability.manage'),
        ('BRANCH_MANAGER', 'reservation.read'),
        ('BRANCH_MANAGER', 'reservation.create'),
        ('BRANCH_MANAGER', 'reservation.update'),
        ('BRANCH_MANAGER', 'reservation.cancel'),
        ('BRANCH_MANAGER', 'guest.read'),
        ('BRANCH_MANAGER', 'guest.update'),
        ('BRANCH_MANAGER', 'stay.check_in'),
        ('BRANCH_MANAGER', 'stay.check_out'),
        ('BRANCH_MANAGER', 'payment.read'),
        ('BRANCH_MANAGER', 'payment.record'),
        ('BRANCH_MANAGER', 'invoice.read'),
        ('BRANCH_MANAGER', 'invoice.issue'),
        ('BRANCH_MANAGER', 'housekeeping.read'),
        ('BRANCH_MANAGER', 'housekeeping.update'),
        ('BRANCH_MANAGER', 'maintenance.read'),
        ('BRANCH_MANAGER', 'maintenance.manage'),
        ('BRANCH_MANAGER', 'report.read'),

        ('RECEPTION_SUPERVISOR', 'property.read'),
        ('RECEPTION_SUPERVISOR', 'room.read'),
        ('RECEPTION_SUPERVISOR', 'room.status.update'),
        ('RECEPTION_SUPERVISOR', 'rate.read'),
        ('RECEPTION_SUPERVISOR', 'availability.read'),
        ('RECEPTION_SUPERVISOR', 'reservation.read'),
        ('RECEPTION_SUPERVISOR', 'reservation.create'),
        ('RECEPTION_SUPERVISOR', 'reservation.update'),
        ('RECEPTION_SUPERVISOR', 'reservation.cancel'),
        ('RECEPTION_SUPERVISOR', 'guest.read'),
        ('RECEPTION_SUPERVISOR', 'guest.update'),
        ('RECEPTION_SUPERVISOR', 'stay.check_in'),
        ('RECEPTION_SUPERVISOR', 'stay.check_out'),
        ('RECEPTION_SUPERVISOR', 'payment.read'),
        ('RECEPTION_SUPERVISOR', 'payment.record'),
        ('RECEPTION_SUPERVISOR', 'invoice.read'),
        ('RECEPTION_SUPERVISOR', 'invoice.issue'),
        ('RECEPTION_SUPERVISOR', 'housekeeping.read'),
        ('RECEPTION_SUPERVISOR', 'maintenance.read'),
        ('RECEPTIONIST', 'property.read'),
        ('RECEPTIONIST', 'room.read'),
        ('RECEPTIONIST', 'room.status.update'),
        ('RECEPTIONIST', 'rate.read'),
        ('RECEPTIONIST', 'availability.read'),
        ('RECEPTIONIST', 'reservation.read'),
        ('RECEPTIONIST', 'reservation.create'),
        ('RECEPTIONIST', 'reservation.update'),
        ('RECEPTIONIST', 'guest.read'),
        ('RECEPTIONIST', 'guest.update'),
        ('RECEPTIONIST', 'stay.check_in'),
        ('RECEPTIONIST', 'stay.check_out'),
        ('RECEPTIONIST', 'payment.read'),
        ('RECEPTIONIST', 'payment.record'),
        ('RECEPTIONIST', 'invoice.read'),
        ('RECEPTIONIST', 'invoice.issue'),
        ('RECEPTIONIST', 'housekeeping.read'),
        ('RECEPTIONIST', 'maintenance.read'),

        ('HOUSEKEEPING_SUPERVISOR', 'property.read'),
        ('HOUSEKEEPING_SUPERVISOR', 'room.read'),
        ('HOUSEKEEPING_SUPERVISOR', 'housekeeping.read'),
        ('HOUSEKEEPING_SUPERVISOR', 'housekeeping.update'),
        ('HOUSEKEEPING_SUPERVISOR', 'maintenance.read'),
        ('HOUSEKEEPER', 'property.read'),
        ('HOUSEKEEPER', 'room.read'),
        ('HOUSEKEEPER', 'housekeeping.read'),
        ('HOUSEKEEPER', 'housekeeping.update'),
        ('MAINTENANCE_SUPERVISOR', 'property.read'),
        ('MAINTENANCE_SUPERVISOR', 'room.read'),
        ('MAINTENANCE_SUPERVISOR', 'room.status.update'),
        ('MAINTENANCE_SUPERVISOR', 'maintenance.read'),
        ('MAINTENANCE_SUPERVISOR', 'maintenance.manage'),
        ('MAINTENANCE_STAFF', 'property.read'),
        ('MAINTENANCE_STAFF', 'room.read'),
        ('MAINTENANCE_STAFF', 'maintenance.read'),
        ('MAINTENANCE_STAFF', 'maintenance.manage'),
        ('PROPERTY_STAFF', 'property.read'),
        ('PROPERTY_STAFF', 'room.read'),

        ('REGIONAL_MANAGER', 'property.read'),
        ('REGIONAL_MANAGER', 'room.read'),
        ('REGIONAL_MANAGER', 'room.manage'),
        ('REGIONAL_MANAGER', 'room.status.update'),
        ('REGIONAL_MANAGER', 'rate.read'),
        ('REGIONAL_MANAGER', 'rate.manage'),
        ('REGIONAL_MANAGER', 'availability.read'),
        ('REGIONAL_MANAGER', 'availability.manage'),
        ('REGIONAL_MANAGER', 'reservation.read'),
        ('REGIONAL_MANAGER', 'reservation.create'),
        ('REGIONAL_MANAGER', 'reservation.update'),
        ('REGIONAL_MANAGER', 'reservation.cancel'),
        ('REGIONAL_MANAGER', 'guest.read'),
        ('REGIONAL_MANAGER', 'guest.update'),
        ('REGIONAL_MANAGER', 'stay.check_in'),
        ('REGIONAL_MANAGER', 'stay.check_out'),
        ('REGIONAL_MANAGER', 'housekeeping.read'),
        ('REGIONAL_MANAGER', 'housekeeping.update'),
        ('REGIONAL_MANAGER', 'maintenance.read'),
        ('REGIONAL_MANAGER', 'maintenance.manage'),
        ('OPERATIONS_MANAGER', 'property.read'),
        ('OPERATIONS_MANAGER', 'room.read'),
        ('OPERATIONS_MANAGER', 'room.manage'),
        ('OPERATIONS_MANAGER', 'room.status.update'),
        ('OPERATIONS_MANAGER', 'rate.read'),
        ('OPERATIONS_MANAGER', 'rate.manage'),
        ('OPERATIONS_MANAGER', 'availability.read'),
        ('OPERATIONS_MANAGER', 'availability.manage'),
        ('OPERATIONS_MANAGER', 'reservation.read'),
        ('OPERATIONS_MANAGER', 'reservation.create'),
        ('OPERATIONS_MANAGER', 'reservation.update'),
        ('OPERATIONS_MANAGER', 'reservation.cancel'),
        ('OPERATIONS_MANAGER', 'guest.read'),
        ('OPERATIONS_MANAGER', 'guest.update'),
        ('OPERATIONS_MANAGER', 'stay.check_in'),
        ('OPERATIONS_MANAGER', 'stay.check_out'),
        ('OPERATIONS_MANAGER', 'housekeeping.read'),
        ('OPERATIONS_MANAGER', 'housekeeping.update'),
        ('OPERATIONS_MANAGER', 'maintenance.read'),
        ('OPERATIONS_MANAGER', 'maintenance.manage')
) AS grants(role_code, permission_code)
JOIN permissions p ON p.code = grants.permission_code
ON CONFLICT DO NOTHING;

COMMIT;
