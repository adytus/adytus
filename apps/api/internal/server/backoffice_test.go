package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/reaganiwadha/adytus/apps/api/internal/store"
)

func (e *env) makeAdmin(email string) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), `UPDATE users SET is_admin = true WHERE email = $1`, email); err != nil {
		e.t.Fatal(err)
	}
}

func TestBackofficeHiddenFromUsers(t *testing.T) {
	e := newEnv(t)
	e.signup("user@example.com")

	me := e.must(200, "GET", "/api/me", nil)
	if privs := me["privileges"].([]any); len(privs) != 0 {
		t.Fatalf("privileges = %v, want none", privs)
	}
	for _, m := range e.must(200, "GET", "/api/models", nil)["models"].([]any) {
		m := m.(map[string]any)
		for _, key := range []string{"prompt_usd_per_mtok", "completion_usd_per_mtok", "identity", "upstream", "provider"} {
			if _, ok := m[key]; ok {
				t.Fatalf("non-admin saw the model's %s: %v", key, m)
			}
		}
	}
	for _, path := range []string{"/api/backoffice", "/api/backoffice/users", "/api/backoffice/ui/backoffice.js"} {
		e.must(404, "GET", path, nil)
	}
	e.must(404, "PUT", "/api/backoffice/default", map[string]string{"model": "pricey"})

	e.cookie = ""
	e.must(401, "GET", "/api/backoffice/ui/backoffice.js", nil)
}

func TestBackofficeUIForAdmins(t *testing.T) {
	e := newEnv(t)
	e.signup("admin@example.com")
	e.makeAdmin("admin@example.com")

	me := e.must(200, "GET", "/api/me", nil)
	if privs := me["privileges"].([]any); len(privs) != 1 || privs[0] != "backoffice" {
		t.Fatalf("privileges = %v", privs)
	}
	resp, _ := e.send(httptest.NewRequest("GET", "/api/backoffice/ui/backoffice.js", nil))
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.Contains(string(body), "mount") {
		t.Fatalf("ui: %d %s", resp.StatusCode, body)
	}
	if cc := resp.Header.Get("Cache-Control"); !strings.Contains(cc, "no-store") {
		t.Fatalf("Cache-Control = %q", cc)
	}

	// Revoking takes effect on the next request.
	if _, err := e.pool.Exec(context.Background(), `UPDATE users SET is_admin = false`); err != nil {
		t.Fatal(err)
	}
	e.must(404, "GET", "/api/backoffice/ui/backoffice.js", nil)
}

func TestBackofficeProvidersAndModels(t *testing.T) {
	e := newEnv(t)
	e.signup("admin@example.com")
	e.makeAdmin("admin@example.com")

	spec := map[string]any{
		"provider": "openrouter", "upstream": "vendor/model", "name": "Routed",
		"prompt_usd_per_mtok": 1, "completion_usd_per_mtok": 2,
		"context_tokens": 8000, "max_output_tokens": 500, "enabled": true,
	}
	// OpenRouter has no key yet, so a model on it is refused.
	e.must(400, "PUT", "/api/backoffice/models/routed", spec)

	const key = "sk-or-v1-secret-abcd"
	st := e.must(200, "PUT", "/api/backoffice/providers/openrouter",
		map[string]any{"base_url": "https://openrouter.ai/api/v1", "api_key": key})
	resp, _ := e.do("GET", "/api/backoffice", nil)
	raw, _ := io.ReadAll(resp.Body)
	if strings.Contains(string(raw), "secret") {
		t.Fatalf("backoffice leaks the key: %s", raw)
	}
	for _, p := range st["providers"].([]any) {
		p := p.(map[string]any)
		if p["id"] == "openrouter" && (p["key_set"] != true || p["key_hint"] != "abcd") {
			t.Fatalf("openrouter = %v", p)
		}
	}
	var sealed []byte
	if err := e.pool.QueryRow(context.Background(), `SELECT sealed_key FROM llm_providers WHERE id = 'openrouter'`).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sealed), "secret") {
		t.Fatal("key stored in the clear")
	}

	e.must(200, "PUT", "/api/backoffice/models/routed", spec)
	e.must(200, "PUT", "/api/backoffice/default", map[string]string{"model": "routed"})
	models := e.must(200, "GET", "/api/models", nil)
	if models["default"] != "routed" {
		t.Fatalf("default = %v", models["default"])
	}
	for _, m := range models["models"].([]any) {
		m := m.(map[string]any)
		if m["id"] == "routed" {
			if m["prompt_usd_per_mtok"] != float64(1) || m["completion_usd_per_mtok"] != float64(2) {
				t.Fatalf("admin lost model prices: %v", m)
			}
		}
	}

	// Clearing the key while a model needs it is refused and changes nothing.
	e.must(400, "PUT", "/api/backoffice/providers/openrouter",
		map[string]any{"base_url": "https://openrouter.ai/api/v1", "api_key": ""})

	// A disabled model leaves the user catalog; the default falls back.
	spec["enabled"] = false
	e.must(200, "PUT", "/api/backoffice/models/routed", spec)
	models = e.must(200, "GET", "/api/models", nil)
	for _, m := range models["models"].([]any) {
		if m.(map[string]any)["id"] == "routed" {
			t.Fatal("disabled model still offered")
		}
	}
	if models["default"] != "cheap" {
		t.Fatalf("default = %v, want the first model", models["default"])
	}
	e.must(400, "PUT", "/api/backoffice/default", map[string]string{"model": "routed"})

	for _, id := range []string{"pricey", "hands", "eyes", "routed"} {
		e.must(200, "DELETE", "/api/backoffice/models/"+id, nil)
	}
	e.must(400, "DELETE", "/api/backoffice/models/cheap", nil)
	e.must(404, "PUT", "/api/backoffice/providers/nope", map[string]any{"base_url": "http://x"})
}

