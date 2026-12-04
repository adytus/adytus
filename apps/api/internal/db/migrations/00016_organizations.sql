-- +goose Up

-- Organizations, RBAC, DB-outbox invitations, shared org files/templates,
-- org prepaid wallets, and Company OIDC SSO.

ALTER TABLE users
    ADD COLUMN has_personal_vault boolean NOT NULL DEFAULT true;

CREATE TABLE organizations (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name              text NOT NULL,
    slug              text NOT NULL UNIQUE,
    key_version       integer NOT NULL DEFAULT 1 CHECK (key_version >= 1),
    wrapped_org_key   bytea NOT NULL,
    policy_ciphertext bytea,
    daily_cap_micros  bigint CHECK (daily_cap_micros IS NULL OR daily_cap_micros >= 0),
    created_by        uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE org_members (
    org_id    uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role      text NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, user_id)
);

CREATE INDEX org_members_user_idx ON org_members (user_id, org_id);

CREATE TABLE org_invites (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    email       text NOT NULL,
    role        text NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
    token_hash  bytea NOT NULL UNIQUE,
    invited_by  uuid REFERENCES users(id) ON DELETE SET NULL,
    expires_at  timestamptz NOT NULL,
    redeemed_at timestamptz,
    redeemed_by uuid REFERENCES users(id) ON DELETE SET NULL,
    revoked_at  timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX org_invites_org_idx ON org_invites (org_id, created_at DESC);

CREATE TABLE email_outbox (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id     uuid REFERENCES organizations(id) ON DELETE CASCADE,
    invite_id  uuid REFERENCES org_invites(id) ON DELETE CASCADE,
    to_email   text NOT NULL,
    subject    text NOT NULL,
    body       text NOT NULL,
    status     text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'sent', 'expired')),
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX email_outbox_org_idx ON email_outbox (org_id, created_at DESC);

-- Optional org ownership on objects (NULL = personal zero-knowledge vault).
ALTER TABLE objects
    ADD COLUMN org_id          uuid REFERENCES organizations(id) ON DELETE CASCADE,
    ADD COLUMN org_key_version integer;

CREATE INDEX objects_org_kind_idx
    ON objects (org_id, kind, created_at DESC)
    WHERE org_id IS NOT NULL;

-- Encrypted personal & organization prompt/file templates (e.g. .pptx decks).
CREATE TABLE templates (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id          uuid REFERENCES organizations(id) ON DELETE CASCADE,
    wrapped_dek     bytea NOT NULL,
    org_key_version integer,
    ciphertext      bytea NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX templates_user_idx ON templates (user_id, created_at DESC) WHERE org_id IS NULL;
CREATE INDEX templates_org_idx ON templates (org_id, created_at DESC) WHERE org_id IS NOT NULL;

-- Dedicated organization prepaid wallets and holds (never draws from personal funds).
CREATE TABLE org_credit_ledger (
    id                bigserial PRIMARY KEY,
    org_id            uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    actor_user_id     uuid REFERENCES users(id) ON DELETE SET NULL,
    chat_id           uuid REFERENCES objects(id) ON DELETE SET NULL,
    delta_micros      bigint NOT NULL,
    reason            text NOT NULL CHECK (reason IN ('funding', 'usage', 'adjustment')),
    model             text,
    prompt_tokens     integer,
    completion_tokens integer,
    note              text,
    created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX org_credit_ledger_org_idx ON org_credit_ledger (org_id, created_at DESC);

CREATE TABLE org_credit_holds (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id        uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    actor_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    amount_micros bigint NOT NULL CHECK (amount_micros > 0),
    expires_at    timestamptz NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX org_credit_holds_org_idx ON org_credit_holds (org_id, expires_at);

-- Company OIDC SSO (one configuration per org, PKCE + state/nonce).
CREATE TABLE org_oidc_configs (
    org_id               uuid PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    issuer_url           text NOT NULL,
    client_id            text NOT NULL,
    sealed_client_secret bytea,
    scopes               text NOT NULL DEFAULT 'openid email profile',
    enforced             boolean NOT NULL DEFAULT false,
    enabled              boolean NOT NULL DEFAULT false,
    tested_at            timestamptz,
    updated_by           uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_at           timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE user_oidc_links (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id     uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    issuer     text NOT NULL,
    subject    text NOT NULL,
    email      text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (issuer, subject)
);

CREATE INDEX user_oidc_links_user_idx ON user_oidc_links (user_id);

CREATE TABLE oidc_states (
    state_hash    bytea PRIMARY KEY,
    org_id        uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    nonce         text NOT NULL,
    code_verifier text NOT NULL,
    mode          text NOT NULL CHECK (mode IN ('login', 'link')),
    user_id       uuid REFERENCES users(id) ON DELETE CASCADE,
    return_to     text NOT NULL DEFAULT '/chat',
    expires_at    timestamptz NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE oidc_states;
DROP TABLE user_oidc_links;
DROP TABLE org_oidc_configs;
DROP TABLE org_credit_holds;
DROP TABLE org_credit_ledger;
DROP TABLE templates;
DROP INDEX objects_org_kind_idx;
ALTER TABLE objects DROP COLUMN org_key_version, DROP COLUMN org_id;
DROP TABLE email_outbox;
DROP TABLE org_invites;
DROP TABLE org_members;
DROP TABLE organizations;
ALTER TABLE users DROP COLUMN has_personal_vault;
