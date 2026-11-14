CREATE TABLE provider_credential_incidents (
    id text PRIMARY KEY,
    user_id text NOT NULL REFERENCES users(id),
    connection_id text NOT NULL,
    opened_at timestamptz NOT NULL,
    recovered_at timestamptz,
    FOREIGN KEY (connection_id,user_id) REFERENCES provider_connections(id,user_id),
    CHECK (recovered_at IS NULL OR recovered_at >= opened_at)
);
CREATE UNIQUE INDEX provider_credential_incidents_open ON provider_credential_incidents(connection_id) WHERE recovered_at IS NULL;

ALTER TABLE user_notifications DROP CONSTRAINT user_notifications_source_id_key;
ALTER TABLE user_notifications ADD UNIQUE(user_id,source_id);
-- Keep legacy links for migration only; new producers use typed object identity.
ALTER TABLE user_notifications ALTER COLUMN link SET DEFAULT '';
ALTER TABLE user_notifications
    ADD COLUMN object_type text NOT NULL DEFAULT '' CHECK (object_type IN ('','account','connection','merchant','payment')),
    ADD COLUMN object_id text NOT NULL DEFAULT '';

-- Existing confirmed rejections must also have one durable incident. Rotating
-- credentials never clears this record; only a fenced successful access does.
INSERT INTO provider_credential_incidents(id,user_id,connection_id,opened_at)
SELECT 'migrated-'||md5(id),user_id,id,COALESCE(last_checked_at,now())
FROM provider_connections WHERE status='credentials_rejected' AND owner_kind='user';
INSERT INTO user_notifications(id,user_id,kind,source_id,title,body,link,created_at)
SELECT 'migrated-'||md5(connection_id),user_id,'credential_rejected','credential_rejected/'||id,
    'Kredensial provider ditolak','Perbarui token untuk akun provider yang sama. Pemulihan menunggu akses provider yang benar-benar berhasil.',
    '/koneksi#connection-'||connection_id,opened_at FROM provider_credential_incidents;

UPDATE user_notifications SET object_type='payment',object_id=substr(link,12) WHERE link LIKE '/transaksi/%';
UPDATE user_notifications SET object_type='connection',object_id=substr(link,21) WHERE link LIKE '/koneksi#connection-%';
UPDATE user_notifications SET object_type='account',object_id='credit_history' WHERE link='/dashboard#kredit';

CREATE OR REPLACE VIEW provider_connection_details AS
SELECT c.*,
    CASE WHEN diagnostic_expires_at > now() THEN diagnostic ELSE NULL END AS active_diagnostic,
    CASE WHEN diagnostic_recorded_at IS NULL THEN 'unavailable'
         WHEN diagnostic IS NULL OR diagnostic_expires_at <= now() THEN 'expired'
         ELSE 'available' END AS diagnostic_state,
    (SELECT jsonb_build_object('id',i.id,'opened_at',i.opened_at) FROM provider_credential_incidents i
     WHERE i.connection_id=c.id AND i.user_id=c.user_id AND i.recovered_at IS NULL) AS credential_incident
FROM provider_connections c;

CREATE OR REPLACE VIEW payment_details AS
SELECT p.id,p.user_id,p.created_at,p.status,p.status_version,
    p.snapshot || jsonb_build_object('provider_evidence',e.evidence,'connection',
        jsonb_build_object('id',c.id,'provider',c.provider,'status',c.status,'token','********',
            'last_checked_at',c.last_checked_at,'last_failure',c.last_failure,
            'diagnostic',c.active_diagnostic,'diagnostic_state',c.diagnostic_state,
            'diagnostic_recorded_at',c.diagnostic_recorded_at,'diagnostic_expires_at',c.diagnostic_expires_at,
            'credential_incident',c.credential_incident)) AS snapshot
FROM payments p JOIN provider_connection_details c ON c.id=p.connection_id
LEFT JOIN provider_consumptions e ON e.payment_id=p.id;
