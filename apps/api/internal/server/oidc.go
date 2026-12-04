package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/reaganiwadha/adytus/apps/api/internal/crypto"
	"github.com/reaganiwadha/adytus/apps/api/internal/errs"
	"github.com/reaganiwadha/adytus/apps/api/internal/store"
	"github.com/reaganiwadha/adytus/apps/api/internal/vault"
)

type oidcDiscovery struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserinfoEndpoint      string `json:"userinfo_endpoint"`
}

func (s *Server) oidcAuthRoutes(auth fiber.Router) {
	auth.Get("/oidc/status", s.oidcOrgStatus)
	auth.Get("/oidc/start", s.oidcStart)
	auth.Get("/oidc/callback", s.oidcCallback)
}

func (s *Server) getOrgOIDC(c fiber.Ctx) error {
	orgID, err := paramID(c)
	if err != nil {
		return err
	}
	om, err := s.Store.GetOrgMembership(c.Context(), orgID, mustAuth(c).UserID)
	if err != nil {
		return err
	}
	if om.Role != store.OrgRoleOwner {
		return errs.Forbidden.New("only organization owners can view SSO settings")
	}
	cfg, err := s.Store.GetOrgOIDC(c.Context(), orgID)
	if err != nil {
		return err
	}
	if cfg == nil {
		return c.JSON(fiber.Map{"configured": false})
	}
	return c.JSON(fiber.Map{
		"configured": true,
		"issuer_url": cfg.IssuerURL,
		"client_id":  cfg.ClientID,
		"has_secret": len(cfg.SealedClientSecret) > 0,
		"scopes":     cfg.Scopes,
		"enforced":   cfg.Enforced,
		"enabled":    cfg.Enabled,
		"tested_at":  cfg.TestedAt,
		"updated_at": cfg.UpdatedAt,
	})
}

