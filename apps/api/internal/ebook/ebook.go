// Package ebook handles the public ebook campaign and its email queue.
package ebook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net"
	"net/http"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/net/idna"

	"github.com/reaganiwadha/adytus/apps/api/internal/blob"
)

const consentVersion = "ebook-security-updates-v1"

var countryCode = regexp.MustCompile(`^[A-Z]{2}$`)

type signup struct {
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	Industry  string `json:"industry"`
	Team      string `json:"teamSize"`
	Concern   string `json:"concern"`
	Language  string `json:"language"`
	Source    string `json:"utmSource"`
	Campaign  string `json:"utmCampaign"`
	Consent   bool   `json:"consent"`
}

func (s *signup) validate() bool {
	s.FirstName = strings.TrimSpace(s.FirstName)
	s.Source = strings.TrimSpace(s.Source)
	s.Campaign = strings.TrimSpace(s.Campaign)
	return cleanText(s.FirstName, 80) && s.FirstName != "" &&
		slices.Contains(industries, s.Industry) &&
		slices.Contains([]string{"1-5", "6-20", "21-50", "51-200", "200+"}, s.Team) &&
		slices.Contains([]string{"", "staff-ai", "ransomware", "quantum", "client-compliance"}, s.Concern) &&
		slices.Contains([]string{"en", "ja"}, s.Language) &&
		cleanText(s.Source, 160) && cleanText(s.Campaign, 160)
}

func emailDomain(email string) (string, bool) {
	addr, err := mail.ParseAddress(email)
	separator := strings.LastIndexByte(email, '@')
	if err != nil || addr.Address != email || separator < 1 || separator > 64 {
		return "", false
	}
	domain, err := idna.Lookup.ToASCII(email[separator+1:])
	return domain, err == nil && strings.Contains(domain, ".") && !strings.HasSuffix(domain, ".") &&
		separator+1+len(domain) <= 254
}

type mailResolver interface {
	LookupMX(context.Context, string) ([]*net.MX, error)
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

func acceptsMail(ctx context.Context, resolver mailResolver, domain string) (bool, error) {
	records, err := resolver.LookupMX(ctx, domain+".")
	if len(records) > 0 {
		return slices.ContainsFunc(records, func(record *net.MX) bool { return record.Host != "." }), nil
	}
	var dnsErr *net.DNSError
	if err != nil && (!errors.As(err, &dnsErr) || !dnsErr.IsNotFound) {
		return false, err
	}
	// SMTP treats an address record as an implicit mail exchanger when there is no MX.
	addresses, err := resolver.LookupIPAddr(ctx, domain+".")
	if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
		return false, nil
	}
	return len(addresses) > 0, err
}

func cleanText(value string, max int) bool {
	return len([]rune(value)) <= max && strings.IndexFunc(value, unicode.IsControl) == -1
}

type Campaign struct {
	cfg    Config
	db     *pgxpool.Pool
	blobs  blob.Store
	client *http.Client
	wake   chan struct{}
}

func New(cfg Config, db *pgxpool.Pool, blobs blob.Store) *Campaign {
	return &Campaign{cfg: cfg, db: db, blobs: blobs,
		client: &http.Client{Timeout: 10 * time.Second}, wake: make(chan struct{}, 1)}
}

func (a *Campaign) Register(group fiber.Router) {
	group.Use(func(c fiber.Ctx) error {
		c.Set("Cache-Control", "private, no-store")
		c.Set("Referrer-Policy", "no-referrer")
		c.Set("X-Robots-Tag", "noindex, nofollow")
		return c.Next()
	})
	group.Post("/signup", limiter.New(limiter.Config{
		Max: 10, Expiration: time.Minute, KeyGenerator: visitorIP,
	}), a.register)
	group.Get("/privacy", func(c fiber.Ctx) error {
		if !isHTTPS(a.cfg.PrivacyURL) {
			return fiber.ErrServiceUnavailable
		}
		return c.Redirect().To(a.cfg.PrivacyURL)
	})
	group.Get("/download/:token", a.download)
	group.Get("/unsubscribe/:token", a.unsubscribePage)
	group.Post("/unsubscribe/:token", a.unsubscribe)
}

