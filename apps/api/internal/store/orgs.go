package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/reaganiwadha/adytus/apps/api/internal/errs"
)

const (
	OrgRoleOwner  = "owner"
	OrgRoleAdmin  = "admin"
	OrgRoleMember = "member"
)

type Organization struct {
	ID               uuid.UUID
	Name             string
	Slug             string
	KeyVersion       int
	WrappedOrgKey    []byte
	PolicyCiphertext []byte
	DailyCapMicros   *int64
	CreatedBy        uuid.NullUUID
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type OrgMembership struct {
	Org  Organization
	Role string
}

type OrgMember struct {
	UserID   uuid.UUID `json:"user_id"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type OrgInvite struct {
	ID         uuid.UUID  `json:"id"`
	OrgID      uuid.UUID  `json:"org_id"`
	Email      string     `json:"email"`
	Role       string     `json:"role"`
	TokenHash  []byte     `json:"-"`
	InvitedBy  uuid.NullUUID `json:"-"`
	ExpiresAt  time.Time  `json:"expires_at"`
	RedeemedAt *time.Time `json:"redeemed_at,omitempty"`
	RedeemedBy uuid.NullUUID `json:"-"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

type OutboxMessage struct {
	ID        uuid.UUID  `json:"id"`
	OrgID     uuid.NullUUID `json:"org_id"`
	InviteID  uuid.NullUUID `json:"invite_id"`
	ToEmail   string     `json:"to_email"`
	Subject   string     `json:"subject"`
	Body      string     `json:"body"`
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type TemplateRow struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	OrgID         uuid.NullUUID
	WrappedDEK    []byte
	OrgKeyVersion *int
	Ciphertext    []byte
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type OrgOIDCConfig struct {
	OrgID              uuid.UUID
	IssuerURL          string
	ClientID           string
	SealedClientSecret []byte
	Scopes             string
	Enforced           bool
	Enabled            bool
	TestedAt           *time.Time
	UpdatedAt          time.Time
}

func (s *Store) CreateOrganization(ctx context.Context, org *Organization, ownerID uuid.UUID) error {
	return s.Tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO organizations (id, name, slug, key_version, wrapped_org_key, policy_ciphertext, daily_cap_micros, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING created_at, updated_at`,
			org.ID, org.Name, org.Slug, org.KeyVersion, org.WrappedOrgKey, org.PolicyCiphertext, org.DailyCapMicros, ownerID,
		).Scan(&org.CreatedAt, &org.UpdatedAt)
		if isUniqueViolation(err) {
			return errs.Conflict.New("an organization with that slug already exists")
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'owner')`,
			org.ID, ownerID)
		return err
	})
}

func (s *Store) ListUserOrgs(ctx context.Context, userID uuid.UUID) ([]OrgMembership, error) {
	rows, err := s.DB.Query(ctx, `
		SELECT o.id, o.name, o.slug, o.key_version, o.wrapped_org_key, o.policy_ciphertext,
		       o.daily_cap_micros, o.created_by, o.created_at, o.updated_at, m.role
		FROM org_members m
		JOIN organizations o ON o.id = m.org_id
		WHERE m.user_id = $1
		ORDER BY o.created_at ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OrgMembership{}
	for rows.Next() {
		var om OrgMembership
		if err := rows.Scan(
			&om.Org.ID, &om.Org.Name, &om.Org.Slug, &om.Org.KeyVersion, &om.Org.WrappedOrgKey,
			&om.Org.PolicyCiphertext, &om.Org.DailyCapMicros, &om.Org.CreatedBy,
			&om.Org.CreatedAt, &om.Org.UpdatedAt, &om.Role,
		); err != nil {
			return nil, err
		}
		out = append(out, om)
	}
	return out, rows.Err()
}

func (s *Store) GetOrgMembership(ctx context.Context, orgID, userID uuid.UUID) (*OrgMembership, error) {
	var om OrgMembership
	err := s.DB.QueryRow(ctx, `
		SELECT o.id, o.name, o.slug, o.key_version, o.wrapped_org_key, o.policy_ciphertext,
		       o.daily_cap_micros, o.created_by, o.created_at, o.updated_at, m.role
		FROM org_members m
		JOIN organizations o ON o.id = m.org_id
		WHERE m.org_id = $1 AND m.user_id = $2`, orgID, userID,
	).Scan(
		&om.Org.ID, &om.Org.Name, &om.Org.Slug, &om.Org.KeyVersion, &om.Org.WrappedOrgKey,
		&om.Org.PolicyCiphertext, &om.Org.DailyCapMicros, &om.Org.CreatedBy,
		&om.Org.CreatedAt, &om.Org.UpdatedAt, &om.Role,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errs.NotFound.New("organization not found")
	}
	if err != nil {
		return nil, err
	}
	return &om, nil
}

func (s *Store) OrgBySlug(ctx context.Context, slug string) (*Organization, error) {
	var o Organization
	err := s.DB.QueryRow(ctx, `
		SELECT id, name, slug, key_version, wrapped_org_key, policy_ciphertext,
		       daily_cap_micros, created_by, created_at, updated_at
		FROM organizations WHERE slug = $1`, slug,
	).Scan(
		&o.ID, &o.Name, &o.Slug, &o.KeyVersion, &o.WrappedOrgKey,
		&o.PolicyCiphertext, &o.DailyCapMicros, &o.CreatedBy,
		&o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errs.NotFound.New("organization not found")
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (s *Store) UpdateOrg(ctx context.Context, orgID uuid.UUID, name string, policyCT []byte, dailyCap *int64) error {
	_, err := s.DB.Exec(ctx, `
		UPDATE organizations
		SET name = $2, policy_ciphertext = $3, daily_cap_micros = $4, updated_at = now()
		WHERE id = $1`, orgID, name, policyCT, dailyCap)
	return err
}

func (s *Store) ListOrgMembers(ctx context.Context, orgID uuid.UUID) ([]OrgMember, error) {
	rows, err := s.DB.Query(ctx, `
		SELECT m.user_id, u.email, m.role, m.joined_at
		FROM org_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.org_id = $1
		ORDER BY CASE m.role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END, m.joined_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OrgMember{}
	for rows.Next() {
		var m OrgMember
		if err := rows.Scan(&m.UserID, &m.Email, &m.Role, &m.JoinedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) UpdateOrgMemberRole(ctx context.Context, orgID, targetUserID uuid.UUID, newRole string) error {
	return s.Tx(ctx, func(tx pgx.Tx) error {
		var curRole string
		err := tx.QueryRow(ctx, `SELECT role FROM org_members WHERE org_id = $1 AND user_id = $2 FOR UPDATE`, orgID, targetUserID).Scan(&curRole)
		if errors.Is(err, pgx.ErrNoRows) {
			return errs.NotFound.New("member not found")
		}
		if err != nil {
			return err
		}
		if curRole == OrgRoleOwner && newRole != OrgRoleOwner {
			var owners int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM org_members WHERE org_id = $1 AND role = 'owner'`, orgID).Scan(&owners); err != nil {
				return err
			}
			if owners <= 1 {
				return errs.Conflict.New("organization must keep at least one owner")
			}
		}
		_, err = tx.Exec(ctx, `UPDATE org_members SET role = $3 WHERE org_id = $1 AND user_id = $2`, orgID, targetUserID, newRole)
		return err
	})
}

func (s *Store) RemoveOrgMember(ctx context.Context, orgID, targetUserID uuid.UUID) error {
	return s.Tx(ctx, func(tx pgx.Tx) error {
		var curRole string
		err := tx.QueryRow(ctx, `SELECT role FROM org_members WHERE org_id = $1 AND user_id = $2 FOR UPDATE`, orgID, targetUserID).Scan(&curRole)
		if errors.Is(err, pgx.ErrNoRows) {
			return errs.NotFound.New("member not found")
		}
		if err != nil {
			return err
		}
		if curRole == OrgRoleOwner {
			var owners int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM org_members WHERE org_id = $1 AND role = 'owner'`, orgID).Scan(&owners); err != nil {
				return err
			}
			if owners <= 1 {
				return errs.Conflict.New("cannot remove the last owner")
			}
		}
		_, err = tx.Exec(ctx, `DELETE FROM org_members WHERE org_id = $1 AND user_id = $2`, orgID, targetUserID)
		return err
	})
}

func (s *Store) CreateOrgInvite(ctx context.Context, inv *OrgInvite, subject, body string) error {
	return s.Tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO org_invites (id, org_id, email, role, token_hash, invited_by, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING created_at`,
			inv.ID, inv.OrgID, inv.Email, inv.Role, inv.TokenHash, inv.InvitedBy, inv.ExpiresAt,
		).Scan(&inv.CreatedAt)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO email_outbox (org_id, invite_id, to_email, subject, body, status, expires_at)
			VALUES ($1, $2, $3, $4, $5, 'queued', $6)`,
			inv.OrgID, inv.ID, inv.Email, subject, body, inv.ExpiresAt)
		return err
	})
}

func (s *Store) ListOrgInvites(ctx context.Context, orgID uuid.UUID) ([]OrgInvite, error) {
	rows, err := s.DB.Query(ctx, `
		SELECT id, org_id, email, role, invited_by, expires_at, redeemed_at, redeemed_by, revoked_at, created_at
		FROM org_invites WHERE org_id = $1 ORDER BY created_at DESC LIMIT 50`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OrgInvite{}
	for rows.Next() {
		var inv OrgInvite
		if err := rows.Scan(&inv.ID, &inv.OrgID, &inv.Email, &inv.Role, &inv.InvitedBy,
			&inv.ExpiresAt, &inv.RedeemedAt, &inv.RedeemedBy, &inv.RevokedAt, &inv.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

func (s *Store) RevokeOrgInvite(ctx context.Context, orgID, inviteID uuid.UUID) error {
	return s.Tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE org_invites SET revoked_at = now()
			WHERE id = $1 AND org_id = $2 AND redeemed_at IS NULL AND revoked_at IS NULL`, inviteID, orgID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errs.NotFound.New("active invite not found")
		}
		_, err = tx.Exec(ctx, `
			UPDATE email_outbox SET status = 'expired', body = '[revoked]'
			WHERE invite_id = $1`, inviteID)
		return err
	})
}

// RedeemOrgInvite atomically marks a single-use invite redeemed and grants org membership.
func (s *Store) RedeemOrgInvite(ctx context.Context, tokenHash []byte, userID uuid.UUID) (orgID uuid.UUID, role string, err error) {
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		var invID uuid.UUID
		var expiresAt time.Time
		var redeemedAt, revokedAt *time.Time
		qerr := tx.QueryRow(ctx, `
			SELECT id, org_id, role, expires_at, redeemed_at, revoked_at
			FROM org_invites WHERE token_hash = $1 FOR UPDATE`, tokenHash,
		).Scan(&invID, &orgID, &role, &expiresAt, &redeemedAt, &revokedAt)
		if errors.Is(qerr, pgx.ErrNoRows) {
			return errs.NotFound.New("invitation not found")
		}
		if qerr != nil {
			return qerr
		}
		if revokedAt != nil {
			return errs.Conflict.New("this invitation has been revoked")
		}
		if redeemedAt != nil {
			return errs.Conflict.New("this invitation has already been used")
		}
		if time.Now().After(expiresAt) {
			return errs.Conflict.New("this invitation has expired")
		}
		if _, err := tx.Exec(ctx, `
			UPDATE org_invites SET redeemed_at = now(), redeemed_by = $2 WHERE id = $1`, invID, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE email_outbox SET status = 'expired', body = '[redeemed]' WHERE invite_id = $1`, invID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO org_members (org_id, user_id, role)
			VALUES ($1, $2, $3)
			ON CONFLICT (org_id, user_id) DO NOTHING`, orgID, userID, role)
		return err
	})
	return orgID, role, err
}

// --- templates ---

func (s *Store) InsertTemplate(ctx context.Context, t *TemplateRow) error {
	return s.DB.QueryRow(ctx, `
		INSERT INTO templates (id, user_id, org_id, wrapped_dek, org_key_version, ciphertext)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at`,
		t.ID, t.UserID, t.OrgID, t.WrappedDEK, t.OrgKeyVersion, t.Ciphertext,
	).Scan(&t.CreatedAt, &t.UpdatedAt)
}

func (s *Store) ListTemplates(ctx context.Context, userID uuid.UUID, orgID uuid.NullUUID) ([]TemplateRow, error) {
	var rows pgx.Rows
	var err error
	if orgID.Valid {
		rows, err = s.DB.Query(ctx, `
			SELECT id, user_id, org_id, wrapped_dek, org_key_version, ciphertext, created_at, updated_at
			FROM templates WHERE org_id = $1 ORDER BY updated_at DESC`, orgID.UUID)
	} else {
		rows, err = s.DB.Query(ctx, `
			SELECT id, user_id, org_id, wrapped_dek, org_key_version, ciphertext, created_at, updated_at
			FROM templates WHERE user_id = $1 AND org_id IS NULL ORDER BY updated_at DESC`, userID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TemplateRow{}
	for rows.Next() {
		var t TemplateRow
		if err := rows.Scan(&t.ID, &t.UserID, &t.OrgID, &t.WrappedDEK, &t.OrgKeyVersion, &t.Ciphertext, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetTemplate(ctx context.Context, id uuid.UUID) (*TemplateRow, error) {
	var t TemplateRow
	err := s.DB.QueryRow(ctx, `
		SELECT id, user_id, org_id, wrapped_dek, org_key_version, ciphertext, created_at, updated_at
		FROM templates WHERE id = $1`, id,
	).Scan(&t.ID, &t.UserID, &t.OrgID, &t.WrappedDEK, &t.OrgKeyVersion, &t.Ciphertext, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errs.NotFound.New("template not found")
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Store) DeleteTemplate(ctx context.Context, id uuid.UUID) error {
	tag, err := s.DB.Exec(ctx, `DELETE FROM templates WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound.New("template not found")
	}
	return nil
}

// --- OIDC ---

func (s *Store) GetOrgOIDC(ctx context.Context, orgID uuid.UUID) (*OrgOIDCConfig, error) {
	var c OrgOIDCConfig
	err := s.DB.QueryRow(ctx, `
		SELECT org_id, issuer_url, client_id, sealed_client_secret, scopes, enforced, enabled, tested_at, updated_at
		FROM org_oidc_configs WHERE org_id = $1`, orgID,
	).Scan(&c.OrgID, &c.IssuerURL, &c.ClientID, &c.SealedClientSecret, &c.Scopes, &c.Enforced, &c.Enabled, &c.TestedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) UpsertOrgOIDC(ctx context.Context, cfg *OrgOIDCConfig, updatedBy uuid.UUID) error {
	return s.DB.QueryRow(ctx, `
		INSERT INTO org_oidc_configs (org_id, issuer_url, client_id, sealed_client_secret, scopes, enforced, enabled, tested_at, updated_by, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now())
		ON CONFLICT (org_id) DO UPDATE SET
			issuer_url = EXCLUDED.issuer_url,
			client_id = EXCLUDED.client_id,
			sealed_client_secret = COALESCE(EXCLUDED.sealed_client_secret, org_oidc_configs.sealed_client_secret),
			scopes = EXCLUDED.scopes,
			enforced = EXCLUDED.enforced,
			enabled = EXCLUDED.enabled,
			tested_at = COALESCE(EXCLUDED.tested_at, org_oidc_configs.tested_at),
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING updated_at`,
		cfg.OrgID, cfg.IssuerURL, cfg.ClientID, cfg.SealedClientSecret, cfg.Scopes, cfg.Enforced, cfg.Enabled, cfg.TestedAt, updatedBy,
	).Scan(&cfg.UpdatedAt)
}
