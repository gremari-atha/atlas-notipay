-- Historical local payments are not assigned invented order IDs. Owner locks in
-- creation serialize intent checks; this index also enforces uniqueness in SQL.
CREATE UNIQUE INDEX payments_owner_order_id ON payments(user_id,(snapshot->>'order_id'))
WHERE snapshot->>'order_id' IS NOT NULL AND snapshot->>'order_id' <> '';