func TestBackofficeSingleModelAndRebrand(t *testing.T) {
	e := newEnv(t)
	e.signup("admin@example.com")
	e.makeAdmin("admin@example.com")
	e.fund()

	// Rebrand cheap: users see our name and blurb, and the model is told to
	// introduce itself that way.
	spec := map[string]any{
		"provider": "ollama", "upstream": "up-cheap", "name": "Adytus One",
		"description": "Our own assistant.", "identity": "You are Adytus One.",
		"prompt_usd_per_mtok": 1, "completion_usd_per_mtok": 2,
		"context_tokens": 8000, "max_output_tokens": 500, "enabled": true,
	}
	e.must(200, "PUT", "/api/backoffice/models/cheap", spec)
	for _, m := range e.must(200, "GET", "/api/models", nil)["models"].([]any) {
		m := m.(map[string]any)
		if m["id"] == "cheap" && (m["name"] != "Adytus One" || m["description"] != "Our own assistant.") {
			t.Fatalf("rebrand not offered: %v", m)
		}
	}

	// A chat on another model is moved onto the one model when it's sent to.
	hands := e.must(201, "POST", "/api/chats", map[string]string{"model": "hands"})["chat"].(map[string]any)["id"].(string)
	e.must(200, "PUT", "/api/backoffice/single", map[string]string{"model": "cheap"})
	models := e.must(200, "GET", "/api/models", nil)
	if len(models["models"].([]any)) != 1 || models["single"] != "cheap" || models["default"] != "cheap" {
		t.Fatalf("single model mode offers %v", models)
	}
	e.must(400, "POST", "/api/chats", map[string]string{"model": "hands"})

	status, events := e.sendMessage(hands, "hi")
	if status != 200 || last(events).Name != "done" {
		t.Fatalf("send on a moved chat: %d %+v", status, events)
	}
	if events[0].Name != "start" || events[0].Data["model"] != "cheap" {
		t.Fatalf("start event: %+v", events[0])
	}
	if chat := e.must(200, "GET", "/api/chats/"+hands, nil)["chat"].(map[string]any); chat["model"] != "cheap" {
		t.Fatalf("chat model = %v, want cheap", chat["model"])
	}
	got := e.llm.lastMsgs[0].Content
	if !strings.HasPrefix(got, "Current date and time (UTC): ") ||
		!strings.Contains(got, "\n\nsys\n\nYou are Adytus One.") {
		t.Fatalf("system prompt = %q", got)
	}

	// Off offers the enabled models again; an unknown model is refused.
	e.must(200, "PUT", "/api/backoffice/single", map[string]string{"model": ""})
	models = e.must(200, "GET", "/api/models", nil)
	if models["single"] != "" || len(models["models"].([]any)) < 2 {
		t.Fatalf("single model mode stayed on: %v", models)
	}
	e.must(404, "PUT", "/api/backoffice/single", map[string]string{"model": "nope"})
}

