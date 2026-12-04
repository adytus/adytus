package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/guregu/null/v6"

	"github.com/reaganiwadha/adytus/apps/api/internal/crypto"
	"github.com/reaganiwadha/adytus/apps/api/internal/errs"
	"github.com/reaganiwadha/adytus/apps/api/internal/store"
	"github.com/reaganiwadha/adytus/apps/api/internal/vault"
)

func (s *Server) orgRoutes(me fiber.Router) {
	me.Get("/orgs", s.listOrgs)
	me.Post("/orgs", s.createOrg)
	me.Get("/orgs/:id", s.getOrg)
	me.Patch("/orgs/:id", s.updateOrg)

	me.Patch("/orgs/:id/members/:uid", s.updateOrgMember)
	me.Delete("/orgs/:id/members/:uid", s.removeOrgMember)

	me.Post("/orgs/:id/invites", s.createOrgInvite)
	me.Delete("/orgs/:id/invites/:invId", s.revokeOrgInvite)
	me.Post("/invites/redeem", s.redeemOrgInvite)

	me.Get("/orgs/:id/billing", s.getOrgBilling)
	me.Post("/orgs/:id/billing/fund", s.fundOrgBilling)

	me.Get("/orgs/:id/files", s.listOrgFiles)
	me.Post("/orgs/:id/files", s.uploadOrgFile)
	me.Get("/orgs/:id/files/:fid/content", s.downloadOrgFile)
	me.Delete("/orgs/:id/files/:fid", s.deleteOrgFile)

	me.Get("/templates", s.listTemplates)
	me.Post("/templates", s.createTemplate)
	me.Delete("/templates/:id", s.deleteTemplate)

	me.Get("/orgs/:id/oidc", s.getOrgOIDC)
	me.Put("/orgs/:id/oidc", s.putOrgOIDC)
}

func (s *Server) openOrgKey(org *store.Organization) ([]byte, error) {
	return vault.OpenOrgKey(s.Config.ServerKey, org.ID, org.KeyVersion, org.WrappedOrgKey)
}

func isOrgManager(role string) bool {
	return role == store.OrgRoleOwner || role == store.OrgRoleAdmin
}

func (s *Server) listOrgs(c fiber.Ctx) error {
	list, err := s.Store.ListUserOrgs(c.Context(), mustAuth(c).UserID)
	if err != nil {
		return err
	}
	out := make([]fiber.Map, 0, len(list))
	for _, om := range list {
		out = append(out, fiber.Map{
			"id":               om.Org.ID,
			"name":             om.Org.Name,
			"slug":             om.Org.Slug,
			"role":             om.Role,
			"key_version":      om.Org.KeyVersion,
			"daily_cap_micros": om.Org.DailyCapMicros,
			"created_at":       om.Org.CreatedAt,
		})
	}
	return c.JSON(fiber.Map{"orgs": out})
}

