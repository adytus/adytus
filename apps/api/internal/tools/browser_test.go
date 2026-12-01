package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestOpenPageTool(t *testing.T) {
	worker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/open" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected page reader request: %s %s", r.Method, r.URL.Path)
		}
		var in struct{ URL string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.URL != "https://example.com/start" {
			t.Errorf("unexpected input: %+v, %v", in, err)
		}
		_ = json.NewEncoder(w).Encode(Page{URL: "https://example.com/final", Title: "Example", Text: strings.Repeat("a", 5000)})
	}))
	defer worker.Close()
	reg, err := NewRegistry(nil, nil, nil, NewBrowser(worker.URL, "test-token"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(reg.Enabled(nil), OpenPage) || slices.Contains(reg.Enabled(map[string]bool{OpenPage: false}), OpenPage) {
		t.Fatal("page reader must be enabled by default and support opt-out")
	}
	var steps []Step
	tool := reg.Tools([]string{OpenPage}, func(s Step) { steps = append(steps, s) })[0].(*observed)
	out, err := tool.InvokableRun(context.Background(), `{"url":"https://example.com/start"}`)
	var page Page
	if err != nil || json.Unmarshal([]byte(out), &page) != nil || page.URL != "https://example.com/final" || len(page.Text) != 5000 {
		t.Fatalf("invalid model result: %v, URL %q, %d characters", err, page.URL, len(page.Text))
	}
	if len(steps) != 2 || !steps[1].Done || steps[1].Tool != OpenPage {
		t.Fatal("expected the page read to be reported in chat")
	}
	for _, raw := range []string{"file:///etc/passwd", "https://example.com:9000", "https://user@example.com", "/path"} {
		if _, err := NewBrowser(worker.URL, "test-token").Open(context.Background(), raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}