func TestBackofficeUserUsage(t *testing.T) {
	e := newEnv(t)
	e.signup("admin@example.com")
	e.makeAdmin("admin@example.com")
	e.fund()

	chatID := e.must(201, "POST", "/api/chats", map[string]string{"model": "cheap"})["chat"].(map[string]any)["id"].(string)
	if status, ev := e.sendMessage(chatID, "hi"); status != 200 || last(ev).Name != "done" {
		t.Fatalf("send: %d %+v", status, ev)
	}

	users := e.must(200, "GET", "/api/backoffice/users", nil)["users"].([]any)
	if len(users) != 1 {
		t.Fatalf("users = %v", users)
	}
	u := users[0].(map[string]any)
	if u["email"] != "admin@example.com" || u["is_admin"] != true {
		t.Fatalf("user = %v", u)
	}
	if num(u["purchased_tokens"]) != 5000 || num(u["available_tokens"]) != 4998 || num(u["used_tokens"]) != 2 {
		t.Fatalf("token balance = %v", u)
	}
	if num(u["prompt_tokens"]) != 1000 || num(u["completion_tokens"]) != 100 || num(u["requests"]) != 1 {
		t.Fatalf("usage = %v", u)
	}
}

func TestNearPaymentsFromBackoffice(t *testing.T) {
	e := newEnv(t)
	e.signup("admin@example.com")

	// Off by default: no NEAR for users, and no vouchers with nothing to pay with.
	out := e.must(200, "GET", "/api/billing/near", nil)
	if out["enabled"] != false {
		t.Fatalf("near enabled = %v", out["enabled"])
	}
	e.must(404, "POST", "/api/billing/near/quote", map[string]any{"usd_micros": 10_000_000})
	e.must(404, "POST", "/api/billing/voucher", map[string]any{"code": "NOPE"})

	// Only admins see the settings.
	e.must(404, "GET", "/api/backoffice/near", nil)
	e.makeAdmin("admin@example.com")
	state := e.must(200, "GET", "/api/backoffice/near", nil)
	s := state["settings"].(map[string]any)
	if s["enabled"] != false || s["network"] != "mainnet" || s["contract"] != "" {
		t.Fatalf("default settings %v", s)
	}

	// Saved while off, nothing is asked of the chain.
	s["contract"] = "Pay.Adytus.Near"
	s["poll_secs"] = 9
	state = e.must(200, "PUT", "/api/backoffice/near/settings", s)
	s = state["settings"].(map[string]any)
	if s["contract"] != "pay.adytus.near" || s["poll_secs"] != float64(9) {
		t.Fatalf("saved settings %v", s)
	}

	// Bad values are refused.
	bad := map[string]any{}
	for k, v := range s {
		bad[k] = v
	}
	bad["tolerance_bps"] = 5_000
	e.must(400, "PUT", "/api/backoffice/near/settings", bad)

	// Switching on checks the RPC first; this one doesn't answer.
	s["enabled"] = true
	s["rpc_url"] = "http://127.0.0.1:1"
	s["price_url"] = "http://127.0.0.1:1"
	e.must(400, "PUT", "/api/backoffice/near/settings", s)
	if out := e.must(200, "GET", "/api/billing/near", nil); out["enabled"] != false {
		t.Fatal("NEAR switched on against a dead RPC")
	}

	// The test reports each check rather than failing.
	checks := e.must(200, "POST", "/api/backoffice/near/test", s)["checks"].([]any)
	if len(checks) == 0 || checks[0].(map[string]any)["ok"] != false {
		t.Fatalf("checks %v", checks)
	}
}

