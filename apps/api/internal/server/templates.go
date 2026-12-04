package server

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/reaganiwadha/adytus/apps/api/internal/crypto"
	"github.com/reaganiwadha/adytus/apps/api/internal/errs"
	"github.com/reaganiwadha/adytus/apps/api/internal/store"
	"github.com/reaganiwadha/adytus/apps/api/internal/vault"
)

type templateBody struct {
	Name         string      `json:"name"`
	Description  string      `json:"description,omitempty"`
	Instructions string      `json:"instructions"`
	FileIDs      []uuid.UUID `json:"file_ids,omitempty"`
}

func (s *Server) listTemplates(c fiber.Ctx) error {
	a := mustAuth(c)
	var orgNull uuid.NullUUID
	var parentKey []byte
	var zeroKey bool

	if rawOrg := strings.TrimSpace(c.Query("org_id")); rawOrg != "" {
		oid, err := uuid.Parse(rawOrg)
		if err != nil {
			return errs.Validation.New("invalid org_id")
		}
		om, err := s.Store.GetOrgMembership(c.Context(), oid, a.UserID)
		if err != nil {
			return err
		}
		orgKey, err := s.openOrgKey(&om.Org)
		if err != nil {
			return err
		}
		parentKey = orgKey
		zeroKey = true
		orgNull = uuid.NullUUID{UUID: oid, Valid: true}
	} else {
		parentKey = a.MK
	}
	if zeroKey {
		defer crypto.Zero(parentKey)
	}

	rows, err := s.Store.ListTemplates(c.Context(), a.UserID, orgNull)
	if err != nil {
		return err
	}
	out := make([]fiber.Map, 0, len(rows))
	for _, r := range rows {
		var body templateBody
		if err := vault.OpenTemplate(parentKey, r.ID, r.WrappedDEK, r.Ciphertext, &body); err != nil {
			continue
		}
		var oid any
		if r.OrgID.Valid {
			oid = r.OrgID.UUID
		}
		out = append(out, fiber.Map{
			"id":           r.ID,
			"org_id":       oid,
			"name":         body.Name,
			"description":  body.Description,
			"instructions": body.Instructions,
			"file_ids":     body.FileIDs,
			"created_at":   r.CreatedAt,
			"updated_at":   r.UpdatedAt,
		})
	}
	return c.JSON(fiber.Map{"templates": out})
}

func (s *Server) createTemplate(c fiber.Ctx) error {
	var req struct {
		OrgID        *uuid.UUID  `json:"org_id"`
		Name         string      `json:"name" validate:"required,min=1,max=100"`
		Description  string      `json:"description" validate:"omitempty,max=300"`
		Instructions string      `json:"instructions" validate:"required,min=1,max=8000"`
		FileIDs      []uuid.UUID `json:"file_ids" validate:"max=5"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return err
	}
	a := mustAuth(c)
	var parentKey []byte
	var orgNull uuid.NullUUID
	var keyVer *int
	var zeroKey bool

	if req.OrgID != nil {
		om, err := s.Store.GetOrgMembership(c.Context(), *req.OrgID, a.UserID)
		if err != nil {
			return err
		}
		if !isOrgManager(om.Role) {
			return errs.Forbidden.New("only org owners and admins can create org templates")
		}
		orgKey, err := s.openOrgKey(&om.Org)
		if err != nil {
			return err
		}
		parentKey = orgKey
		zeroKey = true
		orgNull = uuid.NullUUID{UUID: *req.OrgID, Valid: true}
		kv := om.Org.KeyVersion
		keyVer = &kv
	} else {
		if len(a.MK) == 0 {
			return errs.Forbidden.New("personal vault required to save personal templates")
		}
		parentKey = a.MK
	}
	if zeroKey {
		defer crypto.Zero(parentKey)
	}

	id := uuid.New()
	body := templateBody{
		Name:         strings.TrimSpace(req.Name),
		Description:  strings.TrimSpace(req.Description),
		Instructions: strings.TrimSpace(req.Instructions),
		FileIDs:      req.FileIDs,
	}
	wrappedDEK, ct, err := vault.SealTemplate(parentKey, id, body)
	if err != nil {
		return err
	}
	row := &store.TemplateRow{
		ID:            id,
		UserID:        a.UserID,
		OrgID:         orgNull,
		WrappedDEK:    wrappedDEK,
		OrgKeyVersion: keyVer,
		Ciphertext:    ct,
	}
	if err := s.Store.InsertTemplate(c.Context(), row); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"template": fiber.Map{
			"id":           row.ID,
			"org_id":       req.OrgID,
			"name":         body.Name,
			"description":  body.Description,
			"instructions": body.Instructions,
			"file_ids":     body.FileIDs,
			"created_at":   row.CreatedAt,
			"updated_at":   row.UpdatedAt,
		},
	})
}

func (s *Server) deleteTemplate(c fiber.Ctx) error {
	id, err := paramID(c)
	if err != nil {
		return err
	}
	a := mustAuth(c)
	row, err := s.Store.GetTemplate(c.Context(), id)
	if err != nil {
		return err
	}
	if row.OrgID.Valid {
		om, err := s.Store.GetOrgMembership(c.Context(), row.OrgID.UUID, a.UserID)
		if err != nil {
			return err
		}
		if !isOrgManager(om.Role) {
			return errs.Forbidden.New("only org owners and admins can delete org templates")
		}
	} else if row.UserID != a.UserID {
		return errs.NotFound.New("template not found")
	}
	if err := s.Store.DeleteTemplate(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// loadTemplateForChat validates access and decrypts a personal or org template.
func (s *Server) loadTemplateForChat(ctx context.Context, a *authCtx, tplID uuid.UUID) (templateBody, *store.Organization, error) {
	var body templateBody
	row, err := s.Store.GetTemplate(ctx, tplID)
	if err != nil {
		return body, nil, err
	}
	if row.OrgID.Valid {
		om, err := s.Store.GetOrgMembership(ctx, row.OrgID.UUID, a.UserID)
		if err != nil {
			return body, nil, err
		}
		orgKey, err := s.openOrgKey(&om.Org)
		if err != nil {
			return body, nil, err
		}
		defer crypto.Zero(orgKey)
		if err := vault.OpenTemplate(orgKey, row.ID, row.WrappedDEK, row.Ciphertext, &body); err != nil {
			return body, nil, err
		}
		return body, &om.Org, nil
	}
	if row.UserID != a.UserID {
		return body, nil, errs.NotFound.New("template not found")
	}
	if err := vault.OpenTemplate(a.MK, row.ID, row.WrappedDEK, row.Ciphertext, &body); err != nil {
		return body, nil, err
	}
	return body, nil, nil
}