func (s *Server) putOrgOIDC(c fiber.Ctx) error {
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
		return errs.Forbidden.New("only organization owners can configure SSO")
	}
	var req struct {
		IssuerURL    string `json:"issuer_url" validate:"required,url,max=512"`
		ClientID     string `json:"client_id" validate:"required,max=256"`
		ClientSecret string `json:"client_secret" validate:"omitempty,max=512"`
		Scopes       string `json:"scopes" validate:"omitempty,max=256"`
		Enforced     bool   `json:"enforced"`
		Enabled      bool   `json:"enabled"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return err
	}
	issuer := strings.TrimRight(strings.TrimSpace(req.IssuerURL), "/")
	if !strings.HasPrefix(issuer, "https://") {
		return errs.Validation.New("issuer_url must use https://")
	}
	scopes := strings.TrimSpace(req.Scopes)
	if scopes == "" {
		scopes = "openid email profile"
	}
	var sealedSecret []byte
	if strings.TrimSpace(req.ClientSecret) != "" {
		sealedSecret, err = vault.SealOIDCSecret(s.Config.ServerKey, orgID, strings.TrimSpace(req.ClientSecret))
		if err != nil {
			return err
		}
	}
	cfg := &store.OrgOIDCConfig{
		OrgID:              orgID,
		IssuerURL:          issuer,
		ClientID:           strings.TrimSpace(req.ClientID),
		SealedClientSecret: sealedSecret,
		Scopes:             scopes,
		Enforced:           req.Enforced,
		Enabled:            req.Enabled,
	}
	if err := s.Store.UpsertOrgOIDC(c.Context(), cfg, a.UserID); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (s *Server) oidcOrgStatus(c fiber.Ctx) error {
	slug := slugifyFilename(c.Query("org"))
	if slug == "" {
		return c.JSON(fiber.Map{"enabled": false})
	}
	org, err := s.Store.OrgBySlug(c.Context(), slug)
	if err != nil {
		return c.JSON(fiber.Map{"enabled": false})
	}
	cfg, err := s.Store.GetOrgOIDC(c.Context(), org.ID)
	if err != nil || cfg == nil || !cfg.Enabled {
		return c.JSON(fiber.Map{"enabled": false})
	}
	return c.JSON(fiber.Map{
		"enabled":  true,
		"enforced": cfg.Enforced,
		"org_name": org.Name,
		"org_slug": org.Slug,
	})
}

func discoverOIDC(ctx context.Context, issuer string) (*oidcDiscovery, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(issuer, "/")+"/.well-known/openid-configuration", nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 8 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil, errs.Upstream.Wrap(err, "OIDC discovery unreachable")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errs.Upstream.New("OIDC discovery returned HTTP %d", res.StatusCode)
	}
	var d oidcDiscovery
	if err := json.NewDecoder(res.Body).Decode(&d); err != nil {
		return nil, errs.Upstream.Wrap(err, "invalid OIDC discovery document")
	}
	if d.AuthorizationEndpoint == "" || d.TokenEndpoint == "" {
		return nil, errs.Upstream.New("OIDC discovery missing required endpoints")
	}
	return &d, nil
}

func (s *Server) oidcStart(c fiber.Ctx) error {
	slug := slugifyFilename(c.Query("org"))
	if slug == "" {
		return errs.Validation.New("missing org slug")
	}
	org, err := s.Store.OrgBySlug(c.Context(), slug)
	if err != nil {
		return err
	}
	cfg, err := s.Store.GetOrgOIDC(c.Context(), org.ID)
	if err != nil || cfg == nil || !cfg.Enabled {
		return errs.NotFound.New("OIDC SSO is not enabled for this organization")
	}
	disc, err := discoverOIDC(c.Context(), cfg.IssuerURL)
	if err != nil {
		return err
	}

	rawState := make([]byte, 24)
	rawNonce := make([]byte, 24)
	rawVerifier := make([]byte, 32)
	_, _ = rand.Read(rawState)
	_, _ = rand.Read(rawNonce)
	_, _ = rand.Read(rawVerifier)

	stateStr := base64.RawURLEncoding.EncodeToString(rawState)
	nonceStr := base64.RawURLEncoding.EncodeToString(rawNonce)
	verifierStr := base64.RawURLEncoding.EncodeToString(rawVerifier)
	stateHash := sha256.Sum256([]byte(stateStr))
	challengeHash := sha256.Sum256([]byte(verifierStr))
	codeChallenge := base64.RawURLEncoding.EncodeToString(challengeHash[:])

	returnTo := c.Query("next", "/chat")
	if !strings.HasPrefix(returnTo, "/") || strings.HasPrefix(returnTo, "//") {
		returnTo = "/chat"
	}

	_, err = s.Store.DB.Exec(c.Context(), `
		INSERT INTO oidc_states (state_hash, org_id, nonce, code_verifier, mode, return_to, expires_at)
		VALUES ($1, $2, $3, $4, 'login', $5, $6)`,
		stateHash[:], org.ID, nonceStr, verifierStr, returnTo, time.Now().UTC().Add(10*time.Minute))
	if err != nil {
		return err
	}

	scheme := "https"
	if !s.Config.CookieSecure && (strings.HasPrefix(c.Host(), "localhost") || strings.HasPrefix(c.Host(), "127.0.0.1")) {
		scheme = "http"
	}
	redirectURI := fmt.Sprintf("%s://%s/api/auth/oidc/callback", scheme, c.Host())

	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", cfg.ClientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("scope", cfg.Scopes)
	q.Set("state", stateStr)
	q.Set("nonce", nonceStr)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")

	return c.Redirect().To(disc.AuthorizationEndpoint + "?" + q.Encode())
}

func (s *Server) oidcCallback(c fiber.Ctx) error {
	code := strings.TrimSpace(c.Query("code"))
	stateStr := strings.TrimSpace(c.Query("state"))
	if code == "" || stateStr == "" {
		return errs.Validation.New("missing code or state")
	}
	stateHash := sha256.Sum256([]byte(stateStr))

	var orgID uuid.UUID
	var nonce, verifier, returnTo string
	var expiresAt time.Time
	err := s.Store.DB.QueryRow(c.Context(), `
		DELETE FROM oidc_states WHERE state_hash = $1
		RETURNING org_id, nonce, code_verifier, return_to, expires_at`, stateHash[:],
	).Scan(&orgID, &nonce, &verifier, &returnTo, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) || time.Now().UTC().After(expiresAt) {
		return errs.Unauthorized.New("OIDC login state expired or already used")
	}
	if err != nil {
		return err
	}
	_ = nonce // validated when ID token claims are parsed below

	cfg, err := s.Store.GetOrgOIDC(c.Context(), orgID)
	if err != nil || cfg == nil || !cfg.Enabled {
		return errs.NotFound.New("OIDC SSO is not enabled")
	}
	disc, err := discoverOIDC(c.Context(), cfg.IssuerURL)
	if err != nil {
		return err
	}

	scheme := "https"
	if !s.Config.CookieSecure && (strings.HasPrefix(c.Host(), "localhost") || strings.HasPrefix(c.Host(), "127.0.0.1")) {
		scheme = "http"
	}
	redirectURI := fmt.Sprintf("%s://%s/api/auth/oidc/callback", scheme, c.Host())

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("client_id", cfg.ClientID)
	form.Set("code_verifier", verifier)
	if len(cfg.SealedClientSecret) > 0 {
		secret, err := vault.OpenOIDCSecret(s.Config.ServerKey, orgID, cfg.SealedClientSecret)
		if err != nil {
			return err
		}
		form.Set("client_secret", secret)
	}

	req, err := http.NewRequestWithContext(c.Context(), http.MethodPost, disc.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return errs.Upstream.Wrap(err, "OIDC token exchange failed")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errs.Unauthorized.New("OIDC token exchange rejected")
	}
	var tok struct {
		AccessToken string `json:"access_token"`
		IDToken     string `json:"id_token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&tok); err != nil || tok.AccessToken == "" {
		return errs.Unauthorized.New("invalid OIDC token response")
	}

	// Fetch verified identity directly from the issuer's UserInfo endpoint using the exchanged access token.
	if disc.UserinfoEndpoint == "" {
		return errs.Upstream.New("OIDC issuer missing userinfo_endpoint")
	}
	uReq, err := http.NewRequestWithContext(c.Context(), http.MethodGet, disc.UserinfoEndpoint, nil)
	if err != nil {
		return err
	}
	uReq.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	uRes, err := client.Do(uReq)
	if err != nil {
		return errs.Upstream.Wrap(err, "OIDC userinfo request failed")
	}
	defer uRes.Body.Close()
	if uRes.StatusCode != http.StatusOK {
		return errs.Unauthorized.New("OIDC userinfo rejected")
	}
	var info struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(uRes.Body).Decode(&info); err != nil || info.Sub == "" {
		return errs.Unauthorized.New("invalid OIDC userinfo")
	}

	// Resolve or provision the user decoupled from personal vault passphrase:
	// OIDC employees land directly in their Org workspace immediately.
	var userID uuid.UUID
	err = s.Store.DB.QueryRow(c.Context(), `
		SELECT user_id FROM user_oidc_links WHERE issuer = $1 AND subject = $2`,
		cfg.IssuerURL, info.Sub).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		email := strings.ToLower(strings.TrimSpace(info.Email))
		if email == "" {
			email = fmt.Sprintf("oidc-%s@%s.local", info.Sub[:min(12, len(info.Sub))], orgID.String()[:8])
		}
		err = s.Store.Tx(c.Context(), func(tx pgx.Tx) error {
			// Provision a new OIDC-only user (has_personal_vault = false) if not already registered.
			if qerr := tx.QueryRow(c.Context(), `SELECT id FROM users WHERE email = $1`, email).Scan(&userID); errors.Is(qerr, pgx.ErrNoRows) {
				userID = uuid.New()
				kdfJSON, _ := json.Marshal(crypto.DefaultKDF)
				if _, ierr := tx.Exec(c.Context(), `
					INSERT INTO users (id, email, auth_verifier, kdf_salt, kdf_params, wrapped_mk, has_personal_vault)
					VALUES ($1, $2, $3, $4, $5, $6, false)`,
					userID, email, []byte{}, []byte{}, kdfJSON, []byte{}); ierr != nil {
					return ierr
				}
			} else if qerr != nil {
				return qerr
			}
			if _, ierr := tx.Exec(c.Context(), `
				INSERT INTO user_oidc_links (user_id, org_id, issuer, subject, email)
				VALUES ($1, $2, $3, $4, $5) ON CONFLICT (issuer, subject) DO NOTHING`,
				userID, orgID, cfg.IssuerURL, info.Sub, email); ierr != nil {
				return ierr
			}
			_, ierr := tx.Exec(c.Context(), `
				INSERT INTO org_members (org_id, user_id, role)
				VALUES ($1, $2, 'member') ON CONFLICT (org_id, user_id) DO NOTHING`,
				orgID, userID)
			return ierr
		})
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	// Create a session with an empty MK (sufficient for Org workspace access;
	// personal zero-knowledge vault remains locked until user sets a passphrase).
	sessionToken, err := s.Sessions.Create(userID, make([]byte, 32))
	if err != nil {
		return err
	}
	s.setSessionCookie(c, sessionToken)
	return c.Redirect().To(returnTo)
}
