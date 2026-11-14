ALTER TABLE global_settings ADD COLUMN version bigint NOT NULL DEFAULT 1 CHECK (version > 0);
ALTER TABLE global_settings ADD COLUMN updated_by text NOT NULL DEFAULT 'server_operator';

CREATE TABLE global_settings_versions (
    version bigint PRIMARY KEY,
    rate_percent numeric(9,6) NOT NULL CHECK (rate_percent >= 0),
    payment_expiry_seconds integer NOT NULL CHECK (payment_expiry_seconds > 0),
    updated_at timestamptz NOT NULL,
    updated_by text NOT NULL,
    reason text NOT NULL
);

INSERT INTO global_settings_versions
SELECT version,rate_percent,payment_expiry_seconds,updated_at,updated_by,'Konfigurasi awal sebelum perubahan berversi'
FROM global_settings WHERE singleton;
