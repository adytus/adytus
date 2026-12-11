package ebook

import (
	"fmt"
	"net/mail"
	"net/url"
	"strings"

	"github.com/reaganiwadha/adytus/apps/api/internal/blob"
)

type Config struct {
	APIKey     string            `env:"EBOOK_RESEND_API_KEY"`
	From       string            `env:"EBOOK_FROM"`
	SiteURL    string            `env:"EBOOK_SITE_URL" envDefault:"https://adytus.ai"`
	PDFKey     string            `env:"EBOOK_PDF_KEY"`
	R2Endpoint string            `env:"EBOOK_R2_ENDPOINT"`
	R2Bucket   string            `env:"EBOOK_R2_BUCKET"`
	R2KeyID    string            `env:"EBOOK_R2_ACCESS_KEY_ID"`
	R2Secret   string            `env:"EBOOK_R2_SECRET_ACCESS_KEY"`
	PrivacyURL string            `env:"EBOOK_PRIVACY_URL"`
	TrialURL   string            `env:"EBOOK_POLAR_TRIAL_URL"`
	CaseURLs   map[string]string `env:"EBOOK_CASE_STUDIES" envSeparator:"," envKeyValSeparator:"="`
}

func (c Config) PDFStorage(defaultStorage blob.Store) (blob.Store, error) {
	if c.R2Endpoint == "" && c.R2Bucket == "" && c.R2KeyID == "" && c.R2Secret == "" {
		return defaultStorage, nil
	}
	endpoint, err := url.Parse(c.R2Endpoint)
	if err != nil || !isHTTPS(c.R2Endpoint) || !strings.HasSuffix(endpoint.Hostname(), ".r2.cloudflarestorage.com") ||
		strings.Trim(endpoint.Path, "/") != "" || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return nil, fmt.Errorf("EBOOK_R2_ENDPOINT must be the HTTPS Cloudflare R2 S3 endpoint")
	}
	if c.R2Bucket == "" || c.R2KeyID == "" || c.R2Secret == "" {
		return nil, fmt.Errorf("EBOOK_R2_BUCKET, EBOOK_R2_ACCESS_KEY_ID, and EBOOK_R2_SECRET_ACCESS_KEY are required for R2")
	}
	return blob.OpenR2(c.R2Endpoint, c.R2KeyID, c.R2Secret, c.R2Bucket)
}

var industries = []string{"law", "accounting", "finance", "hr", "agency", "other"}

func (c Config) Validate() error {
	if c.APIKey == "" {
		return nil
	}
	if _, err := mail.ParseAddress(c.From); err != nil {
		return fmt.Errorf("EBOOK_FROM must be a verified sender address")
	}
	site, err := url.Parse(c.SiteURL)
	if err != nil || !isHTTPS(c.SiteURL) || strings.Trim(site.Path, "/") != "" ||
		site.RawQuery != "" || site.Fragment != "" {
		return fmt.Errorf("EBOOK_SITE_URL must be an HTTPS origin")
	}
	trial, err := url.Parse(c.TrialURL)
	if err != nil || !isHTTPS(c.TrialURL) || (trial.Hostname() != "polar.sh" && !strings.HasSuffix(trial.Hostname(), ".polar.sh")) {
		return fmt.Errorf("EBOOK_POLAR_TRIAL_URL must be an HTTPS Polar checkout URL")
	}
	for _, industry := range industries {
		if !isHTTPS(c.CaseURLs[industry]) {
			return fmt.Errorf("EBOOK_CASE_STUDIES requires an HTTPS URL for %s", industry)
		}
	}
	return nil
}

func isHTTPS(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil
}