func TestBackofficeCreditAndCap(t *testing.T) {
	e := newEnv(t)
	e.signup("member@example.com")
	member := e.userID(t).String()
	chatID := e.must(201, "POST", "/api/chats", map[string]string{"model": "pricey"})["chat"].(map[string]any)["id"].(string)
	e.must(204, "POST", "/api/auth/logout", nil)
	e.signup("admin@example.com")
	admin := e.userID(t).String()

	// Only admins.
	e.must(404, "POST", "/api/backoffice/users/"+member+"/credit", map[string]any{"tokens": 1000, "note": "x"})
	e.makeAdmin("admin@example.com")

	find := func(users []any, id string) map[string]any {
		for _, u := range users {
			if m := u.(map[string]any); m["id"] == id {
				return m
			}
		}
		t.Fatalf("user %s not listed", id)
		return nil
	}

	// Give 20,000 tokens ($20).
	users := e.must(200, "POST", "/api/backoffice/users/"+member+"/credit", map[string]any{"tokens": 20_000, "note": "demo account"})["users"].([]any)
	if got := num(find(users, member)["available_tokens"]); got != 20_000 {
		t.Fatalf("available %d", got)
	}
	// Taking more than they have is refused; taking some works.
	e.must(400, "POST", "/api/backoffice/users/"+member+"/credit", map[string]any{"tokens": -30_000, "note": "too much"})
	e.must(400, "POST", "/api/backoffice/users/"+member+"/credit", map[string]any{"tokens": 0, "note": "nothing"})
	e.must(400, "POST", "/api/backoffice/users/"+member+"/credit", map[string]any{"tokens": 10})
	users = e.must(200, "POST", "/api/backoffice/users/"+member+"/credit", map[string]any{"tokens": -5_000, "note": "correction"})["users"].([]any)
	if got := num(find(users, member)["available_tokens"]); got != 15_000 {
		t.Fatalf("available after taking %d", got)
	}
	var note, by string
	_ = e.pool.QueryRow(context.Background(), `
		SELECT note, created_by::text FROM credit_ledger WHERE reason = 'adjustment' ORDER BY id DESC LIMIT 1`).Scan(&note, &by)
	if note != "correction" || by != admin {
		t.Fatalf("audit: %q by %s", note, by)
	}

	// A cap of their own: 10 tokens blocks a request, 0 lifts any cap,
	// null returns them to the server's.
	e.srv.Ledger.DailyCapMicros = 0
	users = e.must(200, "PUT", "/api/backoffice/users/"+member+"/cap", map[string]any{"tokens": 10})["users"].([]any)
	if m := find(users, member); num(m["daily_cap_tokens"]) != 10 || num(m["own_cap_tokens"]) != 10 {
		t.Fatalf("cap %v", m)
	}
	e.must(400, "PUT", "/api/backoffice/users/"+member+"/cap", map[string]any{"tokens": -1})

	e.must(204, "POST", "/api/auth/logout", nil)
	e.must(200, "POST", "/api/auth/login", map[string]string{"email": "member@example.com", "password": "correct horse battery"})
	if b := e.must(200, "GET", "/api/billing/balance", nil)["balance"].(map[string]any); num(b["daily_cap_tokens"]) != 10 {
		t.Fatalf("member sees cap %v", b["daily_cap_tokens"])
	}
	if status, _ := e.sendMessage(chatID, "hi"); status != http.StatusPaymentRequired {
		t.Fatalf("own cap didn't hold: %d", status)
	}
	e.must(204, "POST", "/api/auth/logout", nil)
	e.must(200, "POST", "/api/auth/login", map[string]string{"email": "admin@example.com", "password": "correct horse battery"})

	e.srv.Ledger.DailyCapMicros = 40_000 // a server cap that would block it too
	e.must(200, "PUT", "/api/backoffice/users/"+member+"/cap", map[string]any{"tokens": 0})
	e.must(204, "POST", "/api/auth/logout", nil)
	e.must(200, "POST", "/api/auth/login", map[string]string{"email": "member@example.com", "password": "correct horse battery"})
	if status, ev := e.sendMessage(chatID, "hi"); status != 200 || last(ev).Name != "done" {
		t.Fatalf("no cap should let it through: %d", status)
	}
	e.must(204, "POST", "/api/auth/logout", nil)
	e.must(200, "POST", "/api/auth/login", map[string]string{"email": "admin@example.com", "password": "correct horse battery"})

	users = e.must(200, "PUT", "/api/backoffice/users/"+member+"/cap", map[string]any{"tokens": nil})["users"].([]any)
	if m := find(users, member); m["own_cap_tokens"] != nil || num(m["daily_cap_tokens"]) != 40 {
		t.Fatalf("back to default %v", m)
	}
}