func (s *Server) createOrg(c fiber.Ctx) error {
	var req struct {
		Name string `json:"name" validate:"required,min=2,max=80"`
		Slug string `json:"slug" validate:"omitempty,max=64"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return err
	}
	name := strings.TrimSpace(req.Name)
	slug := slugifyFilename(req.Slug)
	if slug == "" {
		slug = slugifyFilename(name)
	}
	if slug == "" {
		return errs.Validation.New("slug must contain letters or numbers")
	}

	orgID := uuid.New()
	orgKey, wrapped, err := vault.NewOrgKey(s.Config.ServerKey, orgID, 1)
	if err != nil {
		return err
	}
	crypto.Zero(orgKey)

	org := &store.Organization{
		ID:            orgID,
		Name:          name,
		Slug:          slug,
		KeyVersion:    1,
		WrappedOrgKey: wrapped,
	}
	if err := s.Store.CreateOrganization(c.Context(), org, mustAuth(c).UserID); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"org": fiber.Map{
			"id":          org.ID,
			"name":        org.Name,
			"slug":        org.Slug,
			"role":        store.OrgRoleOwner,
			"key_version": org.KeyVersion,
			"created_at":  org.CreatedAt,
		},
	})
}

func (s *Server) getOrg(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, mustAuth(c).UserID)
	if err != nil {
		return err
	}
	orgKey, err := s.openOrgKey(&om.Org)
	if err != nil {
		return err
	}
	defer crypto.Zero(orgKey)

	policy, err := vault.OpenOrgPolicy(orgKey, om.Org.ID, om.Org.PolicyCiphertext)
	if err != nil {
		return err
	}
	members, err := s.Store.ListOrgMembers(c.Context(), orgID)
	if err != nil {
		return err
	}
	var invites []store.OrgInvite
	if isOrgManager(om.Role) {
		invites, err = s.Store.ListOrgInvites(c.Context(), orgID)
		if err != nil {
			return err
		}
	}
	return c.JSON(fiber.Map{
		"org": fiber.Map{
			"id":               om.Org.ID,
			"name":             om.Org.Name,
			"slug":             om.Org.Slug,
			"role":             om.Role,
			"key_version":      om.Org.KeyVersion,
			"policy":           policy,
			"daily_cap_micros": om.Org.DailyCapMicros,
			"created_at":       om.Org.CreatedAt,
		},
		"members": members,
		"invites": invites,
	})
}

func (s *Server) updateOrg(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, mustAuth(c).UserID)
	if err != nil {
		return err
	}
	if om.Role != store.OrgRoleOwner {
		return errs.Forbidden.New("only organization owners can update settings")
	}
	var req struct {
		Name           *string `json:"name" validate:"omitempty,min=2,max=80"`
		Policy         *string `json:"policy" validate:"omitempty,max=4000"`
		DailyCapMicros *int64  `json:"daily_cap_micros"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return err
	}
	name := om.Org.Name
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	policyCT := om.Org.PolicyCiphertext
	if req.Policy != nil {
		orgKey, err := s.openOrgKey(&om.Org)
		if err != nil {
			return err
		}
		policyCT, err = vault.SealOrgPolicy(orgKey, om.Org.ID, strings.TrimSpace(*req.Policy))
		crypto.Zero(orgKey)
		if err != nil {
			return err
		}
	}
	dailyCap := om.Org.DailyCapMicros
	if req.DailyCapMicros != nil {
		if *req.DailyCapMicros < 0 {
			return errs.Validation.New("daily cap must be non-negative")
		}
		dailyCap = req.DailyCapMicros
	}
	if err := s.Store.UpdateOrg(c.Context(), orgID, name, policyCT, dailyCap); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (s *Server) updateOrgMember(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	targetID, err := uuid.Parse(c.Params("uid"))
	if err != nil {
		return errs.Validation.New("invalid member id")
	}
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, mustAuth(c).UserID)
	if err != nil {
		return err
	}
	if !isOrgManager(om.Role) {
		return errs.Forbidden.New("only owners and admins can manage members")
	}
	var req struct {
		Role string `json:"role" validate:"required,oneof=owner admin member"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return err
	}
	if req.Role == store.OrgRoleOwner && om.Role != store.OrgRoleOwner {
		return errs.Forbidden.New("only owners can promote another owner")
	}
	if err := s.Store.UpdateOrgMemberRole(c.Context(), orgID, targetID, req.Role); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (s *Server) removeOrgMember(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	targetID, err := uuid.Parse(c.Params("uid"))
	if err != nil {
		return errs.Validation.New("invalid member id")
	}
	a := mustAuth(c)
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, a.UserID)
	if err != nil {
		return err
	}
	if targetID != a.UserID && !isOrgManager(om.Role) {
		return errs.Forbidden.New("only owners and admins can remove members")
	}
	if err := s.Store.RemoveOrgMember(c.Context(), orgID, targetID); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (s *Server) createOrgInvite(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	a := mustAuth(c)
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, a.UserID)
	if err != nil {
		return err
	}
	if !isOrgManager(om.Role) {
		return errs.Forbidden.New("only owners and admins can invite members")
	}
	var req struct {
		Email string `json:"email" validate:"required,email,max=254"`
		Role  string `json:"role" validate:"required,oneof=owner admin member"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return err
	}
	if req.Role == store.OrgRoleOwner && om.Role != store.OrgRoleOwner {
		return errs.Forbidden.New("only owners can invite another owner")
	}

	rawToken := make([]byte, 24)
	if _, err := rand.Read(rawToken); err != nil {
		return err
	}
	tokenStr := base64.RawURLEncoding.EncodeToString(rawToken)
	hash := sha256.Sum256([]byte(tokenStr))

	inv := &store.OrgInvite{
		ID:        uuid.New(),
		OrgID:     orgID,
		Email:     strings.ToLower(strings.TrimSpace(req.Email)),
		Role:      req.Role,
		TokenHash: hash[:],
		InvitedBy: uuid.NullUUID{UUID: a.UserID, Valid: true},
		ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour),
	}
	invitePath := "/invite/" + tokenStr
	subject := fmt.Sprintf("You're invited to join %s on Adytus", om.Org.Name)
	body := fmt.Sprintf("Open %s within 7 days to join %s as %s.", invitePath, om.Org.Name, inv.Role)

	if err := s.Store.CreateOrgInvite(c.Context(), inv, subject, body); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"invite":      inv,
		"invite_path": invitePath,
	})
}