func visitorIP(c fiber.Ctx) string {
	// Vercel supplies this header on the hosted web entry point.
	if ip := net.ParseIP(c.Get("X-Vercel-Forwarded-For")); ip != nil {
		return ip.String()
	}
	return c.IP()
}

func (a *Campaign) register(c fiber.Ctx) error {
	if a.cfg.PDFKey == "" {
		return fiber.ErrServiceUnavailable
	}
	var lead signup
	if len(c.Body()) > 4096 || !strings.EqualFold(strings.TrimSpace(strings.Split(c.Get("Content-Type"), ";")[0]), "application/json") ||
		json.Unmarshal(c.Body(), &lead) != nil || !lead.validate() {
		return fiber.ErrBadRequest
	}
	lead.Email = strings.ToLower(strings.TrimSpace(lead.Email))
	domain, valid := emailDomain(lead.Email)
	if !valid {
		return fiber.ErrUnprocessableEntity
	}
	dnsCtx, cancel := context.WithTimeout(c.Context(), 4*time.Second)
	defer cancel()
	valid, err := acceptsMail(dnsCtx, net.DefaultResolver, domain)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "email domain lookup unavailable")
	}
	if !valid {
		return fiber.ErrUnprocessableEntity
	}
	pdf, err := a.readPDF(c.Context())
	if err != nil {
		slog.Error("read private ebook PDF", "err", err)
		return fiber.ErrServiceUnavailable
	}
	country := c.Get("X-Vercel-IP-Country")
	if !countryCode.MatchString(country) {
		country = ""
	}
	// Track served PDFs on the existing lead. Only the first signup sets
	// consent and attribution and creates follow-up jobs.
	_, err = a.db.Exec(c.Context(), `
		WITH lead AS (
			INSERT INTO ebook_leads (id, email, first_name, industry, team_size, concern,
				language, utm_source, utm_campaign, country, consent_at, consent_version,
				download_token, unsubscribe_token, download_count, last_downloaded_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10, CASE WHEN $11 THEN now() END,
				CASE WHEN $11 THEN $12::text END,$13,$14,1,now())
			ON CONFLICT (email) DO UPDATE SET
				download_count = ebook_leads.download_count + 1,
				last_downloaded_at = GREATEST(ebook_leads.last_downloaded_at, EXCLUDED.last_downloaded_at)
			RETURNING id, signed_up_at, consent_at
		)
		INSERT INTO ebook_mail (lead_id, day, due_at)
		SELECT id, day, signed_up_at + day * interval '24 hours'
		FROM lead CROSS JOIN (VALUES (3), (7)) AS schedule(day)
		WHERE id = $1 AND consent_at IS NOT NULL`,
		uuid.New(), lead.Email, lead.FirstName, lead.Industry, lead.Team, lead.Concern,
		lead.Language, lead.Source, lead.Campaign, country, lead.Consent, consentVersion, uuid.New(), uuid.New())
	if err != nil {
		slog.Error("queue ebook signup", "err", err)
		return fiber.ErrInternalServerError
	}
	select {
	case a.wake <- struct{}{}:
	default:
	}
	return sendPDF(c, pdf)
}

