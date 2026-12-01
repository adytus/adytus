package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Browser struct {
	endpoint string
	token    string
	client   *http.Client
}

type Page struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}

const pageTextLimit = 12_000

func NewBrowser(baseURL, token string) *Browser {
	return &Browser{
		endpoint: strings.TrimRight(baseURL, "/") + "/open",
		token:    token,
		client: &http.Client{
			Timeout: 28 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func publicWebURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && len(raw) <= 2048 && u.Hostname() != "" && u.User == nil &&
		((u.Scheme == "http" && (u.Port() == "" || u.Port() == "80")) ||
			(u.Scheme == "https" && (u.Port() == "" || u.Port() == "443")))
}

func (b *Browser) Open(ctx context.Context, raw string) (Page, error) {
	if !publicWebURL(raw) {
		return Page{}, errors.New("expected a public HTTP or HTTPS URL")
	}
	body, _ := json.Marshal(map[string]string{"url": raw})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.endpoint, bytes.NewReader(body))
	if err != nil {
		return Page{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+b.token)
	resp, err := b.client.Do(req)
	if err != nil {
		return Page{}, errors.New("page reader unavailable or timed out")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Page{}, fmt.Errorf("page reader could not open the page (status %d)", resp.StatusCode)
	}
	const maxResponse = 96 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	var page Page
	if err != nil || len(data) > maxResponse || json.Unmarshal(data, &page) != nil || !publicWebURL(page.URL) {
		return Page{}, errors.New("invalid page reader response")
	}
	if len([]rune(page.Text)) > pageTextLimit {
		page.Text = truncate(page.Text, pageTextLimit)
		page.Truncated = true
	}
	page.Title = truncate(page.Title, 400)
	return page, nil
}
