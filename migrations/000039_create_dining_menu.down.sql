BEGIN;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM dining_menu_items) THEN
        RAISE EXCEPTION 'Cannot remove dining menu schema while menu records exist';
    END IF;
END $$;

DROP TABLE dining_menu_items;
DELETE FROM permissions WHERE code = 'dining.menu.manage';

COMMIT;