func TestBuildAdminUserViewsChain(t *testing.T) {
	now := time.Now().UTC()
	root1 := uuid.New()
	root2 := uuid.New()
	alice := uuid.New()
	bob := uuid.New()
	carol := uuid.New()
	dave := uuid.New()
	eve := uuid.New()
	member := uuid.New()

	// Chain:
	//   root1 -> alice -> bob -> carol
	//   root1 -> dave
	//   root2 -> eve
	//   member (not admin)
	rows := []store.AdminUser{
		{ID: root1, Email: "root1@example.com", IsAdmin: true, CreatedAt: now},
		{ID: root2, Email: "root2@example.com", IsAdmin: true, CreatedAt: now},
		{ID: alice, Email: "alice@example.com", IsAdmin: true, AdminGrantedBy: uuid.NullUUID{UUID: root1, Valid: true}, AdminGrantedAt: &now, CreatedAt: now},
		{ID: bob, Email: "bob@example.com", IsAdmin: true, AdminGrantedBy: uuid.NullUUID{UUID: alice, Valid: true}, AdminGrantedAt: &now, CreatedAt: now},
		{ID: carol, Email: "carol@example.com", IsAdmin: true, AdminGrantedBy: uuid.NullUUID{UUID: bob, Valid: true}, AdminGrantedAt: &now, CreatedAt: now},
		{ID: dave, Email: "dave@example.com", IsAdmin: true, AdminGrantedBy: uuid.NullUUID{UUID: root1, Valid: true}, AdminGrantedAt: &now, CreatedAt: now},
		{ID: eve, Email: "eve@example.com", IsAdmin: true, AdminGrantedBy: uuid.NullUUID{UUID: root2, Valid: true}, AdminGrantedAt: &now, CreatedAt: now},
		{ID: member, Email: "member@example.com", IsAdmin: false, CreatedAt: now},
	}

	byID := func(views []adminUserView) map[uuid.UUID]adminUserView {
		m := make(map[uuid.UUID]adminUserView, len(views))
		for _, v := range views {
			m[v.ID] = v
		}
		return m
	}

	// Verify chain paths and downstream counts from root1's view.
	vRoot1 := byID(buildAdminUserViews(rows, root1, 0))
	if !vRoot1[root1].IsSelf || vRoot1[root1].CanRevokeAdmin || vRoot1[root1].DownstreamAdmins != 4 {
		t.Fatalf("root1 view = %+v", vRoot1[root1])
	}
	if !slices.Equal(vRoot1[carol].AdminChain, []string{"root1@example.com", "alice@example.com", "bob@example.com"}) {
		t.Fatalf("carol chain = %v", vRoot1[carol].AdminChain)
	}
	if vRoot1[alice].DownstreamAdmins != 2 || vRoot1[bob].DownstreamAdmins != 1 || vRoot1[carol].DownstreamAdmins != 0 {
		t.Fatalf("downstream counts: alice=%d bob=%d carol=%d", vRoot1[alice].DownstreamAdmins, vRoot1[bob].DownstreamAdmins, vRoot1[carol].DownstreamAdmins)
	}
	for id, wantRevoke := range map[uuid.UUID]bool{
		root1: false, root2: false, alice: true, bob: true, carol: true, dave: true, eve: false, member: false,
	} {
		if got := vRoot1[id].CanRevokeAdmin; got != wantRevoke {
			t.Errorf("root1 CanRevokeAdmin(%s) = %v, want %v", vRoot1[id].Email, got, wantRevoke)
		}
	}

	// Alice can only revoke bob and carol (not root1, self, sibling dave, root2, or eve).
	vAlice := byID(buildAdminUserViews(rows, alice, 0))
	for id, wantRevoke := range map[uuid.UUID]bool{
		root1: false, root2: false, alice: false, bob: true, carol: true, dave: false, eve: false, member: false,
	} {
		if got := vAlice[id].CanRevokeAdmin; got != wantRevoke {
			t.Errorf("alice CanRevokeAdmin(%s) = %v, want %v", vAlice[id].Email, got, wantRevoke)
		}
	}
	if !vAlice[root1].IsChainAncestor || vAlice[dave].IsChainAncestor || vAlice[bob].IsChainAncestor {
		t.Fatalf("alice ancestors wrong: root1=%v dave=%v bob=%v", vAlice[root1].IsChainAncestor, vAlice[dave].IsChainAncestor, vAlice[bob].IsChainAncestor)
	}

	// Carol sees root1, alice, bob as ancestors and can revoke nobody.
	vCarol := byID(buildAdminUserViews(rows, carol, 0))
	for id, wantAnc := range map[uuid.UUID]bool{
		root1: true, alice: true, bob: true, carol: false, dave: false, root2: false, eve: false, member: false,
	} {
		if got := vCarol[id].IsChainAncestor; got != wantAnc {
			t.Errorf("carol IsChainAncestor(%s) = %v, want %v", vCarol[id].Email, got, wantAnc)
		}
		if vCarol[id].CanRevokeAdmin {
			t.Errorf("carol should not be able to revoke %s", vCarol[id].Email)
		}
	}

	// Defensive check: a cycle in corrupted data terminates without infinite recursion.
	c1, c2 := uuid.New(), uuid.New()
	cyclic := []store.AdminUser{
		{ID: c1, Email: "c1@example.com", IsAdmin: true, AdminGrantedBy: uuid.NullUUID{UUID: c2, Valid: true}},
		{ID: c2, Email: "c2@example.com", IsAdmin: true, AdminGrantedBy: uuid.NullUUID{UUID: c1, Valid: true}},
	}
	_ = buildAdminUserViews(cyclic, c1, 0)
}

