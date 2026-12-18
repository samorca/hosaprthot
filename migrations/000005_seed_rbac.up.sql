BEGIN;

-- --------------------------------------------------------------------------
-- Initial GCIRH permission vocabulary
-- --------------------------------------------------------------------------
--
-- Permission codes are deliberately capability-oriented rather than
-- endpoint-oriented.
--
-- The permission vocabulary can evolve as hotel business domains are
-- implemented.

INSERT INTO permissions (
    id,
    code,
    description
)
VALUES
    -- Staff / identity administration
    (
        '10000000000000000000000000000001',
        'staff.read',
        'View staff user accounts'
    ),
    (
        '10000000000000000000000000000002',
        'staff.manage',
        'Create and administer staff user accounts'
    ),
    (
        '10000000000000000000000000000003',
        'session.manage',
        'View and revoke authentication sessions administratively'
    ),

    -- Property
    (
        '10000000000000000000000000000004',
        'property.read',
        'View hotel property configuration'
    ),
    (
        '10000000000000000000000000000005',
        'property.manage',
        'Manage hotel property configuration'
    ),

    -- Rooms
    (
        '10000000000000000000000000000006',
        'room.read',
        'View rooms and room information'
    ),
    (
        '10000000000000000000000000000007',
        'room.manage',
        'Manage rooms and room types'
    ),
    (
        '10000000000000000000000000000008',
        'room.status.update',
        'Update operational room status'
    ),

    -- Pricing
    (
        '10000000000000000000000000000009',
        'rate.read',
        'View hotel rates and rate plans'
    ),
    (
        '1000000000000000000000000000000a',
        'rate.manage',
        'Manage hotel rates and rate plans'
    ),

    -- Availability
    (
        '1000000000000000000000000000000b',
        'availability.read',
        'View hotel room availability'
    ),
    (
        '1000000000000000000000000000000c',
        'availability.manage',
        'Manage availability restrictions and inventory blocks'
    ),

    -- Reservations
    (
        '1000000000000000000000000000000d',
        'reservation.read',
        'View reservations'
    ),
    (
        '1000000000000000000000000000000e',
        'reservation.create',
        'Create reservations'
    ),
    (
        '1000000000000000000000000000000f',
        'reservation.update',
        'Modify reservations'
    ),
    (
        '10000000000000000000000000000010',
        'reservation.cancel',
        'Cancel eligible reservations'
    ),

    -- Guests
    (
        '10000000000000000000000000000011',
        'guest.read',
        'View guest profiles'
    ),
    (
        '10000000000000000000000000000012',
        'guest.update',
        'Create and update guest profiles'
    ),

    -- Stay operations
    (
        '10000000000000000000000000000013',
        'stay.check_in',
        'Check guests into the hotel'
    ),
    (
        '10000000000000000000000000000014',
        'stay.check_out',
        'Check guests out of the hotel'
    ),

    -- Payments
    (
        '10000000000000000000000000000015',
        'payment.read',
        'View payment records'
    ),
    (
        '10000000000000000000000000000016',
        'payment.record',
        'Record permitted hotel payments'
    ),
    (
        '10000000000000000000000000000017',
        'payment.refund',
        'Process permitted refunds'
    ),

    -- Billing
    (
        '10000000000000000000000000000018',
        'invoice.read',
        'View invoices'
    ),
    (
        '10000000000000000000000000000019',
        'invoice.issue',
        'Issue and finalize invoices'
    ),

    -- Housekeeping
    (
        '1000000000000000000000000000001a',
        'housekeeping.read',
        'View housekeeping work'
    ),
    (
        '1000000000000000000000000000001b',
        'housekeeping.update',
        'Update housekeeping work and room-cleaning state'
    ),

    -- Maintenance
    (
        '1000000000000000000000000000001c',
        'maintenance.read',
        'View maintenance tickets'
    ),
    (
        '1000000000000000000000000000001d',
        'maintenance.manage',
        'Create, assign, update, and resolve maintenance tickets'
    ),

    -- Reporting
    (
        '1000000000000000000000000000001e',
        'report.read',
        'View permitted operational and management reports'
    ),

    -- Audit
    (
        '1000000000000000000000000000001f',
        'audit.read',
        'View security and operational audit records'
    ),

    -- Role / permission administration
    (
        '10000000000000000000000000000020',
        'role.read',
        'View roles and permissions'
    ),
    (
        '10000000000000000000000000000021',
        'role.manage',
        'Create and manage roles and permission assignments'
    )
ON CONFLICT (code) DO NOTHING;


-- --------------------------------------------------------------------------
-- Initial hotel roles
-- --------------------------------------------------------------------------

