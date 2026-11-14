-- Keep active-edit guards local to the Merchant instead of scanning history.
CREATE INDEX payments_active_merchant ON payments(merchant_id)
    WHERE status IN ('pending','verifying');

CREATE INDEX merchants_owner_page ON merchants(user_id,created_at,id);
CREATE INDEX provider_connections_owner_page ON provider_connections(user_id,created_at,id);
