-- +goose Up
CREATE TABLE ebook_leads (
    id uuid PRIMARY KEY,
    email text NOT NULL UNIQUE,
    first_name text NOT NULL,
    industry text NOT NULL,
    team_size text NOT NULL,
    concern text NOT NULL,
    language text NOT NULL,
    utm_source text NOT NULL,
    utm_campaign text NOT NULL,
    country text NOT NULL,
    signed_up_at timestamptz NOT NULL DEFAULT now(),
    consent_at timestamptz,
    consent_version text,
    unsubscribed_at timestamptz,
    download_token uuid NOT NULL UNIQUE,
    unsubscribe_token uuid NOT NULL UNIQUE
);

CREATE TABLE ebook_mail (
    lead_id uuid NOT NULL REFERENCES ebook_leads(id) ON DELETE CASCADE,
    day smallint NOT NULL CHECK (day IN (0, 3, 7)),
    due_at timestamptz NOT NULL,
    first_attempt_at timestamptz,
    sent_at timestamptz,
    failed_at timestamptz,
    PRIMARY KEY (lead_id, day)
);

CREATE INDEX ebook_mail_due_idx ON ebook_mail (due_at) WHERE sent_at IS NULL AND failed_at IS NULL;

-- +goose Down
DROP TABLE ebook_mail;
DROP TABLE ebook_leads;
