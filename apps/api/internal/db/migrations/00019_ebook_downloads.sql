-- +goose Up
ALTER TABLE ebook_leads
    ADD COLUMN download_count bigint NOT NULL DEFAULT 0,
    ADD COLUMN last_downloaded_at timestamptz;
CREATE INDEX ebook_leads_signup_idx ON ebook_leads (signed_up_at DESC, id DESC);

-- +goose Down
DROP INDEX ebook_leads_signup_idx;
ALTER TABLE ebook_leads DROP COLUMN last_downloaded_at, DROP COLUMN download_count;
