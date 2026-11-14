-- Cover the owner-scoped all-time customer-payment aggregate without reading
-- JSON snapshots, provider evidence, or other accounts' history. SUM(bigint)
-- remains numeric: lifetime revenue is not bounded by a single payment's limit.
CREATE INDEX payments_customer_summary ON payments(user_id,status) INCLUDE (amount,total) WHERE kind='payment';