func (s *Server) revokeOrgInvite(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	invID, err := uuid.Parse(c.Params("invId"))
	if err != nil {
		return errs.Validation.New("invalid invite id")
	}
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, mustAuth(c).UserID)
	if err != nil {
		return err
	}
	if !isOrgManager(om.Role) {
		return errs.Forbidden.New("only owners and admins can revoke invitations")
	}
	if err := s.Store.RevokeOrgInvite(c.Context(), orgID, invID); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (s *Server) redeemOrgInvite(c fiber.Ctx) error {
	var req struct {
		Token string `json:"token" validate:"required,min=10,max=128"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(strings.TrimSpace(req.Token)))
	orgID, role, err := s.Store.RedeemOrgInvite(c.Context(), hash[:], mustAuth(c).UserID)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"org_id": orgID, "role": role})
}

// --- org billing ---

func (s *Server) getOrgBilling(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, mustAuth(c).UserID)
	if err != nil {
		return err
	}
	if !isOrgManager(om.Role) {
		return errs.Forbidden.New("only owners and admins can view organization billing")
	}
	bal, err := s.OrgLedger.Balance(c.Context(), orgID)
	if err != nil {
		return err
	}
	entries, err := s.OrgLedger.History(c.Context(), orgID, 100)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"balance": bal, "entries": entries})
}

func (s *Server) fundOrgBilling(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	a := mustAuth(c)
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, a.UserID)
	if err != nil {
		return err
	}
	if om.Role != store.OrgRoleOwner {
		return errs.Forbidden.New("only organization owners can fund the wallet")
	}
	var req struct {
		AmountMicros int64  `json:"amount_micros" validate:"required,gt=0"`
		Note         string `json:"note" validate:"omitempty,max=200"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return err
	}
	bal, err := s.OrgLedger.Fund(c.Context(), orgID, a.UserID, req.AmountMicros, strings.TrimSpace(req.Note))
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"balance": bal})
}

// --- shared org files (encrypted with per-org key) ---

func (s *Server) listOrgFiles(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, mustAuth(c).UserID)
	if err != nil {
		return err
	}
	orgKey, err := s.openOrgKey(&om.Org)
	if err != nil {
		return err
	}
	defer crypto.Zero(orgKey)

	rows, err := s.Store.DB.Query(c.Context(), `
		SELECT id, user_id, parent_id, kind, wrapped_dek, server_wrapped_dek, ciphertext, s3_key, created_at, updated_at
		FROM objects WHERE org_id = $1 AND kind = 'file' ORDER BY created_at DESC`, orgID)
	if err != nil {
		return err
	}
	defer rows.Close()

	out := []fiber.Map{}
	for rows.Next() {
		var o store.Object
		if err := rows.Scan(&o.ID, &o.UserID, &o.ParentID, &o.Kind, &o.WrappedDEK, &o.ServerWrappedDEK,
			&o.Ciphertext, &o.S3Key, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return err
		}
		var meta fileMeta
		if err := vault.Open(orgKey, &o, &meta); err != nil {
			continue
		}
		out = append(out, fiber.Map{
			"id":         o.ID,
			"org_id":     orgID,
			"name":       meta.Name,
			"mime":       meta.Mime,
			"size":       meta.Size,
			"text":       meta.Text,
			"image":      meta.Image,
			"thumb":      meta.Thumb,
			"created_at": o.CreatedAt,
		})
	}
	return c.JSON(fiber.Map{"files": out})
}

