-- +goose Up
-- Backoffice access can be granted from the backoffice, forming a chain.
-- Root admins (promoted in SQL) have admin_granted_by IS NULL; admins
-- promoted in the backoffice record who granted it and when. An admin can
-- only demote admins downstream in their own chain, and demoting an admin
-- cascades to everyone granted through them.
ALTER TABLE users
    ADD COLUMN admin_granted_by uuid REFERENCES users(id) ON DELETE RESTRICT,
    ADD COLUMN admin_granted_at timestamptz,
    ADD CONSTRAINT users_admin_granted_self_chk CHECK (admin_granted_by IS NULL OR admin_granted_by <> id),
    ADD CONSTRAINT users_admin_granted_admin_chk CHECK (admin_granted_by IS NULL OR is_admin),
    ADD CONSTRAINT users_admin_granted_at_chk CHECK (admin_granted_at IS NULL OR is_admin);

CREATE INDEX users_admin_granted_by_idx ON users (admin_granted_by) WHERE admin_granted_by IS NOT NULL;

-- +goose Down
DROP INDEX users_admin_granted_by_idx;
ALTER TABLE users
    DROP CONSTRAINT users_admin_granted_at_chk,
    DROP CONSTRAINT users_admin_granted_admin_chk,
    DROP CONSTRAINT users_admin_granted_self_chk,
    DROP COLUMN admin_granted_at,
    DROP COLUMN admin_granted_by;
