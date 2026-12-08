-- +goose Up
ALTER TABLE vouchers ADD COLUMN ended_at timestamptz;
CREATE INDEX credit_ledger_usage_time_idx ON credit_ledger (created_at) WHERE reason = 'usage';
CREATE INDEX org_credit_ledger_usage_time_idx ON org_credit_ledger (created_at) WHERE reason = 'usage';
CREATE INDEX org_credit_ledger_usage_actor_idx ON org_credit_ledger (actor_user_id, created_at) WHERE reason = 'usage';

-- +goose Down
ALTER TABLE vouchers DROP COLUMN ended_at;
DROP INDEX org_credit_ledger_usage_actor_idx;
DROP INDEX org_credit_ledger_usage_time_idx;
DROP INDEX credit_ledger_usage_time_idx;
