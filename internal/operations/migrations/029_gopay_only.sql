-- Historical migrations and financial references are not rewritten or deleted.
-- A removed provider may remain in historical rows, but cannot be configured
-- again. Unlike a NOT VALID CHECK, this permits maintenance of historical rows.
CREATE FUNCTION require_supported_provider() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.provider <> 'gopay' AND (TG_OP = 'INSERT' OR NEW.provider IS DISTINCT FROM OLD.provider) THEN
        RAISE EXCEPTION 'Only GoPay connections are supported' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER supported_connection_provider BEFORE INSERT OR UPDATE OF provider
ON provider_connections FOR EACH ROW EXECUTE FUNCTION require_supported_provider();
CREATE TRIGGER supported_auth_provider BEFORE INSERT OR UPDATE OF provider
ON provider_auth_attempts FOR EACH ROW EXECUTE FUNCTION require_supported_provider();