func (a *Campaign) download(c fiber.Ctx) error {
	token, err := uuid.Parse(c.Params("token"))
	if err != nil || a.cfg.PDFKey == "" {
		return fiber.ErrNotFound
	}
	var exists bool
	if err := a.db.QueryRow(c.Context(),
		`SELECT EXISTS (SELECT 1 FROM ebook_leads WHERE download_token = $1)`, token).Scan(&exists); err != nil {
		slog.Error("look up ebook download", "err", err)
		return fiber.ErrInternalServerError
	}
	if !exists {
		return fiber.ErrNotFound
	}
	pdf, err := a.readPDF(c.Context())
	if err != nil {
		slog.Error("read private ebook PDF", "err", err)
		return fiber.ErrServiceUnavailable
	}
	if c.Method() == fiber.MethodGet {
		tag, err := a.db.Exec(c.Context(), `
			UPDATE ebook_leads SET download_count = download_count + 1,
				last_downloaded_at = GREATEST(last_downloaded_at, now())
			WHERE download_token = $1`, token)
		if err != nil {
			slog.Error("record ebook download", "err", err)
			return fiber.ErrInternalServerError
		}
		if tag.RowsAffected() == 0 {
			return fiber.ErrNotFound
		}
	}
	return sendPDF(c, pdf)
}

func sendPDF(c fiber.Ctx, pdf []byte) error {
	c.Set("X-Content-Type-Options", "nosniff")
	c.Attachment("adytus-2027-security-playbook.pdf")
	c.Set("Content-Type", "application/pdf")
	return c.Send(pdf)
}

func (a *Campaign) unsubscribePage(c fiber.Ctx) error {
	token, err := uuid.Parse(c.Params("token"))
	if err != nil {
		return fiber.ErrNotFound
	}
	var lang string
	err = a.db.QueryRow(c.Context(), `SELECT language FROM ebook_leads WHERE unsubscribe_token = $1`, token).Scan(&lang)
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.ErrNotFound
	}
	if err != nil {
		slog.Error("look up ebook unsubscribe", "err", err)
		return fiber.ErrInternalServerError
	}
	return renderUnsubscribe(c, lang, false)
}

func (a *Campaign) unsubscribe(c fiber.Ctx) error {
	token, err := uuid.Parse(c.Params("token"))
	if err != nil {
		return fiber.ErrNotFound
	}
	var lang string
	err = a.db.QueryRow(c.Context(), `
		UPDATE ebook_leads SET unsubscribed_at = COALESCE(unsubscribed_at, now())
		WHERE unsubscribe_token = $1 RETURNING language`, token).Scan(&lang)
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.ErrNotFound
	}
	if err != nil {
		slog.Error("unsubscribe ebook lead", "err", err)
		return fiber.ErrInternalServerError
	}
	if c.FormValue("List-Unsubscribe") == "One-Click" {
		return c.SendStatus(fiber.StatusNoContent)
	}
	return renderUnsubscribe(c, lang, true)
}

var unsubscribeHTML = template.Must(template.New("unsubscribe").Parse(`<!doctype html>
<html lang="{{.Lang}}"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title><style>body{background:#f2f0ea;color:#142624;font:1rem/1.5 system-ui;margin:10vh auto;padding:1.5rem;max-width:36rem}
button{background:#164844;color:#fff;border:0;padding:.8rem 1.2rem;border-radius:.35rem;font:inherit;cursor:pointer}</style>
<main><h1>{{.Title}}</h1>{{if .Action}}<form method="post"><button>{{.Action}}</button></form>{{end}}</main></html>`))

func renderUnsubscribe(c fiber.Ctx, lang string, done bool) error {
	title, action := "Unsubscribe from Adytus updates?", "Unsubscribe"
	if lang == "ja" {
		title, action = "Adytusからのお知らせの配信を停止しますか？", "配信を停止する"
	}
	if done {
		title, action = "You’ve unsubscribed from Adytus updates.", ""
		if lang == "ja" {
			title = "Adytusからのお知らせの配信を停止しました。"
		}
	}
	var page bytes.Buffer
	if err := unsubscribeHTML.Execute(&page, struct{ Lang, Title, Action string }{lang, title, action}); err != nil {
		return err
	}
	return c.Type("html", "utf-8").Send(page.Bytes())
}

func (a *Campaign) readPDF(ctx context.Context) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pdf, err := a.blobs.Get(ctx, a.cfg.PDFKey)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return nil, errors.New("campaign object is not a PDF")
	}
	return pdf, nil
}
