BEGIN;
DROP TABLE website_images;
DELETE FROM permissions WHERE code = 'website.images.manage';
COMMIT;
