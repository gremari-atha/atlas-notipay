CREATE TABLE global_settings (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    rate_percent numeric(9,6) NOT NULL CHECK (rate_percent >= 0),
    payment_expiry_seconds integer NOT NULL CHECK (payment_expiry_seconds > 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO global_settings (rate_percent, payment_expiry_seconds)
VALUES (0.5, 900);
