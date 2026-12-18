BEGIN;

DROP TABLE IF EXISTS users;

-- Do not drop citext here.
--
-- Other migrations may eventually depend on the extension. Extensions are
-- database-level capabilities and should not be casually removed while
-- rolling back one business-domain migration.

COMMIT;