INSERT INTO roles (
    id,
    name,
    description,
    system_role
)
VALUES
    (
        '20000000000000000000000000000001',
        'Administrator',
        'Platform administrator with access to initial hotel administration capabilities',
        true
    ),
    (
        '20000000000000000000000000000002',
        'Hotel Manager',
        'Hotel management role for operational oversight and management functions',
        true
    ),
    (
        '20000000000000000000000000000003',
        'Receptionist',
        'Front-desk role for reservations, guests, stays, and permitted financial operations',
        true
    ),
    (
        '20000000000000000000000000000004',
        'Housekeeping',
        'Housekeeping role for assigned operational room work',
        true
    ),
    (
        '20000000000000000000000000000005',
        'Maintenance',
        'Maintenance role for hotel maintenance operations',
        true
    )
ON CONFLICT DO NOTHING;


-- --------------------------------------------------------------------------
-- Administrator
-- --------------------------------------------------------------------------
--
-- Administrator receives the complete permission vocabulary defined by this
-- migration.
--
-- Future permissions are NOT automatically granted merely because this role
-- exists. New migrations must make that authorization decision explicitly.

INSERT INTO role_permissions (
    role_id,
    permission_id
)
SELECT
    '20000000000000000000000000000001',
    p.id
FROM permissions AS p
WHERE p.code IN (
    'staff.read',
    'staff.manage',
    'session.manage',

    'property.read',
    'property.manage',

    'room.read',
    'room.manage',
    'room.status.update',

    'rate.read',
    'rate.manage',

    'availability.read',
    'availability.manage',

    'reservation.read',
    'reservation.create',
    'reservation.update',
    'reservation.cancel',

    'guest.read',
    'guest.update',

    'stay.check_in',
    'stay.check_out',

    'payment.read',
    'payment.record',
    'payment.refund',

    'invoice.read',
    'invoice.issue',

    'housekeeping.read',
    'housekeeping.update',

    'maintenance.read',
    'maintenance.manage',

    'report.read',
    'audit.read',

    'role.read',
    'role.manage'
)
ON CONFLICT DO NOTHING;


-- --------------------------------------------------------------------------
-- Hotel Manager
-- --------------------------------------------------------------------------

INSERT INTO role_permissions (
    role_id,
    permission_id
)
SELECT
    '20000000000000000000000000000002',
    p.id
FROM permissions AS p
WHERE p.code IN (
    'staff.read',

    'property.read',

    'room.read',
    'room.manage',
    'room.status.update',

    'rate.read',
    'rate.manage',

    'availability.read',
    'availability.manage',

    'reservation.read',
    'reservation.create',
    'reservation.update',
    'reservation.cancel',

    'guest.read',
    'guest.update',

    'stay.check_in',
    'stay.check_out',

    'payment.read',
    'payment.record',
    'payment.refund',

    'invoice.read',
    'invoice.issue',

    'housekeeping.read',
    'housekeeping.update',

    'maintenance.read',
    'maintenance.manage',

    'report.read',

    'role.read'
)
ON CONFLICT DO NOTHING;


-- --------------------------------------------------------------------------
-- Receptionist / Front Desk
-- --------------------------------------------------------------------------

INSERT INTO role_permissions (
    role_id,
    permission_id
)
SELECT
    '20000000000000000000000000000003',
    p.id
FROM permissions AS p
WHERE p.code IN (
    'property.read',

    'room.read',
    'room.status.update',

    'rate.read',
    'availability.read',

    'reservation.read',
    'reservation.create',
    'reservation.update',
    'reservation.cancel',

    'guest.read',
    'guest.update',

    'stay.check_in',
    'stay.check_out',

    'payment.read',
    'payment.record',

    'invoice.read',
    'invoice.issue',

    'housekeeping.read',

    'maintenance.read'
)
ON CONFLICT DO NOTHING;


-- --------------------------------------------------------------------------
-- Housekeeping
-- --------------------------------------------------------------------------

INSERT INTO role_permissions (
    role_id,
    permission_id
)
SELECT
    '20000000000000000000000000000004',
    p.id
FROM permissions AS p
WHERE p.code IN (
    'room.read',
    'room.status.update',

    'housekeeping.read',
    'housekeeping.update',

    'maintenance.read'
)
ON CONFLICT DO NOTHING;


-- --------------------------------------------------------------------------
-- Maintenance
-- --------------------------------------------------------------------------

INSERT INTO role_permissions (
    role_id,
    permission_id
)
SELECT
    '20000000000000000000000000000005',
    p.id
FROM permissions AS p
WHERE p.code IN (
    'room.read',
    'room.status.update',

    'maintenance.read',
    'maintenance.manage'
)
ON CONFLICT DO NOTHING;

COMMIT;
