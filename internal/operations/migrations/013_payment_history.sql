-- Immutable snapshot fields retain historical Merchant/reference semantics.
-- Exact-match prefixes plus (created_at,id) support bounded keyset reads.
CREATE INDEX payments_owner_status_time ON payments(user_id,status,created_at DESC,id DESC);
CREATE INDEX payments_owner_merchant_time ON payments(user_id,(snapshot->>'merchant_code'),created_at DESC,id DESC);
CREATE INDEX payments_owner_reference_time ON payments(user_id,(snapshot->>'reference_id'),created_at DESC,id DESC);
