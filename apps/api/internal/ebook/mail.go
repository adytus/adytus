package ebook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type job struct {
	leadID uuid.UUID
	day    int
}

type recipient struct {
	email, name, industry, language string
	download, unsubscribe           uuid.UUID
}

type message struct {
	From    string            `json:"from"`
	To      []string          `json:"to"`
	Subject string            `json:"subject"`
	Text    string            `json:"text"`
	Headers map[string]string `json:"headers,omitempty"`
}

func (a *Campaign) Run(ctx context.Context) {
	if a.cfg.APIKey == "" {
		return
	}
	for ctx.Err() == nil {
		worked, err := a.sendNext(ctx)
		wait := 5 * time.Second
		if err != nil && ctx.Err() == nil {
			slog.Error("ebook email worker", "err", err)
		} else if worked {
			wait = 500 * time.Millisecond
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
		case <-timer.C:
		case <-a.wake:
		}
		timer.Stop()
	}
}

func (a *Campaign) sendNext(ctx context.Context) (bool, error) {
	var next job
	var expired bool
	// Lease the job before contacting Resend. Limit uncertain retries to less
	// than the provider's 24-hour idempotency window.
	err := a.db.QueryRow(ctx, `
		WITH next AS (
			SELECT m.lead_id, m.day FROM ebook_mail m JOIN ebook_leads l ON l.id = m.lead_id
			WHERE m.sent_at IS NULL AND m.failed_at IS NULL AND m.due_at <= now()
			AND (m.day = 0 OR (l.consent_at IS NOT NULL AND l.unsubscribed_at IS NULL AND EXISTS (
				SELECT 1 FROM ebook_mail delivery
				WHERE delivery.lead_id = m.lead_id AND delivery.day = 0 AND delivery.sent_at IS NOT NULL
			)))
			ORDER BY m.due_at, m.lead_id, m.day LIMIT 1 FOR UPDATE OF m SKIP LOCKED
		)
		UPDATE ebook_mail m
		SET first_attempt_at = COALESCE(m.first_attempt_at, now()), due_at = now() + interval '5 minutes',
			failed_at = CASE WHEN m.first_attempt_at < now() - interval '23 hours' THEN now() END
		FROM next WHERE m.lead_id = next.lead_id AND m.day = next.day
		RETURNING m.lead_id, m.day, m.failed_at IS NOT NULL`).Scan(&next.leadID, &next.day, &expired)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if expired {
		return true, fmt.Errorf("ebook day %d exceeded the email retry window", next.day)
	}
	return true, a.deliver(ctx, next)
}

func (a *Campaign) deliver(ctx context.Context, j job) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	var r recipient
	// Serialize with unsubscribe and recheck consent immediately before sending.
	err = tx.QueryRow(ctx, `
		SELECT email, first_name, industry, language, download_token, unsubscribe_token
		FROM ebook_leads WHERE id = $1
		AND ($2::smallint = 0 OR (consent_at IS NOT NULL AND unsubscribed_at IS NULL))
		FOR UPDATE`, j.leadID, j.day).Scan(&r.email, &r.name, &r.industry, &r.language, &r.download, &r.unsubscribe)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := a.send(ctx, j, a.compose(j.day, r)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE ebook_mail SET sent_at = now() WHERE lead_id = $1 AND day = $2`,
		j.leadID, j.day); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (a *Campaign) send(ctx context.Context, j job, msg message) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.cfg.APIKey)
	req.Header.Set("Idempotency-Key", fmt.Sprintf("ebook-2027/%s/%d", j.leadID, j.day))
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Resend returned HTTP %d for ebook day %d", resp.StatusCode, j.day)
	}
	return nil
}

func (a *Campaign) compose(day int, r recipient) message {
	base := strings.TrimRight(a.cfg.SiteURL, "/") + "/api/ebook/"
	m := message{From: a.cfg.From, To: []string{r.email}}
	greeting := "Hi " + r.name + ","
	if r.language == "ja" {
		greeting = r.name + " 様"
	}
	switch day {
	case 0:
		m.Subject = "Your 2027 Security Playbook"
		m.Text = "Thanks for requesting the 2027 Security Playbook. Download your PDF below.\n\n"
		if r.language == "ja" {
			m.Subject = "2027年版セキュリティ・プレイブック"
			m.Text = "お申し込みありがとうございます。以下のリンクからPDF（英語版）をダウンロードできます。\n\n"
		}
		m.Text += base + "download/" + r.download.String()
	case 3:
		m.Subject = "A security case study for your team"
		m.Text = "Here’s a case study selected for the industry you shared with us.\n\n"
		if r.language == "ja" {
			m.Subject = "貴社の業界に合わせたセキュリティ事例"
			m.Text = "ご登録いただいた業界に合わせて、セキュリティの事例をご紹介します。\n\n"
		}
		m.Text += a.cfg.CaseURLs[r.industry]
	case 7:
		m.Subject = "Try Adytus for two weeks"
		m.Text = "Try Adytus, a private AI workspace, with a two-week trial. Start your trial on Polar below.\n\n"
		if r.language == "ja" {
			m.Subject = "Adytusを2週間お試しください"
			m.Text = "プライベートAIワークスペースのAdytusを2週間お試しいただけます。以下のPolarリンクからお申し込みください。\n\n"
		}
		m.Text += a.cfg.TrialURL
	}
	if day != 0 {
		unsubscribe := base + "unsubscribe/" + r.unsubscribe.String()
		label := "Unsubscribe from Adytus updates"
		if r.language == "ja" {
			label = "Adytusからのお知らせの配信を停止"
		}
		m.Text += "\n\n" + label + "\n" + unsubscribe
		m.Headers = map[string]string{
			"List-Unsubscribe":      "<" + unsubscribe + ">",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		}
	}
	m.Text = greeting + "\n\n" + m.Text + "\n\nAdytus"
	return m
}
