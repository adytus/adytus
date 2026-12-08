package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestBackofficeRecordedUsage(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	first := e.signup("first@example.com")["user"].(map[string]any)["id"].(string)
	second := e.signup("second@example.com")["user"].(map[string]any)["id"].(string)
	paths := []string{"/overview", "/directory", "/users/" + first, "/users/" + first + "/usage"}
	for _, path := range paths {
		e.must(404, "GET", "/api/backoffice"+path, nil)
	}
	e.makeAdmin("second@example.com")

	// Keep the fixture away from midnight and from the live overview's cutoff.
	end := time.Now().UTC().Truncate(time.Microsecond)
	boundary := end.AddDate(0, 0, -30)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := e.pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO organizations(id, name, slug, wrapped_org_key)
		VALUES ('10000000-0000-0000-0000-000000000000', 'Test org', 'test-org', ''::bytea)`)
	exec(`INSERT INTO credit_ledger (user_id, reason, delta_micros, model, prompt_tokens, completion_tokens, created_at) VALUES
		($1, 'usage', -1000, 'deleted-model', 100, 50, $2),
		($1, 'usage', 0, NULL, NULL, NULL, $2),
		($3, 'adjustment', 5000, NULL, NULL, NULL, $2)`, first, end.Add(-time.Hour), second)
	exec(`INSERT INTO credit_ledger (user_id, reason, delta_micros, created_at) VALUES
		($1, 'usage', 0, $2), ($1, 'usage', 0, $3), ($1, 'usage', 0, $4)`,
		second, boundary.Add(-time.Microsecond), end.Add(time.Hour), end.AddDate(0, 0, -60).Add(-time.Microsecond))
	exec(`INSERT INTO org_credit_ledger (org_id, actor_user_id, reason, delta_micros, model, prompt_tokens, completion_tokens, created_at) VALUES
		('10000000-0000-0000-0000-000000000000', $1, 'usage', -2000, 'deleted-model', 200, 100, $2),
		('10000000-0000-0000-0000-000000000000', NULL, 'usage', -3000, 'deleted-model', 300, 150, $2),
		('10000000-0000-0000-0000-000000000000', $1, 'usage', -4000, 'deleted-model', 400, 200, $3)`,
		first, end.Add(-2*time.Hour), boundary)

	overview := e.must(200, "GET", "/api/backoffice/overview?days=7", nil)
	headline := overview["headline"].(map[string]any)
	if num(headline["mau"]) != 1 || num(headline["requests"]) != 4 ||
		num(headline["charge_micros"]) != 6000 || num(headline["input_tokens"]) != 600 ||
		num(headline["output_tokens"]) != 300 || num(overview["previous_mau"]) != 2 {
		t.Fatalf("unexpected live overview: %v", overview)
	}
	if len(overview["daily"].([]any)) < 7 || len(overview["top_users"].([]any)) != 1 {
		t.Fatalf("unexpected daily or top accounts: %v", overview)
	}

	snapshot := "?as_of=" + url.QueryEscape(end.Format(time.RFC3339Nano))
	directory := e.must(200, "GET", "/api/backoffice/directory"+snapshot+"&activity=active&sort=tokens", nil)
	if num(directory["total"]) != 1 {
		t.Fatalf("unexpected directory: %v", directory)
	}
	row := directory["users"].([]any)[0].(map[string]any)
	if row["id"] != first || num(row["requests"]) != 4 || num(row["charge_micros"]) != 7000 {
		t.Fatalf("unexpected account row: %v", row)
	}
	usage := e.must(200, "GET", "/api/backoffice/users/"+first+"/usage"+snapshot, nil)
	if totals := usage["totals"].(map[string]any); num(totals["requests"]) != 4 || num(totals["input_tokens"]) != 700 {
		t.Fatalf("unexpected user totals: %v", totals)
	}
	recent := usage["recent"].([]any)
	if len(recent) != 4 || recent[3].(map[string]any)["wallet"] != "organization" {
		t.Fatalf("unexpected usage rows: %v", recent)
	}
	if _, ok := recent[0].(map[string]any)["id"]; ok {
		t.Fatalf("usage returned an internal ledger ID: %v", recent)
	}
	detail := e.must(200, "GET", "/api/backoffice/users/"+first, nil)["user"].(map[string]any)
	if detail["id"] != first || num(detail["used_micros"]) != 1000 {
		t.Fatalf("unexpected personal wallet: %v", detail)
	}

	// The original mutation response is still used by legacy callers.
	if response := e.must(200, "POST", "/api/backoffice/users/"+first+"/admin", nil); len(response["users"].([]any)) != 2 {
		t.Fatalf("legacy response: %v", response)
	}
	req := httptest.NewRequest(http.MethodDelete, "/api/backoffice/users/"+first+"/admin", nil)
	req.Header.Set("Prefer", "return=minimal")
	response, payload := e.send(req)
	if response.StatusCode != 200 || len(payload["revoked"].([]any)) != 1 || payload["users"] != nil {
		t.Fatalf("compact response: %d %v", response.StatusCode, payload)
	}

	// A page beyond the end still returns the collection count.
	extra := e.must(200, "GET", "/api/backoffice/directory"+snapshot+"&page=2", nil)
	if num(extra["total"]) != 2 || len(extra["users"].([]any)) != 0 {
		t.Fatalf("unexpected directory page: %v", extra)
	}
	e.cookie = ""
	for _, path := range paths {
		e.must(401, "GET", "/api/backoffice"+path, nil)
	}
}
