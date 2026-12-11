package ebook

import (
	"fmt"
	"net/mail"
	"net/url"
	"strings"
)

type Config struct {
	APIKey     string            `env:"EBOOK_RESEND_API_KEY"`
	From       string            `env:"EBOOK_FROM"`
	SiteURL    string            `env:"EBOOK_SITE_URL" envDefault:"https://adytus.ai"`
	PDFKey     string            `env:"EBOOK_PDF_KEY"`
	PrivacyURL string            `env:"EBOOK_PRIVACY_URL"`
	TrialURL   string            `env:"EBOOK_POLAR_TRIAL_URL"`
	CaseURLs   map[string]string `env:"EBOOK_CASE_STUDIES" envSeparator:"," envKeyValSeparator:"="`
}

var industries = []string{"law", "accounting", "finance", "hr", "agency", "other"}

func (c Config) Validate() error {
	if c.APIKey == "" {
		return nil
	}
	if _, err := mail.ParseAddress(c.From); err != nil {
		return fmt.Errorf("EBOOK_FROM must be a verified sender address")
	}
	if strings.TrimSpace(c.PDFKey) == "" {
		return fmt.Errorf("EBOOK_PDF_KEY is required")
	}
	site, err := url.Parse(c.SiteURL)
	if err != nil || !isHTTPS(c.SiteURL) || strings.Trim(site.Path, "/") != "" ||
		site.RawQuery != "" || site.Fragment != "" {
		return fmt.Errorf("EBOOK_SITE_URL must be an HTTPS origin")
	}
	if !isHTTPS(c.PrivacyURL) {
		return fmt.Errorf("EBOOK_PRIVACY_URL must be an HTTPS URL")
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
