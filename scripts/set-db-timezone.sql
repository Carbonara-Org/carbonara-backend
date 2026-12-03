-- Default session timezone for the database.
--
-- Applies to every NEW connection; existing pooled connections keep the old
-- value until they are recycled (restart the app / pool to apply immediately).
--
-- Replace 'carbonara' with the actual database name if different.

ALTER DATABASE carbonara SET timezone TO 'Asia/Jakarta';

-- Optional: also pin it for the login role used by the app.
ALTER ROLE postgres IN DATABASE carbonara SET timezone TO 'Asia/Jakarta';

-- Verify (must return Asia/Jakarta after reconnecting):
--   SHOW timezone;
--   SELECT now(), (now() AT TIME ZONE 'Asia/Jakarta') AS dalam_wib;
