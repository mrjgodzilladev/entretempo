-- M2 hardening: optional shared rate limiting coordinated by PostgreSQL.
-- Buckets live in the app schema and are reachable only through a
-- SECURITY DEFINER function with a pinned search_path.

CREATE TABLE app.rate_limit_bucket (
  bucket_key text PRIMARY KEY,
  tokens double precision NOT NULL,
  updated_at timestamptz NOT NULL
);

CREATE FUNCTION app.rate_limit_take(
  p_key text, p_rate double precision, p_burst double precision, p_now timestamptz
) RETURNS boolean
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, app
AS $$
DECLARE
  cur double precision;
  last timestamptz;
BEGIN
  INSERT INTO app.rate_limit_bucket(bucket_key, tokens, updated_at)
  VALUES (p_key, p_burst, p_now)
  ON CONFLICT (bucket_key) DO NOTHING;

  SELECT tokens, updated_at INTO cur, last
    FROM app.rate_limit_bucket WHERE bucket_key = p_key FOR UPDATE;

  cur := LEAST(p_burst, cur + GREATEST(0, EXTRACT(EPOCH FROM (p_now - last))) * p_rate);

  IF cur < 1 THEN
    UPDATE app.rate_limit_bucket SET tokens = cur, updated_at = p_now WHERE bucket_key = p_key;
    RETURN false;
  END IF;

  UPDATE app.rate_limit_bucket SET tokens = cur - 1, updated_at = p_now WHERE bucket_key = p_key;
  RETURN true;
END
$$;

REVOKE ALL ON app.rate_limit_bucket FROM PUBLIC;
GRANT EXECUTE ON FUNCTION app.rate_limit_take(text, double precision, double precision, timestamptz) TO ah_app;