func (s *Server) uploadOrgFile(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	a := mustAuth(c)
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, a.UserID)
	if err != nil {
		return err
	}
	fh, err := c.FormFile("file")
	if err != nil {
		return errs.Validation.New("missing file")
	}
	if fh.Size > int64(s.Config.MaxUploadBytes) {
		return errs.Validation.New("file exceeds maximum upload size")
	}
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, int64(s.Config.MaxUploadBytes)+1))
	if err != nil {
		return err
	}
	if len(data) > s.Config.MaxUploadBytes {
		return errs.Validation.New("file exceeds maximum upload size")
	}

	orgKey, err := s.openOrgKey(&om.Org)
	if err != nil {
		return err
	}
	defer crypto.Zero(orgKey)

	o, dek, err := vault.New(orgKey, nil, a.UserID, store.KindFile, uuid.NullUUID{})
	if err != nil {
		return err
	}
	defer crypto.Zero(dek)

	mimeType := fh.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	meta := fileMeta{
		Name:  fh.Filename,
		Mime:  mimeType,
		Size:  int64(len(data)),
		Image: strings.HasPrefix(mimeType, "image/"),
	}
	s3Key := fmt.Sprintf("o/%s/%s", orgID, o.ID)
	sealed, err := vault.SealBytes(dek, o.ID, data)
	if err != nil {
		return err
	}
	if err := s.Blobs.Put(c.Context(), s3Key, sealed); err != nil {
		return errs.Upstream.Wrap(err, "storage unavailable")
	}
	o.S3Key = null.StringFrom(s3Key)
	if o.Ciphertext, err = vault.Seal(dek, o.ID, meta); err != nil {
		return err
	}
	if _, err := s.Store.DB.Exec(c.Context(), `
		INSERT INTO objects (id, user_id, org_id, org_key_version, kind, wrapped_dek, ciphertext, s3_key)
		VALUES ($1, $2, $3, $4, 'file', $5, $6, $7)`,
		o.ID, a.UserID, orgID, om.Org.KeyVersion, o.WrappedDEK, o.Ciphertext, o.S3Key); err != nil {
		_ = s.Blobs.Delete(c.Context(), s3Key)
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"file": fiber.Map{
			"id":         o.ID,
			"org_id":     orgID,
			"name":       meta.Name,
			"mime":       meta.Mime,
			"size":       meta.Size,
			"image":      meta.Image,
			"created_at": time.Now().UTC(),
		},
	})
}

func (s *Server) readOrgFile(ctx context.Context, org *store.Organization, fileID uuid.UUID) (fileMeta, []byte, error) {
	var meta fileMeta
	var o store.Object
	err := s.Store.DB.QueryRow(ctx, `
		SELECT id, user_id, parent_id, kind, wrapped_dek, server_wrapped_dek, ciphertext, s3_key, created_at, updated_at
		FROM objects WHERE id = $1 AND org_id = $2 AND kind = 'file'`, fileID, org.ID,
	).Scan(&o.ID, &o.UserID, &o.ParentID, &o.Kind, &o.WrappedDEK, &o.ServerWrappedDEK,
		&o.Ciphertext, &o.S3Key, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return meta, nil, errs.NotFound.New("file not found")
	}
	orgKey, err := s.openOrgKey(org)
	if err != nil {
		return meta, nil, err
	}
	defer crypto.Zero(orgKey)

	dek, err := vault.DEK(orgKey, &o)
	if err != nil {
		return meta, nil, err
	}
	defer crypto.Zero(dek)
	if err := vault.OpenWithDEK(dek, &o, &meta); err != nil {
		return meta, nil, err
	}
	sealed, err := s.Blobs.Get(ctx, o.S3Key.ValueOrZero())
	if err != nil {
		return meta, nil, errs.Upstream.Wrap(err, "storage unavailable")
	}
	data, err := vault.OpenBytes(dek, o.ID, sealed)
	return meta, data, err
}

func (s *Server) downloadOrgFile(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	fileID, err := uuid.Parse(c.Params("fid"))
	if err != nil {
		return errs.Validation.New("invalid file id")
	}
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, mustAuth(c).UserID)
	if err != nil {
		return err
	}
	meta, data, err := s.readOrgFile(c.Context(), &om.Org, fileID)
	if err != nil {
		return err
	}
	c.Set("Content-Type", "application/octet-stream")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": meta.Name}))
	c.Set("Cache-Control", "private, no-store")
	return c.Send(data)
}

func (s *Server) deleteOrgFile(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	fileID, err := uuid.Parse(c.Params("fid"))
	if err != nil {
		return errs.Validation.New("invalid file id")
	}
	a := mustAuth(c)
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, a.UserID)
	if err != nil {
		return err
	}
	var ownerID uuid.UUID
	var s3Key null.String
	err = s.Store.DB.QueryRow(c.Context(), `SELECT user_id, s3_key FROM objects WHERE id = $1 AND org_id = $2 AND kind = 'file'`, fileID, orgID).Scan(&ownerID, &s3Key)
	if err != nil {
		return errs.NotFound.New("file not found")
	}
	if ownerID != a.UserID && !isOrgManager(om.Role) {
		return errs.Forbidden.New("only the uploader or org admins can delete this file")
	}
	if _, err := s.Store.DB.Exec(c.Context(), `DELETE FROM objects WHERE id = $1 AND org_id = $2`, fileID, orgID); err != nil {
		return err
	}
	if s3Key.Valid {
		_ = s.Blobs.Delete(c.Context(), s3Key.String)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
