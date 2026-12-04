-- +goose Up

-- Generic payment intents and settled events for pluggable payment adapters
-- (crypto or fiat such as Indonesia QRIS), keeping crypto_deposits intact for
-- existing Base and NEAR watchers.
CREATE TABLE payment_intents (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    adapter       text NOT NULL,
    external_id   text,
    currency      text NOT NULL,
    amount_minor  bigint NOT NULL CHECK (amount_minor > 0),
    credit_micros bigint NOT NULL CHECK (credit_micros > 0),
    status        text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'settled', 'expired', 'cancelled')),
    expires_at    timestamptz NOT NULL,
    metadata      jsonb NOT NULL DEFAULT '{}',
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX payment_intents_adapter_ext_idx
    ON payment_intents (adapter, external_id)
    WHERE external_id IS NOT NULL;
CREATE INDEX payment_intents_user_idx ON payment_intents (user_id, created_at DESC);

CREATE TABLE payment_events (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    adapter       text NOT NULL,
    external_id   text NOT NULL,
    intent_id     uuid REFERENCES payment_intents(id) ON DELETE SET NULL,
    currency      text NOT NULL,
    amount_minor  bigint NOT NULL CHECK (amount_minor > 0),
    paid_micros   bigint NOT NULL CHECK (paid_micros > 0),
    credit_micros bigint NOT NULL CHECK (credit_micros > 0),
    voucher_id    uuid REFERENCES vouchers(id) ON DELETE SET NULL,
    bonus_micros  bigint NOT NULL DEFAULT 0,
    status        text NOT NULL DEFAULT 'credited' CHECK (status IN ('credited', 'ignored')),
    metadata      jsonb NOT NULL DEFAULT '{}',
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (adapter, external_id)
);

CREATE INDEX payment_events_user_idx ON payment_events (user_id, created_at DESC);

-- +goose Down
DROP TABLE payment_events;
DROP TABLE payment_intents;