func TestBackofficeAdminChain(t *testing.T) {
	e := newEnv(t)

	const pass = "correct horse battery"
	ids := map[string]string{}
	for _, email := range []string{
		"root1@example.com", "root2@example.com",
		"alice@example.com", "bob@example.com", "carol@example.com",
		"dave@example.com", "eve@example.com", "member@example.com",
	} {
		e.signup(email)
		ids[email] = e.userID(t).String()
		e.must(204, "POST", "/api/auth/logout", nil)
	}
	e.makeAdmin("root1@example.com")
	e.makeAdmin("root2@example.com")

	login := func(email string) {
		t.Helper()
		e.cookie = ""
		e.must(200, "POST", "/api/auth/login", map[string]string{"email": email, "password": pass})
	}
	find := func(users []any, email string) map[string]any {
		t.Helper()
		for _, raw := range users {
			if m := raw.(map[string]any); m["email"] == email {
				return m
			}
		}
		t.Fatalf("user %s not found in list", email)
		return nil
	}

	// Non-admins cannot reach grant/revoke endpoints.
	login("member@example.com")
	e.must(404, "POST", "/api/backoffice/users/"+ids["alice@example.com"]+"/admin", nil)
	e.must(404, "DELETE", "/api/backoffice/users/"+ids["root1@example.com"]+"/admin", nil)

	// Build two chains:
	//   root1 -> alice -> bob -> carol
	//   root1 -> dave
	//   root2 -> eve
	login("root1@example.com")
	users := e.must(200, "POST", "/api/backoffice/users/"+ids["alice@example.com"]+"/admin", nil)["users"].([]any)
	aliceRow := find(users, "alice@example.com")
	if aliceRow["is_admin"] != true || aliceRow["admin_granted_by"] != ids["root1@example.com"] || aliceRow["can_revoke_admin"] != true {
		t.Fatalf("alice after grant = %v", aliceRow)
	}
	e.must(200, "POST", "/api/backoffice/users/"+ids["dave@example.com"]+"/admin", nil)

	login("alice@example.com")
	if privs := e.must(200, "GET", "/api/me", nil)["privileges"].([]any); len(privs) != 1 || privs[0] != "backoffice" {
		t.Fatalf("alice privileges = %v", privs)
	}
	e.must(200, "POST", "/api/backoffice/users/"+ids["bob@example.com"]+"/admin", nil)

	login("bob@example.com")
	e.must(200, "POST", "/api/backoffice/users/"+ids["carol@example.com"]+"/admin", nil)

	login("root2@example.com")
	e.must(200, "POST", "/api/backoffice/users/"+ids["eve@example.com"]+"/admin", nil)

	// Existing admins cannot be re-granted to hijack their chain.
	login("carol@example.com")
	e.must(409, "POST", "/api/backoffice/users/"+ids["root1@example.com"]+"/admin", nil)
	e.must(409, "POST", "/api/backoffice/users/"+ids["alice@example.com"]+"/admin", nil)
	e.must(409, "POST", "/api/backoffice/users/"+ids["dave@example.com"]+"/admin", nil)
	e.must(409, "POST", "/api/backoffice/users/"+ids["carol@example.com"]+"/admin", nil)

	// Carol cannot demote anyone above her, herself, siblings, or other chains.
	for _, target := range []string{
		"bob@example.com", "alice@example.com", "root1@example.com",
		"carol@example.com", "dave@example.com", "eve@example.com", "root2@example.com",
	} {
		e.must(403, "DELETE", "/api/backoffice/users/"+ids[target]+"/admin", nil)
	}

	// Alice cannot demote root1, herself, sibling dave, or root2/eve.
	login("alice@example.com")
	for _, target := range []string{"root1@example.com", "alice@example.com", "dave@example.com", "root2@example.com", "eve@example.com"} {
		e.must(403, "DELETE", "/api/backoffice/users/"+ids[target]+"/admin", nil)
	}

	// Root1 cannot demote root2, eve (under root2), or self; non-admin target is 400; bad id is 404.
	login("root1@example.com")
	for _, target := range []string{"root1@example.com", "root2@example.com", "eve@example.com"} {
		e.must(403, "DELETE", "/api/backoffice/users/"+ids[target]+"/admin", nil)
	}
	e.must(400, "DELETE", "/api/backoffice/users/"+ids["member@example.com"]+"/admin", nil)
	e.must(404, "POST", "/api/backoffice/users/"+uuid.New().String()+"/admin", nil)
	e.must(404, "DELETE", "/api/backoffice/users/"+uuid.New().String()+"/admin", nil)

	// Transitive revoke: alice skips bob and revokes carol directly.
	login("alice@example.com")
	res := e.must(200, "DELETE", "/api/backoffice/users/"+ids["carol@example.com"]+"/admin", nil)
	if revoked := res["revoked"].([]any); len(revoked) != 1 || revoked[0] != ids["carol@example.com"] {
		t.Fatalf("revoked = %v", revoked)
	}
	login("carol@example.com")
	e.must(404, "GET", "/api/backoffice/users", nil)

	// Bob re-grants carol; then root1 revokes alice, cascading to alice, bob, and carol.
	login("bob@example.com")
	e.must(200, "POST", "/api/backoffice/users/"+ids["carol@example.com"]+"/admin", nil)

	login("root1@example.com")
	res = e.must(200, "DELETE", "/api/backoffice/users/"+ids["alice@example.com"]+"/admin", nil)
	if revoked := res["revoked"].([]any); len(revoked) != 3 {
		t.Fatalf("cascade revoked %d accounts (%v), want 3", len(revoked), revoked)
	}
	for _, email := range []string{"alice@example.com", "bob@example.com", "carol@example.com"} {
		login(email)
		e.must(404, "GET", "/api/backoffice/users", nil)
		var isAdmin bool
		var grantedBy uuid.NullUUID
		if err := e.pool.QueryRow(context.Background(), `SELECT is_admin, admin_granted_by FROM users WHERE email = $1`, email).Scan(&isAdmin, &grantedBy); err != nil {
			t.Fatal(err)
		}
		if isAdmin || grantedBy.Valid {
			t.Fatalf("%s still has admin=%v grantedBy=%v", email, isAdmin, grantedBy)
		}
	}

	// Sibling dave (under root1) and eve (under root2) keep their admin access.
	login("dave@example.com")
	e.must(200, "GET", "/api/backoffice/users", nil)
	// Dave grants bob into dave's chain.
	e.must(200, "POST", "/api/backoffice/users/"+ids["bob@example.com"]+"/admin", nil)

	// Even if root1 re-grants alice, alice cannot demote bob (bob is now under dave).
	login("root1@example.com")
	e.must(200, "POST", "/api/backoffice/users/"+ids["alice@example.com"]+"/admin", nil)
	login("alice@example.com")
	e.must(403, "DELETE", "/api/backoffice/users/"+ids["bob@example.com"]+"/admin", nil)

	// Dave can demote bob.
	login("dave@example.com")
	e.must(200, "DELETE", "/api/backoffice/users/"+ids["bob@example.com"]+"/admin", nil)
	login("eve@example.com")
	e.must(200, "GET", "/api/backoffice/users", nil)
}
