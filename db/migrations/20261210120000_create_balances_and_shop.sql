ALTER TABLE family_members
    ADD COLUMN balance BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN reserved_balance BIGINT NOT NULL DEFAULT 0,
    ADD CONSTRAINT chk_family_members_balance
        CHECK (balance >= 0 AND reserved_balance >= 0 AND reserved_balance <= balance);

CREATE TABLE shop_products (
    id          UUID PRIMARY KEY,
    family_id   UUID NOT NULL REFERENCES families (id),
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    category    TEXT NOT NULL,
    price       BIGINT NOT NULL CHECK (price > 0),
    active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_shop_products_family_id ON shop_products (family_id);

CREATE TYPE wallet_transaction_type AS ENUM ('season_credit', 'purchase');
CREATE TYPE wallet_transaction_status AS ENUM ('pending', 'processing', 'completed', 'cancelled');

CREATE TABLE wallet_transactions (
    id                  UUID PRIMARY KEY,
    member_id           UUID NOT NULL REFERENCES family_members (id),
    type                wallet_transaction_type NOT NULL,
    status              wallet_transaction_status NOT NULL,
    amount              BIGINT NOT NULL,
    season_id           UUID REFERENCES seasons (id),
    product_id          UUID REFERENCES shop_products (id),
    product_title       TEXT,
    product_description TEXT,
    product_category    TEXT,
    product_price       BIGINT,
    processed_by        UUID REFERENCES family_members (id),
    processing_at       TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ,
    cancelled_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_wallet_transactions_kind CHECK (
        (type = 'season_credit' AND status = 'completed' AND amount >= 0 AND season_id IS NOT NULL AND product_id IS NULL)
        OR
        (type = 'purchase' AND amount < 0 AND season_id IS NULL AND product_id IS NOT NULL
            AND product_title IS NOT NULL AND product_description IS NOT NULL
            AND product_category IS NOT NULL AND product_price > 0)
    )
);

CREATE UNIQUE INDEX uq_wallet_transactions_season_credit
    ON wallet_transactions (member_id, season_id)
    WHERE type = 'season_credit';

CREATE INDEX idx_wallet_transactions_member_created
    ON wallet_transactions (member_id, created_at DESC);

CREATE INDEX idx_wallet_transactions_purchase_status
    ON wallet_transactions (status, created_at)
    WHERE type = 'purchase';
